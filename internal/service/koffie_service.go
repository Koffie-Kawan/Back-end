package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/koffi-kawan/platform-backend/internal/model"
	"github.com/koffi-kawan/platform-backend/internal/repository"
)

// DomainValidationError represents a business-rule / input validation failure with a user-facing message.
type DomainValidationError struct {
	Message string
}

func (e *DomainValidationError) Error() string {
	return e.Message
}

func newValidationErr(msg string) error {
	return &DomainValidationError{Message: msg}
}

var validPaymentMethods = map[string]bool{
	"Tunai":    true,
	"QRIS":     true,
	"Transfer": true,
}

var bhnCodePattern = regexp.MustCompile(`^BHN-(\d+)$`)

// KoffieService encapsulates all Koffie Kawan operational business logic.
type KoffieService interface {
	Bootstrap(ctx context.Context) (*model.BootstrapData, error)

	ListMenus(ctx context.Context) ([]model.Menu, error)
	SaveMenu(ctx context.Context, id string, req model.SaveMenuRequest) (*model.Menu, error)
	ToggleMenu(ctx context.Context, id string) (*model.Menu, error)

	ListBahan(ctx context.Context) ([]model.Bahan, error)
	CreateBahanWithStock(ctx context.Context, req model.CreateBahanRequest) (*model.Bahan, error)
	UpdateBahan(ctx context.Context, id string, req model.UpdateBahanRequest) (*model.Bahan, error)
	StockIn(ctx context.Context, bahanID string, req model.StockAdjustRequest) (*model.Bahan, error)
	StockOut(ctx context.Context, bahanID string, req model.StockAdjustRequest) (*model.Bahan, error)
	ListStockLogs(ctx context.Context) ([]model.StockLog, error)

	ListOrders(ctx context.Context) ([]model.Order, error)
	GetOrderByID(ctx context.Context, id string) (*model.Order, error)
	CreateOrder(ctx context.Context, req model.CreateOrderRequest) (*model.Order, error)
	PayOrder(ctx context.Context, id string, req model.PayOrderRequest) (*model.Order, error)
	SetOrderStatus(ctx context.Context, id, status string) error
	CreateChatbotOrder(ctx context.Context, req model.CreateOrderRequest) (*model.Order, error)
	CreateUnrecognizedChatOrder(ctx context.Context, rawText string) (*model.Order, error)

	ResetDemoData(ctx context.Context) (*model.BootstrapData, error)
}

type koffieService struct {
	repo repository.KoffieRepository
}

// NewKoffieService creates a new KoffieService instance.
func NewKoffieService(repo repository.KoffieRepository) KoffieService {
	return &koffieService{repo: repo}
}

func round3(n float64) float64 {
	return math.Round(n*1000) / 1000
}

func shortID(prefix string) string {
	return prefix + strings.ReplaceAll(uuid.NewString(), "-", "")[:10]
}

// recipeFor mirrors Koffie Kawan ingredient consumption per 1 serving.
func recipeFor(nama string) map[string]float64 {
	const kopi = 0.018
	n := strings.ToLower(strings.TrimSpace(nama))
	switch {
	case n == "extra espresso":
		return map[string]float64{"b6": 0.009}
	case n == "extra sirup":
		return map[string]float64{"b1": 0.03}
	case strings.HasPrefix(n, "kopi susu jawa"):
		return map[string]float64{"b6": kopi, "b2": 0.1, "b4": 0.025}
	case strings.HasPrefix(n, "kopi susu pisang"):
		return map[string]float64{"b6": kopi, "b2": 0.1, "b4": 0.015, "b1": 0.03}
	case strings.HasPrefix(n, "kopi susu"):
		return map[string]float64{"b6": kopi, "b2": 0.1, "b4": 0.015}
	case strings.Contains(n, "yakult"):
		return map[string]float64{"b1": 0.03, "b5": 0.01}
	case n == "americano" || n == "long black":
		return map[string]float64{"b6": kopi}
	case n == "cappuccino" || n == "coffee latte":
		return map[string]float64{"b6": kopi, "b2": 0.15}
	case n == "caramel" || n == "pandan" || n == "hazelnut" || n == "vanilla" || n == "butterscotch":
		return map[string]float64{"b6": kopi, "b2": 0.12, "b1": 0.04}
	default:
		return map[string]float64{"b2": 0.15, "b3": 0.05, "b1": 0.03}
	}
}

func calculateConsumption(items []model.OrderItem, menus []model.Menu) map[string]float64 {
	menuByID := make(map[string]model.Menu, len(menus))
	for _, m := range menus {
		menuByID[m.ID] = m
	}

	need := make(map[string]float64)
	for _, it := range items {
		name := it.Name
		if m, ok := menuByID[it.MenuID]; ok {
			name = m.Nama
		}
		for bid, per := range recipeFor(name) {
			need[bid] = round3(need[bid] + per*float64(it.Qty))
		}
	}
	return need
}

func checkStockAvailability(need map[string]float64, bahanList []model.Bahan) []string {
	bahanByID := make(map[string]model.Bahan, len(bahanList))
	for _, b := range bahanList {
		bahanByID[b.ID] = b
	}

	var short []string
	for bid, qty := range need {
		if b, ok := bahanByID[bid]; ok {
			if b.Stok+1e-9 < qty {
				short = append(short, fmt.Sprintf("%s (butuh %g %s, tersisa %g)", b.Nama, qty, b.Satuan, b.Stok))
			}
		}
	}
	return short
}

func normalizeOrderItems(items []model.OrderItem) []model.OrderItem {
	merged := make(map[string]model.OrderItem)
	orderKeys := make([]string, 0, len(items))
	for _, i := range items {
		if i.Qty < 1 {
			continue
		}
		if existing, ok := merged[i.MenuID]; ok {
			existing.Qty += i.Qty
			merged[i.MenuID] = existing
		} else {
			orderKeys = append(orderKeys, i.MenuID)
			merged[i.MenuID] = model.OrderItem{
				MenuID: i.MenuID,
				Name:   i.Name,
				Price:  i.Price,
				Qty:    i.Qty,
			}
		}
	}
	clean := make([]model.OrderItem, 0, len(orderKeys))
	for _, k := range orderKeys {
		clean = append(clean, merged[k])
	}
	return clean
}

func validatePayment(method *string, total int, cashReceived *int) error {
	if method == nil || strings.TrimSpace(*method) == "" {
		return newValidationErr("Pilih metode bayar dulu.")
	}
	if !validPaymentMethods[*method] {
		return newValidationErr("Metode bayar tidak dikenal.")
	}
	if *method == "Tunai" {
		if cashReceived == nil || *cashReceived <= 0 {
			return newValidationErr("Isi uang yang diterima.")
		}
		if *cashReceived < total {
			return newValidationErr("Uang yang diterima kurang dari total.")
		}
	}
	return nil
}

func (s *koffieService) Bootstrap(ctx context.Context) (*model.BootstrapData, error) {
	menus, err := s.repo.ListMenus(ctx)
	if err != nil {
		return nil, err
	}
	bahan, err := s.repo.ListBahan(ctx)
	if err != nil {
		return nil, err
	}
	orders, err := s.repo.ListOrders(ctx)
	if err != nil {
		return nil, err
	}
	logs, err := s.repo.ListStockLogs(ctx)
	if err != nil {
		return nil, err
	}
	return &model.BootstrapData{
		Menu:      menus,
		Bahan:     bahan,
		Orders:    orders,
		StockLogs: logs,
	}, nil
}

/* ---------------- Menu ---------------- */

func (s *koffieService) ListMenus(ctx context.Context) ([]model.Menu, error) {
	return s.repo.ListMenus(ctx)
}

func (s *koffieService) SaveMenu(ctx context.Context, id string, req model.SaveMenuRequest) (*model.Menu, error) {
	nama := strings.TrimSpace(req.Nama)
	if nama == "" {
		return nil, newValidationErr("Nama menu wajib diisi.")
	}
	if math.IsNaN(req.Harga) || math.IsInf(req.Harga, 0) || req.Harga <= 0 {
		return nil, newValidationErr("Harga harus berupa angka lebih dari 0.")
	}

	menus, err := s.repo.ListMenus(ctx)
	if err != nil {
		return nil, err
	}
	for _, m := range menus {
		if strings.EqualFold(m.Nama, nama) && m.ID != id {
			return nil, newValidationErr(fmt.Sprintf(`Menu "%s" sudah ada.`, m.Nama))
		}
	}

	var menu *model.Menu
	if id != "" {
		existing, err := s.repo.GetMenuByID(ctx, id)
		if err != nil {
			return nil, err
		}
		existing.Nama = nama
		existing.Harga = int(req.Harga)
		if strings.TrimSpace(req.Kategori) != "" {
			existing.Kategori = strings.TrimSpace(req.Kategori)
		}
		if req.HasFoto {
			existing.Foto = req.Foto
		}
		menu = existing
	} else {
		grup := strings.TrimSpace(req.Grup)
		if grup == "" {
			grup = "Minuman"
		}
		kategori := strings.TrimSpace(req.Kategori)
		if kategori == "" {
			kategori = "Kopi"
		}
		menu = &model.Menu{
			ID:       shortID("m"),
			Nama:     nama,
			Harga:    int(req.Harga),
			Kategori: kategori,
			Grup:     grup,
			Aktif:    true,
			Foto:     req.Foto,
		}
	}

	if err := s.repo.UpsertMenu(ctx, menu); err != nil {
		return nil, err
	}
	return menu, nil
}

func (s *koffieService) ToggleMenu(ctx context.Context, id string) (*model.Menu, error) {
	menu, err := s.repo.GetMenuByID(ctx, id)
	if err != nil {
		return nil, err
	}
	menu.Aktif = !menu.Aktif
	if err := s.repo.UpsertMenu(ctx, menu); err != nil {
		return nil, err
	}
	return menu, nil
}

/* ---------------- Bahan & Stok ---------------- */

func (s *koffieService) ListBahan(ctx context.Context) ([]model.Bahan, error) {
	return s.repo.ListBahan(ctx)
}

func (s *koffieService) ListStockLogs(ctx context.Context) ([]model.StockLog, error) {
	return s.repo.ListStockLogs(ctx)
}

func (s *koffieService) CreateBahanWithStock(ctx context.Context, req model.CreateBahanRequest) (*model.Bahan, error) {
	nama := strings.TrimSpace(req.Nama)
	kategori := strings.TrimSpace(req.Kategori)
	satuan := strings.TrimSpace(req.Satuan)
	if nama == "" {
		return nil, newValidationErr("Nama bahan wajib diisi.")
	}
	if kategori == "" {
		return nil, newValidationErr("Kategori bahan wajib diisi.")
	}
	if satuan == "" {
		return nil, newValidationErr("Satuan bahan wajib diisi.")
	}
	if math.IsNaN(req.Qty) || math.IsInf(req.Qty, 0) || req.Qty <= 0 {
		return nil, newValidationErr("Jumlah harus lebih dari 0.")
	}
	if math.IsNaN(req.Min) || math.IsInf(req.Min, 0) || req.Min < 0 {
		return nil, newValidationErr("Batas minimum tidak valid.")
	}

	existingList, err := s.repo.ListBahan(ctx)
	if err != nil {
		return nil, err
	}
	maxNum := 0
	for idx, b := range existingList {
		if strings.EqualFold(strings.TrimSpace(b.Nama), nama) {
			return nil, newValidationErr("Bahan dengan nama tersebut sudah ada. Pilih bahan yang tersedia.")
		}
		if matches := bhnCodePattern.FindStringSubmatch(b.Kode); len(matches) == 2 {
			if n, err := strconv.Atoi(matches[1]); err == nil && n > maxNum {
				maxNum = n
			}
		} else if idx+1 > maxNum {
			maxNum = idx + 1
		}
	}

	bahan := &model.Bahan{
		ID:       shortID("b"),
		Kode:     fmt.Sprintf("BHN-%03d", maxNum+1),
		Nama:     nama,
		Kategori: kategori,
		Satuan:   satuan,
		Stok:     round3(req.Qty),
		Min:      round3(req.Min),
		Prediksi: 0,
		Expired:  strings.TrimSpace(req.Expired),
	}

	if err := s.repo.CreateBahan(ctx, bahan); err != nil {
		return nil, err
	}

	note := strings.TrimSpace(req.Note)
	if note == "" {
		note = "Stok awal bahan baru"
	}
	_ = s.repo.AddStockLog(ctx, &model.StockLog{
		ID:      shortID("l"),
		At:      time.Now().UTC().Format(time.RFC3339),
		BahanID: bahan.ID,
		Type:    "masuk",
		Qty:     bahan.Stok,
		Note:    note,
	})

	return bahan, nil
}

func (s *koffieService) UpdateBahan(ctx context.Context, id string, req model.UpdateBahanRequest) (*model.Bahan, error) {
	if math.IsNaN(req.Stok) || math.IsInf(req.Stok, 0) || req.Stok < 0 {
		return nil, newValidationErr("Stok tidak boleh kosong atau negatif.")
	}
	if math.IsNaN(req.Min) || math.IsInf(req.Min, 0) || req.Min < 0 {
		return nil, newValidationErr("Batas minimum tidak valid.")
	}

	b, err := s.repo.GetBahanByID(ctx, id)
	if err != nil {
		return nil, err
	}
	oldStok := b.Stok
	b.Stok = round3(req.Stok)
	b.Min = round3(req.Min)
	b.Expired = strings.TrimSpace(req.Expired)

	if err := s.repo.UpdateBahan(ctx, b); err != nil {
		return nil, err
	}

	if oldStok != b.Stok {
		_ = s.repo.AddStockLog(ctx, &model.StockLog{
			ID:      shortID("l"),
			At:      time.Now().UTC().Format(time.RFC3339),
			BahanID: b.ID,
			Type:    "koreksi",
			Qty:     b.Stok,
			Note:    fmt.Sprintf("Koreksi stok (sebelumnya %g)", oldStok),
		})
	}
	return b, nil
}

func (s *koffieService) StockIn(ctx context.Context, bahanID string, req model.StockAdjustRequest) (*model.Bahan, error) {
	if strings.TrimSpace(bahanID) == "" {
		return nil, newValidationErr("Pilih bahan dulu.")
	}
	if math.IsNaN(req.Qty) || math.IsInf(req.Qty, 0) || req.Qty <= 0 {
		return nil, newValidationErr("Jumlah harus lebih dari 0.")
	}

	b, err := s.repo.GetBahanByID(ctx, bahanID)
	if err != nil {
		return nil, err
	}
	b.Stok = round3(b.Stok + req.Qty)
	if err := s.repo.UpdateBahan(ctx, b); err != nil {
		return nil, err
	}

	note := strings.TrimSpace(req.Note)
	if note == "" {
		note = "Belanja bahan"
	}
	_ = s.repo.AddStockLog(ctx, &model.StockLog{
		ID:      shortID("l"),
		At:      time.Now().UTC().Format(time.RFC3339),
		BahanID: b.ID,
		Type:    "masuk",
		Qty:     round3(req.Qty),
		Note:    note,
	})
	return b, nil
}

func (s *koffieService) StockOut(ctx context.Context, bahanID string, req model.StockAdjustRequest) (*model.Bahan, error) {
	if strings.TrimSpace(bahanID) == "" {
		return nil, newValidationErr("Pilih bahan dulu.")
	}
	if math.IsNaN(req.Qty) || math.IsInf(req.Qty, 0) || req.Qty <= 0 {
		return nil, newValidationErr("Jumlah harus lebih dari 0.")
	}

	b, err := s.repo.GetBahanByID(ctx, bahanID)
	if err != nil {
		return nil, err
	}
	if req.Qty > b.Stok {
		return nil, newValidationErr(fmt.Sprintf("Stok %s hanya %g %s.", b.Nama, b.Stok, b.Satuan))
	}

	b.Stok = round3(b.Stok - req.Qty)
	if err := s.repo.UpdateBahan(ctx, b); err != nil {
		return nil, err
	}

	note := strings.TrimSpace(req.Note)
	if note == "" {
		note = "Stok keluar manual"
	}
	_ = s.repo.AddStockLog(ctx, &model.StockLog{
		ID:      shortID("l"),
		At:      time.Now().UTC().Format(time.RFC3339),
		BahanID: b.ID,
		Type:    "keluar",
		Qty:     round3(req.Qty),
		Note:    note,
	})
	return b, nil
}

/* ---------------- Pesanan / Orders ---------------- */

func (s *koffieService) ListOrders(ctx context.Context) ([]model.Order, error) {
	return s.repo.ListOrders(ctx)
}

func (s *koffieService) GetOrderByID(ctx context.Context, id string) (*model.Order, error) {
	return s.repo.GetOrderByID(ctx, id)
}

func (s *koffieService) deductStock(ctx context.Context, need map[string]float64, orderCode string, now time.Time) error {
	bahanList, err := s.repo.ListBahan(ctx)
	if err != nil {
		return err
	}
	for _, b := range bahanList {
		qty, ok := need[b.ID]
		if !ok || qty <= 0 {
			continue
		}
		b.Stok = round3(b.Stok - qty)
		if b.Stok < 0 {
			b.Stok = 0
		}
		if err := s.repo.UpdateBahan(ctx, &b); err != nil {
			return err
		}
		_ = s.repo.AddStockLog(ctx, &model.StockLog{
			ID:      shortID("l"),
			At:      now.UTC().Format(time.RFC3339),
			BahanID: b.ID,
			Type:    "keluar",
			Qty:     qty,
			Note:    fmt.Sprintf("Pesanan %s", orderCode),
		})
	}
	return nil
}

func (s *koffieService) CreateOrder(ctx context.Context, req model.CreateOrderRequest) (*model.Order, error) {
	clean := normalizeOrderItems(req.Items)
	if len(clean) == 0 {
		return nil, newValidationErr("Pesanan masih kosong. Tambahkan minimal 1 menu.")
	}

	total := 0
	for _, it := range clean {
		total += it.Price * it.Qty
	}

	if req.Pay {
		if err := validatePayment(req.PaymentMethod, total, req.CashReceived); err != nil {
			return nil, err
		}
	} else if req.PaymentMethod != nil && *req.PaymentMethod != "" && !validPaymentMethods[*req.PaymentMethod] {
		return nil, newValidationErr("Metode bayar tidak dikenal.")
	}

	var need map[string]float64
	if req.Pay {
		menus, err := s.repo.ListMenus(ctx)
		if err != nil {
			return nil, err
		}
		bahanList, err := s.repo.ListBahan(ctx)
		if err != nil {
			return nil, err
		}
		need = calculateConsumption(clean, menus)
		if short := checkStockAvailability(need, bahanList); len(short) > 0 {
			return nil, newValidationErr(fmt.Sprintf("Stok tidak cukup: %s. Catat stok masuk dulu.", strings.Join(short, "; ")))
		}
	}

	now := time.Now().UTC()
	nowStr := now.Format(time.RFC3339)

	source := strings.TrimSpace(req.Source)
	if source == "" {
		source = "Kasir"
	}
	cashier := strings.TrimSpace(req.Cashier)
	if cashier == "" {
		cashier = "Kasir"
	}
	status := strings.TrimSpace(req.Status)
	if status == "" {
		if req.Pay {
			status = "diproses"
		} else {
			status = "baru"
		}
	}

	var paidAt *string
	var cashReceived *int
	change := 0
	if req.Pay {
		paidAt = &nowStr
		if req.PaymentMethod != nil && *req.PaymentMethod == "Tunai" && req.CashReceived != nil {
			cr := *req.CashReceived
			cashReceived = &cr
			change = cr - total
		}
	}

	var order *model.Order
	seq := 0

	if req.ReplaceID != nil && strings.TrimSpace(*req.ReplaceID) != "" {
		existing, err := s.repo.GetOrderByID(ctx, *req.ReplaceID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return nil, newValidationErr("Pesanan tidak ditemukan.")
			}
			return nil, err
		}
		existing.Customer = strings.TrimSpace(req.Customer)
		existing.Items = clean
		existing.Total = total
		existing.PaymentMethod = req.PaymentMethod
		existing.Paid = req.Pay
		existing.PaidAt = paidAt
		existing.CashReceived = cashReceived
		existing.Change = change
		if strings.TrimSpace(req.Status) != "" {
			existing.Status = req.Status
		} else {
			existing.Status = "diproses"
		}
		existing.StockApplied = req.Pay
		existing.Cashier = cashier
		order = existing
	} else {
		var err error
		seq, err = s.repo.NextOrderSeq(ctx)
		if err != nil {
			return nil, err
		}
		order = &model.Order{
			ID:            shortID("o"),
			Code:          repository.OrderCodeFor(now, seq),
			CreatedAt:     nowStr,
			PaidAt:        paidAt,
			Source:        source,
			Customer:      strings.TrimSpace(req.Customer),
			Items:         clean,
			Total:         total,
			PaymentMethod: req.PaymentMethod,
			Paid:          req.Pay,
			CashReceived:  cashReceived,
			Change:        change,
			Status:        status,
			StockApplied:  req.Pay,
			Cashier:       cashier,
		}
	}

	if err := s.repo.UpsertOrder(ctx, order, seq); err != nil {
		return nil, err
	}

	if req.Pay && len(need) > 0 {
		if err := s.deductStock(ctx, need, order.Code, now); err != nil {
			return nil, err
		}
	}

	return order, nil
}

func (s *koffieService) PayOrder(ctx context.Context, id string, req model.PayOrderRequest) (*model.Order, error) {
	o, err := s.repo.GetOrderByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, newValidationErr("Pesanan tidak ditemukan.")
		}
		return nil, err
	}
	if o.Paid {
		return nil, newValidationErr("Pesanan ini sudah dibayar.")
	}
	if len(o.Items) == 0 {
		return nil, newValidationErr(`Pesanan belum berisi menu. Gunakan "Input manual".`)
	}

	pm := strings.TrimSpace(req.PaymentMethod)
	if err := validatePayment(&pm, o.Total, req.CashReceived); err != nil {
		return nil, err
	}

	menus, err := s.repo.ListMenus(ctx)
	if err != nil {
		return nil, err
	}
	bahanList, err := s.repo.ListBahan(ctx)
	if err != nil {
		return nil, err
	}
	need := calculateConsumption(o.Items, menus)
	if short := checkStockAvailability(need, bahanList); len(short) > 0 {
		return nil, newValidationErr(fmt.Sprintf("Stok tidak cukup: %s. Catat stok masuk dulu.", strings.Join(short, "; ")))
	}

	now := time.Now().UTC()
	nowStr := now.Format(time.RFC3339)

	o.Paid = true
	o.PaidAt = &nowStr
	o.PaymentMethod = &pm
	if pm == "Tunai" && req.CashReceived != nil {
		cr := *req.CashReceived
		o.CashReceived = &cr
		o.Change = cr - o.Total
	} else {
		o.CashReceived = nil
		o.Change = 0
	}
	o.StockApplied = true
	if strings.TrimSpace(req.Cashier) != "" {
		o.Cashier = strings.TrimSpace(req.Cashier)
	} else {
		o.Cashier = "Kasir"
	}

	if err := s.repo.UpsertOrder(ctx, o, 0); err != nil {
		return nil, err
	}
	if err := s.deductStock(ctx, need, o.Code, now); err != nil {
		return nil, err
	}

	return o, nil
}

func (s *koffieService) SetOrderStatus(ctx context.Context, id, status string) error {
	if strings.TrimSpace(status) == "" {
		return newValidationErr("Status pesanan wajib diisi.")
	}
	return s.repo.UpdateOrderStatus(ctx, id, strings.TrimSpace(status))
}

func (s *koffieService) CreateChatbotOrder(ctx context.Context, req model.CreateOrderRequest) (*model.Order, error) {
	if len(normalizeOrderItems(req.Items)) == 0 {
		return nil, newValidationErr("Pesanan masih kosong.")
	}
	if req.PaymentMethod == nil || strings.TrimSpace(*req.PaymentMethod) == "" {
		return nil, newValidationErr("Pilih metode bayar dulu.")
	}
	req.Source = "Chatbot"
	req.Pay = false
	req.Status = "baru"
	return s.CreateOrder(ctx, req)
}

func (s *koffieService) CreateUnrecognizedChatOrder(ctx context.Context, rawText string) (*model.Order, error) {
	now := time.Now().UTC()
	seq, err := s.repo.NextOrderSeq(ctx)
	if err != nil {
		return nil, err
	}
	text := rawText
	if len(text) > 300 {
		text = text[:300]
	}
	order := &model.Order{
		ID:           shortID("o"),
		Code:         repository.OrderCodeFor(now, seq),
		CreatedAt:    now.Format(time.RFC3339),
		Source:       "Chatbot",
		Customer:     "",
		Items:        []model.OrderItem{},
		Total:        0,
		Paid:         false,
		Status:       "perlu_manual",
		StockApplied: false,
		RawText:      text,
		Cashier:      "",
	}
	if err := s.repo.UpsertOrder(ctx, order, seq); err != nil {
		return nil, err
	}
	return order, nil
}

func (s *koffieService) ResetDemoData(ctx context.Context) (*model.BootstrapData, error) {
	if err := s.repo.ResetDemoData(ctx); err != nil {
		return nil, err
	}
	return s.Bootstrap(ctx)
}

