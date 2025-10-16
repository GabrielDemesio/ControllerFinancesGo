-- Rollback migration
DROP TABLE IF EXISTS card_installments;
DROP TABLE IF EXISTS invoices;
DROP TABLE IF EXISTS card_purchases;
DROP TABLE IF EXISTS credit_cards;
DROP TABLE IF EXISTS transactions;
DROP TABLE IF EXISTS categories;
DROP TABLE IF EXISTS users;

DROP TYPE IF EXISTS invoice_status;
DROP TYPE IF EXISTS txn_type;

