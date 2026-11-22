package repository

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/koffi-kawan/platform-backend/internal/model"
)

// KoffieRepository defines data operations for Koffie Kawan menus, ingredients, orders, and stock logs.
type KoffieRepository interface {
	ListMenus(ctx context.Context) ([]model.Menu, error)
	GetMenuByID(ctx context.Context, id string) (*model.Menu, error)
	UpsertMenu(ctx context.Context, menu *model.Menu) error

	ListBahan(ctx context.Context) ([]model.Bahan, error)
	GetBahanByID(ctx context.Context, id string) (*model.Bahan, error)
	CreateBahan(ctx context.Context, b *model.Bahan) error
	UpdateBahan(ctx context.Context, b *model.Bahan) error

	ListOrders(ctx context.Context) ([]model.Order, error)
	GetOrderByID(ctx context.Context, id string) (*model.Order, error)
	NextOrderSeq(ctx context.Context) (int, error)
	UpsertOrder(ctx context.Context, order *model.Order, seq int) error
	UpdateOrderStatus(ctx context.Context, id, status string) error

	ListStockLogs(ctx context.Context) ([]model.StockLog, error)
	AddStockLog(ctx context.Context, log *model.StockLog) error

	ResetDemoData(ctx context.Context) error
}

/* ================= In-Memory Implementation ================= */

type memoryKoffieRepository struct {
	mu        sync.RWMutex
	menus     []model.Menu
	bahan     []model.Bahan
	orders    []model.Order
	stockLogs []model.StockLog
	seq       int
}

// NewMemoryKoffieRepository creates an in-memory repository seeded with Koffie Kawan data.
func NewMemoryKoffieRepository() KoffieRepository {
	r := &memoryKoffieRepository{}
	_ = r.ResetDemoData(context.Background())
	return r
}

func (r *memoryKoffieRepository) ResetDemoData(_ context.Context) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.menus = DefaultSeedMenus()
	r.bahan = DefaultSeedBahan()
	r.orders, r.seq = DefaultSeedOrders()
	r.stockLogs = make([]model.StockLog, 0)
	return nil
}

func (r *memoryKoffieRepository) ListMenus(_ context.Context) ([]model.Menu, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]model.Menu, len(r.menus))
	copy(out, r.menus)
	return out, nil
}

func (r *memoryKoffieRepository) GetMenuByID(_ context.Context, id string) (*model.Menu, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, m := range r.menus {
		if m.ID == id {
			c := m
			return &c, nil
		}
	}
	return nil, ErrNotFound
}

func (r *memoryKoffieRepository) UpsertMenu(_ context.Context, menu *model.Menu) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := range r.menus {
		if r.menus[i].ID == menu.ID {
			r.menus[i] = *menu
			return nil
		}
	}
	r.menus = append(r.menus, *menu)
	return nil
}

func (r *memoryKoffieRepository) ListBahan(_ context.Context) ([]model.Bahan, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]model.Bahan, len(r.bahan))
	copy(out, r.bahan)
	return out, nil
}

func (r *memoryKoffieRepository) GetBahanByID(_ context.Context, id string) (*model.Bahan, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, b := range r.bahan {
		if b.ID == id {
			c := b
			return &c, nil
		}
	}
	return nil, ErrNotFound
}

func (r *memoryKoffieRepository) CreateBahan(_ context.Context, b *model.Bahan) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.bahan = append(r.bahan, *b)
	return nil
}

func (r *memoryKoffieRepository) UpdateBahan(_ context.Context, b *model.Bahan) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := range r.bahan {
		if r.bahan[i].ID == b.ID {
			r.bahan[i] = *b
			return nil
		}
	}
	return ErrNotFound
}

func (r *memoryKoffieRepository) ListOrders(_ context.Context) ([]model.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]model.Order, len(r.orders))
	for i, o := range r.orders {
		items := make([]model.OrderItem, len(o.Items))
		copy(items, o.Items)
		o.Items = items
		out[i] = o
	}
	return out, nil
}

func (r *memoryKoffieRepository) GetOrderByID(_ context.Context, id string) (*model.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, o := range r.orders {
		if o.ID == id {
			items := make([]model.OrderItem, len(o.Items))
			copy(items, o.Items)
			o.Items = items
			return &o, nil
		}
	}
	return nil, ErrNotFound
}

func (r *memoryKoffieRepository) NextOrderSeq(_ context.Context) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.seq++
	return r.seq, nil
}

func (r *memoryKoffieRepository) UpsertOrder(_ context.Context, order *model.Order, _ int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	items := make([]model.OrderItem, len(order.Items))
	copy(items, order.Items)
	copied := *order
	copied.Items = items

	for i := range r.orders {
		if r.orders[i].ID == copied.ID {
			r.orders[i] = copied
			return nil
		}
	}
	r.orders = append(r.orders, copied)
	return nil
}

func (r *memoryKoffieRepository) UpdateOrderStatus(_ context.Context, id, status string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := range r.orders {
		if r.orders[i].ID == id {
			r.orders[i].Status = status
			return nil
		}
	}
	return ErrNotFound
}

func (r *memoryKoffieRepository) ListStockLogs(_ context.Context) ([]model.StockLog, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]model.StockLog, len(r.stockLogs))
	copy(out, r.stockLogs)
	return out, nil
}

func (r *memoryKoffieRepository) AddStockLog(_ context.Context, log *model.StockLog) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.stockLogs = append([]model.StockLog{*log}, r.stockLogs...)
	return nil
}

/* ================= PostgreSQL Implementation ================= */

type postgresKoffieRepository struct {
	db *pgxpool.Pool
}

// NewPostgresKoffieRepository creates a PostgreSQL-backed KoffieRepository.
func NewPostgresKoffieRepository(db *pgxpool.Pool) KoffieRepository {
	return &postgresKoffieRepository{db: db}
}

func (r *postgresKoffieRepository) ListMenus(ctx context.Context) ([]model.Menu, error) {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	rows, err := r.db.Query(qCtx, `SELECT id, nama, kategori, grup, harga, aktif, foto FROM menus ORDER BY id ASC`)
	if err != nil {
		return nil, fmt.Errorf("failed to list menus: %w", err)
	}
	defer rows.Close()

	menus := make([]model.Menu, 0)
	for rows.Next() {
		var m model.Menu
		if err := rows.Scan(&m.ID, &m.Nama, &m.Kategori, &m.Grup, &m.Harga, &m.Aktif, &m.Foto); err != nil {
			return nil, err
		}
		menus = append(menus, m)
	}
	return menus, rows.Err()
}

func (r *postgresKoffieRepository) GetMenuByID(ctx context.Context, id string) (*model.Menu, error) {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var m model.Menu
	err := r.db.QueryRow(qCtx, `SELECT id, nama, kategori, grup, harga, aktif, foto FROM menus WHERE id = $1`, id).
		Scan(&m.ID, &m.Nama, &m.Kategori, &m.Grup, &m.Harga, &m.Aktif, &m.Foto)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &m, nil
}

func (r *postgresKoffieRepository) UpsertMenu(ctx context.Context, m *model.Menu) error {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	_, err := r.db.Exec(qCtx, `
		INSERT INTO menus (id, nama, kategori, grup, harga, aktif, foto, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, NOW())
		ON CONFLICT (id) DO UPDATE SET
			nama = EXCLUDED.nama,
			kategori = EXCLUDED.kategori,
			grup = EXCLUDED.grup,
			harga = EXCLUDED.harga,
			aktif = EXCLUDED.aktif,
			foto = EXCLUDED.foto,
			updated_at = NOW()
	`, m.ID, m.Nama, m.Kategori, m.Grup, m.Harga, m.Aktif, m.Foto)
	return err
}

func (r *postgresKoffieRepository) ListBahan(ctx context.Context) ([]model.Bahan, error) {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	rows, err := r.db.Query(qCtx, `SELECT id, kode, nama, kategori, satuan, stok, min, prediksi, expired FROM bahan ORDER BY kode ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]model.Bahan, 0)
	for rows.Next() {
		var b model.Bahan
		if err := rows.Scan(&b.ID, &b.Kode, &b.Nama, &b.Kategori, &b.Satuan, &b.Stok, &b.Min, &b.Prediksi, &b.Expired); err != nil {
			return nil, err
		}
		list = append(list, b)
	}
	return list, rows.Err()
}

func (r *postgresKoffieRepository) GetBahanByID(ctx context.Context, id string) (*model.Bahan, error) {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var b model.Bahan
	err := r.db.QueryRow(qCtx, `SELECT id, kode, nama, kategori, satuan, stok, min, prediksi, expired FROM bahan WHERE id = $1`, id).
		Scan(&b.ID, &b.Kode, &b.Nama, &b.Kategori, &b.Satuan, &b.Stok, &b.Min, &b.Prediksi, &b.Expired)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &b, nil
}

func (r *postgresKoffieRepository) CreateBahan(ctx context.Context, b *model.Bahan) error {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	_, err := r.db.Exec(qCtx, `
		INSERT INTO bahan (id, kode, nama, kategori, satuan, stok, min, prediksi, expired)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`, b.ID, b.Kode, b.Nama, b.Kategori, b.Satuan, b.Stok, b.Min, b.Prediksi, b.Expired)
	return err
}

func (r *postgresKoffieRepository) UpdateBahan(ctx context.Context, b *model.Bahan) error {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	cmd, err := r.db.Exec(qCtx, `
		UPDATE bahan SET stok = $1, min = $2, expired = $3, updated_at = NOW() WHERE id = $4
	`, b.Stok, b.Min, b.Expired, b.ID)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *postgresKoffieRepository) ListOrders(ctx context.Context) ([]model.Order, error) {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	rows, err := r.db.Query(qCtx, `
		SELECT id, code, created_at, paid_at, source, customer, total, payment_method, paid, cash_received, change_amount, status, stock_applied, raw_text, cashier
		FROM orders ORDER BY created_at ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	orders := make([]model.Order, 0)
	orderIdx := make(map[string]int)

	for rows.Next() {
		var o model.Order
		var createdAt time.Time
		var paidAt *time.Time
		if err := rows.Scan(
			&o.ID, &o.Code, &createdAt, &paidAt, &o.Source, &o.Customer, &o.Total,
			&o.PaymentMethod, &o.Paid, &o.CashReceived, &o.Change, &o.Status, &o.StockApplied, &o.RawText, &o.Cashier,
		); err != nil {
			return nil, err
		}
		o.CreatedAt = createdAt.UTC().Format(time.RFC3339)
		if paidAt != nil {
			s := paidAt.UTC().Format(time.RFC3339)
			o.PaidAt = &s
		}
		o.Items = make([]model.OrderItem, 0)
		orderIdx[o.ID] = len(orders)
		orders = append(orders, o)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Single query for all order items (avoids N+1)
	itemRows, err := r.db.Query(qCtx, `SELECT order_id, menu_id, name, price, qty FROM order_items ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer itemRows.Close()

	for itemRows.Next() {
		var orderID string
		var it model.OrderItem
		if err := itemRows.Scan(&orderID, &it.MenuID, &it.Name, &it.Price, &it.Qty); err != nil {
			return nil, err
		}
		if idx, ok := orderIdx[orderID]; ok {
			orders[idx].Items = append(orders[idx].Items, it)
		}
	}

	return orders, itemRows.Err()
}

func (r *postgresKoffieRepository) GetOrderByID(ctx context.Context, id string) (*model.Order, error) {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var o model.Order
	var createdAt time.Time
	var paidAt *time.Time
	err := r.db.QueryRow(qCtx, `
		SELECT id, code, created_at, paid_at, source, customer, total, payment_method, paid, cash_received, change_amount, status, stock_applied, raw_text, cashier
		FROM orders WHERE id = $1
	`, id).Scan(
		&o.ID, &o.Code, &createdAt, &paidAt, &o.Source, &o.Customer, &o.Total,
		&o.PaymentMethod, &o.Paid, &o.CashReceived, &o.Change, &o.Status, &o.StockApplied, &o.RawText, &o.Cashier,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	o.CreatedAt = createdAt.UTC().Format(time.RFC3339)
	if paidAt != nil {
		s := paidAt.UTC().Format(time.RFC3339)
		o.PaidAt = &s
	}

	itemRows, err := r.db.Query(qCtx, `SELECT menu_id, name, price, qty FROM order_items WHERE order_id = $1 ORDER BY id ASC`, id)
	if err != nil {
		return nil, err
	}
	defer itemRows.Close()

	o.Items = make([]model.OrderItem, 0)
	for itemRows.Next() {
		var it model.OrderItem
		if err := itemRows.Scan(&it.MenuID, &it.Name, &it.Price, &it.Qty); err != nil {
			return nil, err
		}
		o.Items = append(o.Items, it)
	}
	return &o, itemRows.Err()
}

func (r *postgresKoffieRepository) NextOrderSeq(ctx context.Context) (int, error) {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	var maxSeq int
	if err := r.db.QueryRow(qCtx, `SELECT COALESCE(MAX(seq), 0) FROM orders`).Scan(&maxSeq); err != nil {
		return 0, err
	}
	return maxSeq + 1, nil
}

func (r *postgresKoffieRepository) UpsertOrder(ctx context.Context, o *model.Order, seq int) error {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	tx, err := r.db.Begin(qCtx)
	if err != nil {
		return err
	}
	defer tx.Rollback(qCtx)

	createdAt, _ := time.Parse(time.RFC3339, o.CreatedAt)
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}
	var paidAt *time.Time
	if o.PaidAt != nil {
		if parsed, err := time.Parse(time.RFC3339, *o.PaidAt); err == nil {
			paidAt = &parsed
		}
	}

	_, err = tx.Exec(qCtx, `
		INSERT INTO orders (id, code, seq, created_at, paid_at, source, customer, total, payment_method, paid, cash_received, change_amount, status, stock_applied, raw_text, cashier)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)
		ON CONFLICT (id) DO UPDATE SET
			paid_at = EXCLUDED.paid_at,
			customer = EXCLUDED.customer,
			total = EXCLUDED.total,
			payment_method = EXCLUDED.payment_method,
			paid = EXCLUDED.paid,
			cash_received = EXCLUDED.cash_received,
			change_amount = EXCLUDED.change_amount,
			status = EXCLUDED.status,
			stock_applied = EXCLUDED.stock_applied,
			cashier = EXCLUDED.cashier
	`, o.ID, o.Code, seq, createdAt, paidAt, o.Source, o.Customer, o.Total, o.PaymentMethod, o.Paid, o.CashReceived, o.Change, o.Status, o.StockApplied, o.RawText, o.Cashier)
	if err != nil {
		return err
	}

	if _, err := tx.Exec(qCtx, `DELETE FROM order_items WHERE order_id = $1`, o.ID); err != nil {
		return err
	}
	for _, it := range o.Items {
		if _, err := tx.Exec(qCtx, `
			INSERT INTO order_items (order_id, menu_id, name, price, qty) VALUES ($1,$2,$3,$4,$5)
		`, o.ID, it.MenuID, it.Name, it.Price, it.Qty); err != nil {
			return err
		}
	}

	return tx.Commit(qCtx)
}

func (r *postgresKoffieRepository) UpdateOrderStatus(ctx context.Context, id, status string) error {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	cmd, err := r.db.Exec(qCtx, `UPDATE orders SET status = $1 WHERE id = $2`, status, id)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *postgresKoffieRepository) ListStockLogs(ctx context.Context) ([]model.StockLog, error) {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	rows, err := r.db.Query(qCtx, `SELECT id, at, bahan_id, type, qty, note FROM stock_logs ORDER BY at DESC LIMIT 200`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	logs := make([]model.StockLog, 0)
	for rows.Next() {
		var l model.StockLog
		var at time.Time
		if err := rows.Scan(&l.ID, &at, &l.BahanID, &l.Type, &l.Qty, &l.Note); err != nil {
			return nil, err
		}
		l.At = at.UTC().Format(time.RFC3339)
		logs = append(logs, l)
	}
	return logs, rows.Err()
}

func (r *postgresKoffieRepository) AddStockLog(ctx context.Context, l *model.StockLog) error {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	at, err := time.Parse(time.RFC3339, l.At)
	if err != nil {
		at = time.Now().UTC()
	}
	_, err = r.db.Exec(qCtx, `
		INSERT INTO stock_logs (id, at, bahan_id, type, qty, note) VALUES ($1,$2,$3,$4,$5,$6)
	`, l.ID, at, l.BahanID, l.Type, l.Qty, l.Note)
	return err
}

func (r *postgresKoffieRepository) ResetDemoData(ctx context.Context) error {
	qCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if _, err := r.db.Exec(qCtx, `TRUNCATE TABLE stock_logs, order_items, orders, bahan, menus CASCADE`); err != nil {
		return err
	}
	for _, m := range DefaultSeedMenus() {
		mCopy := m
		if err := r.UpsertMenu(qCtx, &mCopy); err != nil {
			return err
		}
	}
	for _, b := range DefaultSeedBahan() {
		bCopy := b
		if err := r.CreateBahan(qCtx, &bCopy); err != nil {
			return err
		}
	}
	orders, _ := DefaultSeedOrders()
	for i, o := range orders {
		oCopy := o
		if err := r.UpsertOrder(qCtx, &oCopy, i+1); err != nil {
			return err
		}
	}
	return nil
}

