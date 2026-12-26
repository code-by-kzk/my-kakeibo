package model

import "time"

const PastPeriod = "past"

func ValidMonth(month string) bool {
	parsed, err := time.Parse("2006-01", month)
	return err == nil && parsed.Year() > 0
}

type Balance struct {
	Month      string `json:"month,omitempty"`
	StartMonth string `json:"startMonth,omitempty"`
	Amount     int64  `json:"amount"`
	FromPerson Person `json:"fromPerson,omitempty"`
	ToPerson   Person `json:"toPerson,omitempty"`
}

func BalanceFromNet(net int64) Balance {
	switch {
	case net > 0:
		return Balance{Amount: net, FromPerson: PersonB, ToPerson: PersonA}
	case net < 0:
		return Balance{Amount: -net, FromPerson: PersonA, ToPerson: PersonB}
	default:
		return Balance{}
	}
}
