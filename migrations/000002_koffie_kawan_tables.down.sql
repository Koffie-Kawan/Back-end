-- 000002_koffie_kawan_tables.down.sql
DROP TABLE IF EXISTS stock_logs;
DROP TABLE IF EXISTS order_items;
DROP TABLE IF EXISTS orders;
DROP TABLE IF EXISTS bahan;
DROP TABLE IF EXISTS menus;
DROP INDEX IF EXISTS idx_users_username;
ALTER TABLE users DROP COLUMN IF EXISTS username;

