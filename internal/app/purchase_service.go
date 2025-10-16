package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"example.com/finance/internal/domain"
)

type Clock interface {
	Now() time.Time
}
type sysClock struct{}

func (sysClock) Now() time.Time {
	return time.Now()
}
func NewClock() Clock {
	return sysClock{}
}

type PurchaseService struct {
	Purchases domain.PurchaseRepo
	Insts     domain.InstallmentRepo
	Invoices  domain.InvoiceRepo
	Clock     Clock
}
type CreatePurchaseInput struct {
	UserID       int64
	CardID       int64
	ProductName  string
	Description  *string
	TotalCents   int64
	Installments int
	FirstMonth   string
}

func parseYearMonth(s string) (int, int) {
	var y, m int
	fmt.Sscanf(s, "%d-%d", &y, &m)
	return y, m
}
func addMonth(y, m int) (int, int) {
	m++
	if m == 13 {
		m = 1
		y++
	}
	return y, m
}
func (s *PurchaseService) CreateWithInstallments(ctx context.Context, in CreatePurchaseInput) (int64, error) {
	if in.Installments <= 0 || in.TotalCents <= 0 {
		return 0, errors.New("invalid total or installments")
	}

	first := in.FirstMonth
	if first == "" {
		now := s.Clock.Now()
		first = fmt.Sprintf("%04d-%02d", now.Year(), int(now.Month()))
	}

	pid, err := s.Purchases.Create(ctx, domain.Purchase{
		UserID:       in.UserID,
		CardID:       in.CardID,
		ProductName:  in.ProductName,
		Description:  in.Description,
		TotalCents:   in.TotalCents,
		Installments: in.Installments,
	})
	if err != nil {
		return 0, err
	}

	base := in.TotalCents / int64(in.Installments)
	resto := in.TotalCents % int64(in.Installments)
	y, m := parseYearMonth(first)
	totais := map[string]int64{}

	for i := 1; i <= in.Installments; i++ {
		amt := base
		if int64(i) <= resto {
			amt += 1
		}
		month := fmt.Sprintf("%04d-%02d", y, m)
		if err := s.Insts.Create(ctx, domain.Installment{
			PurchaseID:        pid,
			UserID:            in.UserID,
			CardID:            in.CardID,
			InstallmentNumber: i,
			AmountCents:       amt,
			Month:             month,
		}); err != nil {
			return 0, err
		}
		totais[month] += amt
		y, m = addMonth(y, m)
	}

	for month, add := range totais {
		if err := s.Invoices.UpsertAdd(ctx, in.UserID, in.CardID, month, add); err != nil {
			return 0, err
		}
	}

	return pid, nil
}
