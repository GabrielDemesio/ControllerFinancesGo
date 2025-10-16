package app

import (
	"context"

	"example.com/finance/internal/domain"
)

type InvoiceService struct {
	Insts    domain.InstallmentRepo
	Invoices domain.InvoiceRepo
}
type InvoiceView struct {
	Month      string            `json:"month"`
	Status     string            `json:"status"`
	TotalCents int64             `json:"total_cents"`
	Items      []InstallmentView `json:"items"`
}

type InstallmentView struct {
	InstallmentNumber int   `json:"installment_number"`
	AmountCents       int64 `json:"amount_cents"`
	Paid              bool  `json:"paid"`
}

func (s *InvoiceService) Get(ctx context.Context, userID, cardID int64, month string) (InvoiceView, error) {
	inv, err := s.Invoices.Get(ctx, userID, cardID, month)
	if err != nil {
		return InvoiceView{}, err
	}
	items, err := s.Insts.ListByCardAndMonth(ctx, userID, cardID, month)
	if err != nil {
		return InvoiceView{}, err
	}
	out := InvoiceView{Month: inv.Month, Status: inv.Status, TotalCents: inv.TotalCents}
	for _, i := range items {
		out.Items = append(out.Items, InstallmentView{
			InstallmentNumber: i.InstallmentNumber,
			AmountCents:       i.AmountCents,
			Paid:              i.Paid,
		})
	}
	return out, nil
}
func (s *InvoiceService) Pay(ctx context.Context, userID, cardID int64, month string) error {
	if err := s.Invoices.MarkPaid(ctx, userID, cardID, month); err != nil {
		return err
	}
	return s.Insts.MarkPaidByCardAndMonth(ctx, userID, cardID, month)
}
