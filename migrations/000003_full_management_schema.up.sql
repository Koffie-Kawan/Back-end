-- 000003_full_management_schema.up.sql
-- Aligns PostgreSQL tables with the 26 Menus, 21 Ingredients, 112 Recipes, 50 Transactions, Stock Movements, and AI Chat Logs.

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

