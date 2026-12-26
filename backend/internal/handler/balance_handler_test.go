package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tajimak1106/my-kakeibo/backend/internal/model"
)

type stubBalanceCalculator struct {
	balance model.Balance
	err     error
}

func (s *stubBalanceCalculator) Calculate(
	ctx context.Context,
) (model.Balance, error) {
	return s.balance, s.err
}

func (s *stubBalanceCalculator) CalculatePeriod(ctx context.Context, month string) (model.Balance, error) {
	return model.Balance{Month: month}, s.err
}

func TestBalanceHandlerGetBalance(t *testing.T) {
	tests := []struct {
		name       string
		balance    model.Balance
		err        error
		wantStatus int
	}{
		{
			name: "未精算残高あり",
			balance: model.Balance{
				Amount:     1500,
				FromPerson: model.PersonB,
				ToPerson:   model.PersonA,
			},
			wantStatus: http.StatusOK,
		},
		{
			name: "精算済み",
			balance: model.Balance{
				Amount: 0,
			},
			wantStatus: http.StatusOK,
		},
		{
			name:       "DBエラー",
			err:        errors.New("database error"),
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calculator := &stubBalanceCalculator{
				balance: tt.balance,
				err:     tt.err,
			}

			h := NewBalanceHandler(calculator)

			req := httptest.NewRequest(
				http.MethodGet,
				"/api/balance",
				nil,
			)
			rec := httptest.NewRecorder()

			h.GetBalance(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf(
					"want status %d, got %d",
					tt.wantStatus,
					rec.Code,
				)
			}

			if tt.err != nil {
				return
			}

			var got model.Balance
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}

			if got != tt.balance {
				t.Fatalf(
					"want %+v, got %+v",
					tt.balance,
					got,
				)
			}
		})
	}
}

func TestBalanceHandlerMonth(t *testing.T) {
	h := NewBalanceHandler(&stubBalanceCalculator{})
	for _, month := range []string{"2026-11", "past", "2026-13", "2026-1"} {
		req := httptest.NewRequest(http.MethodGet, "/api/balance?month="+month, nil)
		rec := httptest.NewRecorder()
		h.GetBalance(rec, req)
		if month == "2026-13" || month == "2026-1" {
			if rec.Code != http.StatusBadRequest {
				t.Errorf("month=%s: status %d", month, rec.Code)
			}
			continue
		}
		var got model.Balance
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if rec.Code != http.StatusOK || got.Month != month {
			t.Errorf("month=%s: status %d, balance %+v", month, rec.Code, got)
		}
	}
}
