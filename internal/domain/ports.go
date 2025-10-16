package domain

import "context"

type UserRepo interface {
	Create(ctx context.Context, name, email, hash string) (int64, error)
	GetByEmail(ctx context.Context, email string) (User, error)
	GetByID(ctx context.Context, id int64) (User, error)
}

type CardRepo interface {
	Create(ctx context.Context, userID int64, name string, last4 *string, closing, due int) (int64, error)
	List(ctx context.Context, userID int64) ([]Card, error)
}

type PurchaseRepo interface {
	Create(ctx context.Context, p Purchase) (int64, error)
}

type InstallmentRepo interface {
	Create(ctx context.Context, inst Installment) error
	ListByCardAndMonth(ctx context.Context, userID, cardID int64, month string) ([]Installment, error)
	MarkPaidByCardAndMonth(ctx context.Context, userID, cardID int64, month string) error
}

type InvoiceRepo interface {
	UpsertAdd(ctx context.Context, userID, cardID int64, month string, add int64) error
	Get(ctx context.Context, userID, cardID int64, month string) (Invoice, error)
	MarkPaid(ctx context.Context, userID, cardID int64, month string) error
}
