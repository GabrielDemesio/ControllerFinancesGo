
CREATE TABLE IF NOT EXISTS users (
                                     id BIGSERIAL PRIMARY KEY,
                                     name TEXT NOT NULL,
                                     email TEXT UNIQUE NOT NULL,
                                     password_hash TEXT NOT NULL,
                                     created_at TIMESTAMPTZ NOT NULL DEFAULT now()
    );

CREATE TABLE IF NOT EXISTS categories (
                                          id BIGSERIAL PRIMARY KEY,
                                          user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    UNIQUE(user_id, name)
    );

DO $$ BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'txn_type') THEN
CREATE TYPE txn_type AS ENUM ('DEBIT','CREDIT');
END IF;
END $$;

CREATE TABLE IF NOT EXISTS transactions (
                                            id BIGSERIAL PRIMARY KEY,
                                            user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    category_id BIGINT REFERENCES categories(id) ON DELETE SET NULL,
    type txn_type NOT NULL,
    amount_cents BIGINT NOT NULL,
    description TEXT,
    date DATE NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
    );

CREATE TABLE IF NOT EXISTS credit_cards (
                                            id BIGSERIAL PRIMARY KEY,
                                            user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    last4 TEXT,
    closing_day INT NOT NULL,
    due_day INT NOT NULL
    );

CREATE TABLE IF NOT EXISTS card_purchases (
                                              id BIGSERIAL PRIMARY KEY,
                                              user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    card_id BIGINT NOT NULL REFERENCES credit_cards(id) ON DELETE CASCADE,
    product_name TEXT NOT NULL,
    description TEXT,
    installments INT NOT NULL CHECK (installments > 0),
    total_cents BIGINT NOT NULL CHECK (total_cents > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
    );

CREATE TABLE IF NOT EXISTS card_installments (
                                                 id BIGSERIAL PRIMARY KEY,
                                                 purchase_id BIGINT NOT NULL REFERENCES card_purchases(id) ON DELETE CASCADE,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    card_id BIGINT NOT NULL REFERENCES credit_cards(id) ON DELETE CASCADE,
    installment_number INT NOT NULL,
    month TEXT NOT NULL,
    amount_cents BIGINT NOT NULL,
    paid BOOLEAN NOT NULL DEFAULT FALSE,
    UNIQUE (purchase_id, installment_number)
    );

DO $$ BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'invoice_status') THEN
CREATE TYPE invoice_status AS ENUM ('OPEN','PAID');
END IF;
END $$;

CREATE TABLE IF NOT EXISTS invoices (
                                        id BIGSERIAL PRIMARY KEY,
                                        user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    card_id BIGINT NOT NULL REFERENCES credit_cards(id) ON DELETE CASCADE,
    month TEXT NOT NULL,
    status invoice_status NOT NULL DEFAULT 'OPEN',
    total_cents BIGINT NOT NULL DEFAULT 0,
    paid_at TIMESTAMPTZ,
    UNIQUE(card_id, month)
    );

CREATE INDEX IF NOT EXISTS idx_installments_user_card_month ON card_installments (user_id, card_id, month);
CREATE INDEX IF NOT EXISTS idx_invoices_user_card_month ON invoices (user_id, card_id, month);