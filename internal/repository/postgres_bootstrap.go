package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/koffi-kawan/platform-backend/internal/model"
	"github.com/koffi-kawan/platform-backend/pkg/security"
)

const bootstrapSchemaSQL = `
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username VARCHAR(64) UNIQUE,
    name VARCHAR(100) NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    role VARCHAR(32) NOT NULL DEFAULT 'cashier',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
ALTER TABLE users ADD COLUMN IF NOT EXISTS username VARCHAR(64) UNIQUE;
CREATE INDEX IF NOT EXISTS idx_users_email ON users (email);
CREATE INDEX IF NOT EXISTS idx_users_username ON users (username);

CREATE TABLE IF NOT EXISTS kk_menus (
    id VARCHAR(32) PRIMARY KEY,
    name VARCHAR(120) NOT NULL,
    category VARCHAR(64) NOT NULL DEFAULT 'Minuman',
    price INTEGER NOT NULL CHECK (price > 0),
    active BOOLEAN NOT NULL DEFAULT TRUE,
    image TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS kk_ingredients (
    id VARCHAR(32) PRIMARY KEY,
    name VARCHAR(120) NOT NULL,
    category VARCHAR(64) NOT NULL,
    unit VARCHAR(32) NOT NULL,
    recipe_unit VARCHAR(32) NOT NULL,
    contents DOUBLE PRECISION NOT NULL CHECK (contents > 0),
    buy_price INTEGER NOT NULL DEFAULT 0 CHECK (buy_price >= 0),
    stock DOUBLE PRECISION,
    minimum DOUBLE PRECISION,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS kk_recipes (
    id VARCHAR(32) PRIMARY KEY,
    menu_id VARCHAR(32) NOT NULL REFERENCES kk_menus(id) ON DELETE CASCADE,
    menu_name VARCHAR(120) NOT NULL,
    ingredient_id VARCHAR(32) NOT NULL REFERENCES kk_ingredients(id) ON DELETE RESTRICT,
    ingredient_name VARCHAR(120) NOT NULL,
    quantity DOUBLE PRECISION NOT NULL CHECK (quantity > 0),
    unit VARCHAR(32) NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_kk_recipes_menu_id ON kk_recipes (menu_id);
CREATE INDEX IF NOT EXISTS idx_kk_recipes_ingredient_id ON kk_recipes (ingredient_id);

CREATE TABLE IF NOT EXISTS kk_transactions (
    id VARCHAR(64) PRIMARY KEY,
    date VARCHAR(16) NOT NULL,
    total INTEGER NOT NULL DEFAULT 0,
    payment_method VARCHAR(32) NOT NULL,
    customer_name VARCHAR(120) NOT NULL DEFAULT '',
    served_by VARCHAR(100) NOT NULL DEFAULT 'Kasir',
    source VARCHAR(32) NOT NULL DEFAULT 'POS',
    cash_received INTEGER,
    change_amount INTEGER NOT NULL DEFAULT 0,
    stock_deducted BOOLEAN NOT NULL DEFAULT FALSE,
    raw_text TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_kk_transactions_date ON kk_transactions (date DESC);

CREATE TABLE IF NOT EXISTS kk_transaction_items (
    id BIGSERIAL PRIMARY KEY,
    transaction_id VARCHAR(64) NOT NULL REFERENCES kk_transactions(id) ON DELETE CASCADE,
    menu_id VARCHAR(32) NOT NULL,
    menu_name VARCHAR(120) NOT NULL,
    category VARCHAR(64) NOT NULL DEFAULT '',
    quantity INTEGER NOT NULL CHECK (quantity > 0),
    unit_price INTEGER NOT NULL,
    total INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_kk_tx_items_tx_id ON kk_transaction_items (transaction_id);

CREATE TABLE IF NOT EXISTS kk_movements (
    id VARCHAR(32) PRIMARY KEY,
    transaction_id VARCHAR(64) NOT NULL DEFAULT '',
    ingredient_id VARCHAR(32) NOT NULL REFERENCES kk_ingredients(id) ON DELETE CASCADE,
    ingredient_name VARCHAR(120) NOT NULL,
    type VARCHAR(64) NOT NULL,
    quantity DOUBLE PRECISION NOT NULL,
    before_stock DOUBLE PRECISION,
    after_stock DOUBLE PRECISION NOT NULL,
    date VARCHAR(16) NOT NULL,
    reason TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_kk_movements_date ON kk_movements (created_at DESC);

CREATE TABLE IF NOT EXISTS ai_chat_logs (
    id BIGSERIAL PRIMARY KEY,
    session_id VARCHAR(64) NOT NULL,
    user_id VARCHAR(64) NOT NULL DEFAULT '',
    role VARCHAR(16) NOT NULL,
    message TEXT NOT NULL,
    intent VARCHAR(32) NOT NULL DEFAULT '',
    confidence DOUBLE PRECISION NOT NULL DEFAULT 0,
    reply TEXT NOT NULL DEFAULT '',
    order_draft JSONB,
    fallback_used BOOLEAN NOT NULL DEFAULT FALSE,
    latency_ms INTEGER NOT NULL DEFAULT 0,
    confirmed_order_id VARCHAR(64),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_ai_chat_logs_session ON ai_chat_logs (session_id, created_at);
`

// EnsurePostgresSchemaAndSeed ensures PostgreSQL tables exist and seeds initial Koffie Kawan data once if empty.
func EnsurePostgresSchemaAndSeed(ctx context.Context, db *pgxpool.Pool, userRepo UserRepository, koffieRepo KoffieRepository) error {
	bCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	if _, err := db.Exec(bCtx, bootstrapSchemaSQL); err != nil {
		return fmt.Errorf("failed to apply bootstrap schema: %w", err)
	}

	var userCount int
	if err := db.QueryRow(bCtx, `SELECT COUNT(*) FROM users`).Scan(&userCount); err != nil {
		return fmt.Errorf("failed to count users: %w", err)
	}
	if userCount == 0 {
		now := time.Now().UTC()
		seedAccounts := []struct {
			username, name, email, password, role string
		}{
			{"owner", "Pemilik", "owner@koffiekawan.com", "owner123", "owner"},
			{"pemilik", "Pemilik", "pemilik@koffiekawan.id", "pemilik123", "owner"},
			{"kasir", "Kasir", "kasir@koffiekawan.com", "kasir123", "cashier"},
		}
		for _, acc := range seedAccounts {
			hash, err := security.HashPassword(acc.password)
			if err != nil {
				return err
			}
			u := &model.User{
				ID:           uuid.NewString(),
				Username:     acc.username,
				Name:         acc.name,
				Email:        acc.email,
				PasswordHash: hash,
				Role:         acc.role,
				CreatedAt:    now,
				UpdatedAt:    now,
			}
			if err := userRepo.Create(bCtx, u); err != nil {
				return err
			}
		}
	}

	var menuCount int
	if err := db.QueryRow(bCtx, `SELECT COUNT(*) FROM kk_menus`).Scan(&menuCount); err != nil {
		return fmt.Errorf("failed to count menus: %w", err)
	}
	if menuCount == 0 {
		if err := koffieRepo.ResetDemoData(bCtx); err != nil {
			return fmt.Errorf("failed to seed initial Koffie Kawan dataset: %w", err)
		}
		return nil
	}

	// Upgrade older 50-row Excel seed to the full 1,000-row DATA_DUMMY_CAPSTONE_FIX.xlsx dataset if needed
	var excelTxCount int
	if err := db.QueryRow(bCtx, `SELECT COUNT(*) FROM kk_transactions WHERE source = 'Excel'`).Scan(&excelTxCount); err == nil && excelTxCount < 1000 {
		if _, err := db.Exec(bCtx, `DELETE FROM kk_transactions WHERE source = 'Excel'`); err != nil {
			return fmt.Errorf("failed to replace old Excel transactions: %w", err)
		}
		txs, _ := DefaultSeedTransactions()
		for _, tx := range txs {
			tc := tx
			if err := koffieRepo.CreateTransaction(bCtx, &tc); err != nil {
				return fmt.Errorf("failed to seed Excel transaction %s: %w", tc.ID, err)
			}
		}
	}
	return nil
}

