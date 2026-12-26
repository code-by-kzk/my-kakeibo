package repository

import (
	"context"
	"errors"

	"github.com/tajimak1106/my-kakeibo/backend/internal/model"
)

var ErrSettlementConflict = errors.New("settlement exceeds available balance or has wrong direction")

type SettlementRepository interface {
	PeriodBalance(ctx context.Context, month string) (model.Balance, error)
	FindAll(ctx context.Context) ([]model.Settlement, error)
	Create(ctx context.Context, settlement model.Settlement) error
	Delete(ctx context.Context, id string) error
}
