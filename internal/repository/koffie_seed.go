package repository

import (
	"fmt"
	"time"

	"github.com/koffi-kawan/platform-backend/internal/model"
)

func strPtr(s string) *string { return &s }
func intPtr(i int) *int       { return &i }

// DefaultSeedMenus returns the initial Koffie Kawan menu catalog.
func DefaultSeedMenus() []model.Menu {
	return []model.Menu{
		{ID: "m1", Nama: "Kopi Susu Kawan", Kategori: "Kopi", Grup: "Minuman", Harga: 21000, Aktif: true},
		{ID: "m2", Nama: "Kopi Susu Jawa", Kategori: "Kopi", Grup: "Minuman", Harga: 21000, Aktif: true},
		{ID: "m3", Nama: "Kopi Susu Pisang", Kategori: "Kopi", Grup: "Minuman", Harga: 21000, Aktif: true},
		{ID: "m4", Nama: "Yakult", Kategori: "Non-Kopi", Grup: "Minuman", Harga: 23000, Aktif: true},
		{ID: "m5", Nama: "Mango Yakult", Kategori: "Non-Kopi", Grup: "Minuman", Harga: 23000, Aktif: true},
		{ID: "m6", Nama: "Lychee Yakult", Kategori: "Non-Kopi", Grup: "Minuman", Harga: 23000, Aktif: true},
		{ID: "m7", Nama: "Kiwi Yakult", Kategori: "Non-Kopi", Grup: "Minuman", Harga: 23000, Aktif: true},
		{ID: "m8", Nama: "Choco Banana", Kategori: "Non-Kopi", Grup: "Minuman", Harga: 24000, Aktif: true},
		{ID: "m9", Nama: "Choco Hazelnut", Kategori: "Non-Kopi", Grup: "Minuman", Harga: 24000, Aktif: true},
		{ID: "m10", Nama: "Choco Origin", Kategori: "Non-Kopi", Grup: "Minuman", Harga: 24000, Aktif: true},
		{ID: "m11", Nama: "Chococinno", Kategori: "Non-Kopi", Grup: "Minuman", Harga: 24000, Aktif: true},
		{ID: "m12", Nama: "Choco Pandan", Kategori: "Non-Kopi", Grup: "Minuman", Harga: 24000, Aktif: true},
		{ID: "m13", Nama: "Redvelvet", Kategori: "Non-Kopi", Grup: "Minuman", Harga: 24000, Aktif: true},
		{ID: "m14", Nama: "Matcha", Kategori: "Non-Kopi", Grup: "Minuman", Harga: 24000, Aktif: true},
		{ID: "m15", Nama: "Strawberry", Kategori: "Non-Kopi", Grup: "Minuman", Harga: 24000, Aktif: true},
		{ID: "m16", Nama: "Americano", Kategori: "Kopi", Grup: "Minuman", Harga: 21000, Aktif: true},
		{ID: "m17", Nama: "Long Black", Kategori: "Kopi", Grup: "Minuman", Harga: 21000, Aktif: true},
		{ID: "m18", Nama: "Cappuccino", Kategori: "Kopi", Grup: "Minuman", Harga: 21000, Aktif: true},
		{ID: "m19", Nama: "Coffee Latte", Kategori: "Kopi", Grup: "Minuman", Harga: 21000, Aktif: true},
		{ID: "m20", Nama: "Caramel", Kategori: "Kopi", Grup: "Minuman", Harga: 24000, Aktif: true},
		{ID: "m21", Nama: "Pandan", Kategori: "Kopi", Grup: "Minuman", Harga: 24000, Aktif: true},
		{ID: "m22", Nama: "Hazelnut", Kategori: "Kopi", Grup: "Minuman", Harga: 24000, Aktif: true},
		{ID: "m23", Nama: "Vanilla", Kategori: "Kopi", Grup: "Minuman", Harga: 24000, Aktif: true},
		{ID: "m24", Nama: "Butterscotch", Kategori: "Kopi", Grup: "Minuman", Harga: 24000, Aktif: true},
		{ID: "m25", Nama: "Extra Espresso", Kategori: "Add-on", Grup: "Add-on", Harga: 4000, Aktif: true},
		{ID: "m26", Nama: "Extra Sirup", Kategori: "Add-on", Grup: "Add-on", Harga: 6000, Aktif: true},
	}
}

// DefaultSeedBahan returns the initial Koffie Kawan raw materials.
func DefaultSeedBahan() []model.Bahan {
	return []model.Bahan{
		{ID: "b1", Kode: "BHN-001", Nama: "Sirup", Kategori: "Pemanis/Perasa", Satuan: "Botol", Stok: 2, Min: 3, Prediksi: 4},
		{ID: "b2", Kode: "BHN-002", Nama: "Susu UHT", Kategori: "Produk Susu", Satuan: "Kotak", Stok: 4, Min: 5, Prediksi: 8},
		{ID: "b3", Kode: "BHN-003", Nama: "Susu Kental Manis (SKM)", Kategori: "Produk Susu", Satuan: "Kaleng", Stok: 6, Min: 3, Prediksi: 3},
		{ID: "b4", Kode: "BHN-004", Nama: "Gula Aren", Kategori: "Pemanis", Satuan: "Kg", Stok: 2, Min: 1, Prediksi: 2},
		{ID: "b5", Kode: "BHN-005", Nama: "Gula Pasir", Kategori: "Pemanis", Satuan: "Kg", Stok: 5, Min: 2, Prediksi: 2},
		{ID: "b6", Kode: "BHN-006", Nama: "Biji Kopi", Kategori: "Kopi", Satuan: "Kg", Stok: 4, Min: 2, Prediksi: 3},
	}
}

// OrderCodeFor generates a TRX-YYMMDD-NNN formatted transaction code.
func OrderCodeFor(t time.Time, seq int) string {
	return fmt.Sprintf("TRX-%02d%02d%02d-%03d", t.Year()%100, int(t.Month()), t.Day(), seq)
}

// DefaultSeedOrders returns sample historical & today's orders so Pesanan & Laporan are immediately populated.
func DefaultSeedOrders() ([]model.Order, int) {
	now := time.Now()
	at := func(h, m int) string {
		d := time.Date(now.Year(), now.Month(), now.Day(), h, m, 0, 0, now.Location())
		if d.After(now) {
			d = now.Add(-30 * time.Minute)
		}
		return d.UTC().Format(time.RFC3339)
	}

	t1 := at(9, 50)
	t2 := at(10, 15)
	t3 := at(10, 42)
	t4 := at(10, 58)

	orders := []model.Order{
		{
			ID: "o1", Code: OrderCodeFor(now.AddDate(0, 0, -2), 1),
			CreatedAt: now.AddDate(0, 0, -2).UTC().Format(time.RFC3339), PaidAt: strPtr(now.AddDate(0, 0, -2).UTC().Format(time.RFC3339)),
			Source: "Kasir", Items: []model.OrderItem{{MenuID: "m21", Name: "Pandan", Price: 24000, Qty: 2}},
			Total: 48000, PaymentMethod: strPtr("Tunai"), Paid: true, CashReceived: intPtr(50000), Change: 2000,
			Status: "selesai", StockApplied: true, Cashier: "Kasir",
		},
		{
			ID: "o2", Code: OrderCodeFor(now.AddDate(0, 0, -1), 2),
			CreatedAt: now.AddDate(0, 0, -1).UTC().Format(time.RFC3339), PaidAt: strPtr(now.AddDate(0, 0, -1).UTC().Format(time.RFC3339)),
			Source: "Kasir", Items: []model.OrderItem{{MenuID: "m2", Name: "Kopi Susu Jawa", Price: 21000, Qty: 2}},
			Total: 42000, PaymentMethod: strPtr("QRIS"), Paid: true,
			Status: "selesai", StockApplied: true, Cashier: "Kasir",
		},
		{
			ID: "o3", Code: OrderCodeFor(now, 3),
			CreatedAt: t1, Source: "Chatbot", Items: []model.OrderItem{},
			Total: 0, Paid: false, Status: "perlu_manual", StockApplied: false,
			RawText: "kopi susu yg biasa 2 sama minuman yg ijo itu", Cashier: "",
		},
		{
			ID: "o4", Code: OrderCodeFor(now, 4),
			CreatedAt: t2, PaidAt: strPtr(t2), Source: "Kasir",
			Items: []model.OrderItem{{MenuID: "m18", Name: "Cappuccino", Price: 21000, Qty: 1}},
			Total: 21000, PaymentMethod: strPtr("Tunai"), Paid: true, CashReceived: intPtr(50000), Change: 29000,
			Status: "selesai", StockApplied: true, Cashier: "Kasir",
		},
		{
			ID: "o5", Code: OrderCodeFor(now, 5),
			CreatedAt: t3, PaidAt: strPtr(t3), Source: "Kasir",
			Items: []model.OrderItem{{MenuID: "m2", Name: "Kopi Susu Jawa", Price: 21000, Qty: 2}},
			Total: 42000, PaymentMethod: strPtr("QRIS"), Paid: true,
			Status: "diproses", StockApplied: true, Cashier: "Kasir",
		},
		{
			ID: "o6", Code: OrderCodeFor(now, 6),
			CreatedAt: t4, Source: "Chatbot", Customer: "Rani",
			Items: []model.OrderItem{
				{MenuID: "m16", Name: "Americano", Price: 21000, Qty: 1},
				{MenuID: "m4", Name: "Yakult", Price: 23000, Qty: 1},
			},
			Total: 44000, PaymentMethod: strPtr("QRIS"), Paid: false,
			Status: "baru", StockApplied: false, Cashier: "",
		},
	}

	return orders, len(orders)
}

