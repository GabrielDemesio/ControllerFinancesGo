package db

import (
	"context"
	"errors"
	"os"

	"example.com/finance/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct{ Pool *pgxpool.Pool }

func Connect(ctx context.Context) (*Store, error) {
	dsn := os.Getenv("PG_DSN")
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		return nil, err
	}
	return &Store{Pool: pool}, nil
}

type Users struct{ *Store }

func (u Users) Create(ctx context.Context, name, email, hash string) (int64, error) {
	var id int64
	err := u.Pool.QueryRow(ctx, `INSERT INTO users(name,email,password_hash) VALUES($1,$2,$3) RETURNING id`, name, email, hash).Scan(&id)
	return id, err
}
func (u Users) GetByEmail(ctx context.Context, email string) (domain.User, error) {
	var d domain.User
	err := u.Pool.QueryRow(ctx, `SELECT id,name,email,password_hash,created_at FROM users WHERE email=$1`, email).
		Scan(&d.ID, &d.Name, &d.Email, &d.PasswordHash, &d.CreatedAt)
	return d, err
}
func (u Users) GetByID(ctx context.Context, id int64) (domain.User, error) {
	var d domain.User
	err := u.Pool.QueryRow(ctx, `SELECT id,name,email,password_hash,created_at FROM users WHERE id=$1`, id).
		Scan(&d.ID, &d.Name, &d.Email, &d.PasswordHash, &d.CreatedAt)
	return d, err
}

type Cards struct{ *Store }

func (c Cards) Create(ctx context.Context, userID int64, name string, last4 *string, closing, due int) (int64, error) {
	var id int64
	err := c.Pool.QueryRow(ctx, `INSERT INTO credit_cards(user_id,name,last4,closing_day,due_day) VALUES($1,$2,$3,$4,$5) RETURNING id`,
		userID, name, last4, closing, due).Scan(&id)
	return id, err
}
func (c Cards) List(ctx context.Context, userID int64) ([]domain.Card, error) {
	rows, err := c.Pool.Query(ctx, `SELECT id,user_id,name,last4,closing_day,due_day FROM credit_cards WHERE user_id=$1 ORDER BY id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Card
	for rows.Next() {
		var d domain.Card
		var last4 *string
		if err := rows.Scan(&d.ID, &d.UserID, &d.Name, &last4, &d.ClosingDay, &d.DueDay); err != nil {
			return nil, err
		}
		d.Last4 = last4
		out = append(out, d)
	}
	return out, rows.Err()
}

type Purchases struct{ *Store }

func (p Purchases) Create(ctx context.Context, in domain.Purchase) (int64, error) {
	var id int64
	err := p.Pool.QueryRow(ctx, `INSERT INTO card_purchases(user_id,card_id,product_name,description,installments,total_cents)
		VALUES($1,$2,$3,$4,$5,$6) RETURNING id`,
		in.UserID, in.CardID, in.ProductName, in.Description, in.Installments, in.TotalCents).Scan(&id)
	return id, err
}

type Installments struct{ *Store }

func (r Installments) Create(ctx context.Context, inst domain.Installment) error {
	ct, err := r.Pool.Exec(ctx, `INSERT INTO card_installments(purchase_id,user_id,card_id,installment_number,month,amount_cents,paid)
		VALUES($1,$2,$3,$4,$5,$6,false)`,
		inst.PurchaseID, inst.UserID, inst.CardID, inst.InstallmentNumber, inst.Month, inst.AmountCents)
	if err != nil {
		return err
	}
	if ct.RowsAffected() != 1 {
		return errors.New("no rows")
	}
	return nil
}
func (r Installments) ListByCardAndMonth(ctx context.Context, userID, cardID int64, month string) ([]domain.Installment, error) {
	rows, err := r.Pool.Query(ctx, `SELECT id,purchase_id,user_id,card_id,installment_number,month,amount_cents,paid
		FROM card_installments WHERE user_id=$1 AND card_id=$2 AND month=$3 ORDER BY installment_number`, userID, cardID, month)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Installment
	for rows.Next() {
		var d domain.Installment
		if err := rows.Scan(&d.ID, &d.PurchaseID, &d.UserID, &d.CardID, &d.InstallmentNumber, &d.Month, &d.AmountCents, &d.Paid); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}
func (r Installments) MarkPaidByCardAndMonth(ctx context.Context, userID, cardID int64, month string) error {
	_, err := r.Pool.Exec(ctx, `UPDATE card_installments SET paid=true WHERE user_id=$1 AND card_id=$2 AND month=$3`, userID, cardID, month)
	return err
}

type Invoices struct{ *Store }

func (r Invoices) UpsertAdd(ctx context.Context, userID, cardID int64, month string, add int64) error {
	_, err := r.Pool.Exec(ctx, `INSERT INTO invoices(user_id,card_id,month,total_cents) VALUES($1,$2,$3,$4)
		ON CONFLICT(card_id,month) DO UPDATE SET total_cents = invoices.total_cents + EXCLUDED.total_cents`, userID, cardID, month, add)
	return err
}
func (r Invoices) Get(ctx context.Context, userID, cardID int64, month string) (domain.Invoice, error) {
	var d domain.Invoice
	err := r.Pool.QueryRow(ctx, `SELECT id,user_id,card_id,month,status,total_cents FROM invoices WHERE user_id=$1 AND card_id=$2 AND month=$3`,
		userID, cardID, month).Scan(&d.ID, &d.UserID, &d.CardID, &d.Month, &d.Status, &d.TotalCents)
	return d, err
}
func (r Invoices) MarkPaid(ctx context.Context, userID, cardID int64, month string) error {
	_, err := r.Pool.Exec(ctx, `UPDATE invoices SET status='PAID', paid_at=now() WHERE user_id=$1 AND card_id=$2 AND month=$3`, userID, cardID, month)
	return err
}
