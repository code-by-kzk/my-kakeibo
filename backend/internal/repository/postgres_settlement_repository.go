package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tajimak1106/my-kakeibo/backend/internal/model"
)

type PostgresSettlementRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresSettlementRepository(
	pool *pgxpool.Pool,
) *PostgresSettlementRepository {
	return &PostgresSettlementRepository{pool: pool}
}

func (r *PostgresSettlementRepository) FindAll(
	ctx context.Context,
) ([]model.Settlement, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT
			id, date, amount, COALESCE(to_char(target_month, 'YYYY-MM'), 'past'),
			from_person, to_person,
			created_at, updated_at
		FROM settlements
		ORDER BY date DESC, id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	settlements := make([]model.Settlement, 0)

	for rows.Next() {
		var s model.Settlement
		var date time.Time

		err := rows.Scan(
			&s.ID,
			&date,
			&s.Amount,
			&s.TargetMonth,
			&s.FromPerson,
			&s.ToPerson,
			&s.CreatedAt,
			&s.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		s.Date = date.Format("2006-01-02")
		settlements = append(settlements, s)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return settlements, nil
}

// 同じスナップショットで対象月の支出と精算を集計する。
func periodBalance(ctx context.Context, db interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, month, throughDate string) (model.Balance, error) {
	var target any
	if month != model.PastPeriod {
		target = month + "-01"
	}
	var net int64
	var startMonth string
	err := db.QueryRow(ctx, `
		WITH period AS (
			SELECT start_month,
				CASE WHEN $1::date >= start_month THEN $1::date END AS target
			FROM settlement_period_settings
		)
		SELECT to_char(start_month, 'YYYY-MM'),
			COALESCE((
				SELECT sum(CASE payer WHEN 'A' THEN share_b ELSE -share_a END)
				FROM expenses
				WHERE date < COALESCE(target + interval '1 month', start_month)
					AND (target IS NULL OR date >= target)
					AND date <= COALESCE(NULLIF($2, '')::date, 'infinity'::date)
			), 0) + COALESCE((
				SELECT sum(CASE from_person WHEN 'B' THEN -amount ELSE amount END)
				FROM settlements
				WHERE target_month IS NOT DISTINCT FROM target
					AND date <= COALESCE(NULLIF($2, '')::date, 'infinity'::date)
			), 0)
		FROM period
	`, target, throughDate).Scan(&startMonth, &net)
	if err != nil {
		return model.Balance{}, err
	}
	balance := model.BalanceFromNet(net)
	balance.StartMonth = startMonth
	balance.Month = month
	if month < startMonth {
		balance.Month = model.PastPeriod
	}
	return balance, nil
}

func (r *PostgresSettlementRepository) PeriodBalance(ctx context.Context, month string) (model.Balance, error) {
	return periodBalance(ctx, r.pool, month, "")
}

func (r *PostgresSettlementRepository) Create(
	ctx context.Context,
	s model.Settlement,
) error {
	if s.TargetMonth == "" {
		return insertSettlement(ctx, r.pool, s)
	}

	// 残高の確認から登録まで、同時の支出変更や二重精算を防ぐ。
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "LOCK TABLE expenses, settlements IN SHARE ROW EXCLUSIVE MODE"); err != nil {
			return err
		}
		for _, throughDate := range []string{"", s.Date} {
			balance, err := periodBalance(ctx, tx, s.TargetMonth, throughDate)
			if err != nil {
				return err
			}
			if balance.Month != s.TargetMonth || balance.FromPerson != s.FromPerson || balance.Amount < s.Amount {
				return ErrSettlementConflict
			}
		}
		return insertSettlement(ctx, tx, s)
	})
}

func insertSettlement(ctx context.Context, db interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
}, s model.Settlement) error {
	var target any
	if s.TargetMonth != "" && s.TargetMonth != model.PastPeriod {
		target = s.TargetMonth + "-01"
	}
	_, err := db.Exec(ctx, `
		INSERT INTO settlements (
			id, date, amount,
			from_person, to_person,
			created_at, updated_at, target_month
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`,
		s.ID,
		s.Date,
		s.Amount,
		s.FromPerson,
		s.ToPerson,
		s.CreatedAt,
		s.UpdatedAt,
		target,
	)

	return err
}

func (r *PostgresSettlementRepository) Delete(
	ctx context.Context,
	id string,
) error {
	result, err := r.pool.Exec(ctx, `
		DELETE FROM settlements
		WHERE id = $1
	`, id)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}
