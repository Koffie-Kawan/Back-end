package service

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/koffi-kawan/platform-backend/internal/model"
	"github.com/koffi-kawan/platform-backend/internal/repository"
)

// DomainValidationError represents a business-rule / input validation failure with an Indonesian user-facing message.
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

// KoffieService encapsulates all Koffie Kawan operational & AI chat orchestration business logic.
type KoffieService interface {
	Bootstrap(ctx context.Context, userID string) (*model.BootstrapData, error)
	ResetDemoData(ctx context.Context, userID string) (*model.BootstrapData, error)

	// Menus
	ListMenus(ctx context.Context) ([]model.Menu, error)
	CreateMenu(ctx context.Context, req model.MenuRequest) (*model.Menu, error)
	UpdateMenu(ctx context.Context, id string, req model.MenuRequest) (*model.Menu, error)
	ToggleMenu(ctx context.Context, id string) (*model.Menu, error)
	DeleteMenu(ctx context.Context, id string) error

	// Ingredients & Stock
	ListIngredients(ctx context.Context) ([]model.Ingredient, error)
	CreateIngredient(ctx context.Context, req model.IngredientRequest) (*model.Ingredient, error)
	UpdateIngredient(ctx context.Context, id string, req model.IngredientRequest) (*model.Ingredient, error)
	MutateStock(ctx context.Context, id string, req model.StockMutationRequest) (*model.Ingredient, *model.Movement, error)
	DeleteIngredient(ctx context.Context, id string) error
	ListMovements(ctx context.Context) ([]model.Movement, error)

	// Recipes
	ListRecipes(ctx context.Context) ([]model.Recipe, error)
	CreateRecipe(ctx context.Context, req model.RecipeRequest) (*model.Recipe, error)
	UpdateRecipe(ctx context.Context, id string, req model.RecipeRequest) (*model.Recipe, error)
	DeleteRecipe(ctx context.Context, id string) error

	// Transactions / Orders
	ListTransactions(ctx context.Context) ([]model.Transaction, error)
	GetTransactionByID(ctx context.Context, id string) (*model.Transaction, error)
	CreateTransaction(ctx context.Context, req model.CreateTransactionRequest) (*model.Transaction, error)

	// AI Chat Orchestration & Analytics
	ChatWithAI(ctx context.Context, userID, jwtRole string, req model.AIChatRequest) (*model.AIChatLog, error)
	ListAIHistory(ctx context.Context, userID string) ([]model.AIChatLog, error)
	ClearAIHistory(ctx context.Context, userID string) error
	GetStockPrediction(ctx context.Context) (map[string]interface{}, error)
}

type koffieService struct {
	repo  repository.KoffieRepository
	aiSvc AIService
}

// NewKoffieService creates a new KoffieService instance.
func NewKoffieService(repo repository.KoffieRepository, aiSvc AIService) KoffieService {
	return &koffieService{
		repo:  repo,
		aiSvc: aiSvc,
	}
}

func round4(n float64) float64 {
	return math.Round(n*10000) / 10000
}

func todayISO() string {
	return time.Now().Format("2006-01-02")
}

func (s *koffieService) Bootstrap(ctx context.Context, userID string) (*model.BootstrapData, error) {
	menus, err := s.repo.ListMenus(ctx)
	if err != nil {
		return nil, err
	}
	ingredients, err := s.repo.ListIngredients(ctx)
	if err != nil {
		return nil, err
	}
	recipes, err := s.repo.ListRecipes(ctx)
	if err != nil {
		return nil, err
	}
	txs, err := s.repo.ListTransactions(ctx)
	if err != nil {
		return nil, err
	}
	movements, err := s.repo.ListMovements(ctx)
	if err != nil {
		return nil, err
	}
	aiLogs, err := s.repo.ListAIChatLogs(ctx, userID)
	if err != nil {
		return nil, err
	}
	return &model.BootstrapData{
		Menus:        menus,
		Ingredients:  ingredients,
		Recipes:      recipes,
		Transactions: txs,
		Movements:    movements,
		AIHistory:    aiLogs,
	}, nil
}

func (s *koffieService) ResetDemoData(ctx context.Context, userID string) (*model.BootstrapData, error) {
	if err := s.repo.ResetDemoData(ctx); err != nil {
		return nil, err
	}
	return s.Bootstrap(ctx, userID)
}

/* ---------------- Menus ---------------- */

func (s *koffieService) ListMenus(ctx context.Context) ([]model.Menu, error) {
	return s.repo.ListMenus(ctx)
}

func (s *koffieService) CreateMenu(ctx context.Context, req model.MenuRequest) (*model.Menu, error) {
	name := strings.TrimSpace(req.Name)
	category := strings.TrimSpace(req.Category)
	if name == "" || category == "" || req.Price <= 0 {
		return nil, newValidationErr("Lengkapi nama, kategori, dan harga lebih dari 0.")
	}
	menus, err := s.repo.ListMenus(ctx)
	if err != nil {
		return nil, err
	}
	for _, m := range menus {
		if strings.EqualFold(m.Name, name) {
			return nil, newValidationErr(fmt.Sprintf(`Menu "%s" sudah ada.`, m.Name))
		}
	}
	id, err := s.repo.NextMenuID(ctx)
	if err != nil {
		return nil, err
	}
	active := true
	if req.Active != nil {
		active = *req.Active
	}
	menu := &model.Menu{
		ID:       id,
		Name:     name,
		Category: category,
		Price:    req.Price,
		Active:   active,
		Image:    req.Image,
	}
	if err := s.repo.UpsertMenu(ctx, menu); err != nil {
		return nil, err
	}
	return menu, nil
}

func (s *koffieService) UpdateMenu(ctx context.Context, id string, req model.MenuRequest) (*model.Menu, error) {
	existing, err := s.repo.GetMenuByID(ctx, id)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(req.Name)
	category := strings.TrimSpace(req.Category)
	if name == "" || category == "" || req.Price <= 0 {
		return nil, newValidationErr("Lengkapi nama, kategori, dan harga lebih dari 0.")
	}
	menus, err := s.repo.ListMenus(ctx)
	if err != nil {
		return nil, err
	}
	for _, m := range menus {
		if strings.EqualFold(m.Name, name) && m.ID != id {
			return nil, newValidationErr(fmt.Sprintf(`Menu "%s" sudah ada.`, m.Name))
		}
	}
	existing.Name = name
	existing.Category = category
	existing.Price = req.Price
	if req.Active != nil {
		existing.Active = *req.Active
	}
	existing.Image = req.Image
	if err := s.repo.UpsertMenu(ctx, existing); err != nil {
		return nil, err
	}
	return existing, nil
}

func (s *koffieService) ToggleMenu(ctx context.Context, id string) (*model.Menu, error) {
	existing, err := s.repo.GetMenuByID(ctx, id)
	if err != nil {
		return nil, err
	}
	existing.Active = !existing.Active
	if err := s.repo.UpsertMenu(ctx, existing); err != nil {
		return nil, err
	}
	return existing, nil
}

func (s *koffieService) DeleteMenu(ctx context.Context, id string) error {
	return s.repo.DeleteMenu(ctx, id)
}

/* ---------------- Ingredients & Stock ---------------- */

func (s *koffieService) ListIngredients(ctx context.Context) ([]model.Ingredient, error) {
	return s.repo.ListIngredients(ctx)
}

func (s *koffieService) ListMovements(ctx context.Context) ([]model.Movement, error) {
	return s.repo.ListMovements(ctx)
}

func (s *koffieService) CreateIngredient(ctx context.Context, req model.IngredientRequest) (*model.Ingredient, error) {
	name := strings.TrimSpace(req.Name)
	category := strings.TrimSpace(req.Category)
	unit := strings.TrimSpace(req.Unit)
	recipeUnit := strings.TrimSpace(req.RecipeUnit)
	if name == "" || category == "" || unit == "" || recipeUnit == "" || req.Contents <= 0 || req.BuyPrice < 0 {
		return nil, newValidationErr("Lengkapi semua data bahan baku dengan nilai yang valid.")
	}
	list, err := s.repo.ListIngredients(ctx)
	if err != nil {
		return nil, err
	}
	for _, b := range list {
		if strings.EqualFold(b.Name, name) {
			return nil, newValidationErr("Bahan baku dengan nama tersebut sudah ada.")
		}
	}
	id, err := s.repo.NextIngredientID(ctx)
	if err != nil {
		return nil, err
	}
	ing := &model.Ingredient{
		ID:         id,
		Name:       name,
		Category:   category,
		Unit:       unit,
		RecipeUnit: recipeUnit,
		Contents:   req.Contents,
		BuyPrice:   req.BuyPrice,
		Stock:      nil,
		Minimum:    nil,
	}
	if err := s.repo.UpsertIngredient(ctx, ing); err != nil {
		return nil, err
	}
	return ing, nil
}

func (s *koffieService) UpdateIngredient(ctx context.Context, id string, req model.IngredientRequest) (*model.Ingredient, error) {
	existing, err := s.repo.GetIngredientByID(ctx, id)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(req.Name)
	category := strings.TrimSpace(req.Category)
	unit := strings.TrimSpace(req.Unit)
	recipeUnit := strings.TrimSpace(req.RecipeUnit)
	if name == "" || category == "" || unit == "" || recipeUnit == "" || req.Contents <= 0 || req.BuyPrice < 0 {
		return nil, newValidationErr("Lengkapi semua data bahan baku dengan nilai yang valid.")
	}
	existing.Name = name
	existing.Category = category
	existing.Unit = unit
	existing.RecipeUnit = recipeUnit
	existing.Contents = req.Contents
	existing.BuyPrice = req.BuyPrice
	if err := s.repo.UpsertIngredient(ctx, existing); err != nil {
		return nil, err
	}
	return existing, nil
}

func (s *koffieService) MutateStock(ctx context.Context, id string, req model.StockMutationRequest) (*model.Ingredient, *model.Movement, error) {
	ing, err := s.repo.GetIngredientByID(ctx, id)
	if err != nil {
		return nil, nil, err
	}

	mode := strings.ToLower(strings.TrimSpace(req.Mode))
	if math.IsNaN(req.Quantity) || math.IsInf(req.Quantity, 0) || req.Quantity < 0 || (mode != "initial" && req.Quantity <= 0) {
		if mode == "initial" {
			return nil, nil, newValidationErr("Saldo awal tidak boleh negatif.")
		}
		return nil, nil, newValidationErr("Jumlah harus lebih besar dari 0.")
	}

	var before *float64
	if ing.Stock != nil {
		b := *ing.Stock
		before = &b
	}

	var after float64
	var movType string

	switch mode {
	case "initial":
		if req.Minimum == nil || math.IsNaN(*req.Minimum) || *req.Minimum < 0 {
			return nil, nil, newValidationErr("Masukkan batas minimum yang valid.")
		}
		after = round4(req.Quantity)
		minVal := round4(*req.Minimum)
		ing.Minimum = &minVal
		movType = "Stok awal"
	case "in":
		if ing.Stock == nil {
			return nil, nil, newValidationErr("Saldo stok belum diatur. Input stok awal terlebih dahulu.")
		}
		after = round4(*ing.Stock + req.Quantity)
		movType = "Stok masuk"
	case "out":
		if ing.Stock == nil {
			return nil, nil, newValidationErr("Saldo stok belum diatur. Input stok awal terlebih dahulu.")
		}
		if *ing.Stock < req.Quantity {
			return nil, nil, newValidationErr("Stok tidak mencukupi.")
		}
		after = round4(*ing.Stock - req.Quantity)
		movType = "Stok keluar"
	default:
		return nil, nil, newValidationErr("Jenis perubahan stok tidak valid.")
	}

	ing.Stock = &after
	if err := s.repo.UpsertIngredient(ctx, ing); err != nil {
		return nil, nil, err
	}

	movID, err := s.repo.NextMovementID(ctx)
	if err != nil {
		return nil, nil, err
	}
	reason := strings.TrimSpace(req.Reason)
	if reason == "" {
		reason = "Pencatatan manual"
	}
	mov := &model.Movement{
		ID:             movID,
		IngredientID:   ing.ID,
		IngredientName: ing.Name,
		Type:           movType,
		Quantity:       round4(req.Quantity),
		Before:         before,
		After:          after,
		Date:           todayISO(),
		Reason:         reason,
	}
	if err := s.repo.AddMovement(ctx, mov); err != nil {
		return nil, nil, err
	}
	return ing, mov, nil
}

func (s *koffieService) DeleteIngredient(ctx context.Context, id string) error {
	recipes, err := s.repo.ListRecipes(ctx)
	if err != nil {
		return err
	}
	for _, r := range recipes {
		if r.IngredientID == id {
			return newValidationErr("Bahan baku ini masih digunakan dalam resep. Hapus atau ubah resep terkait terlebih dahulu.")
		}
	}
	return s.repo.DeleteIngredient(ctx, id)
}

/* ---------------- Recipes ---------------- */

func (s *koffieService) ListRecipes(ctx context.Context) ([]model.Recipe, error) {
	return s.repo.ListRecipes(ctx)
}

func (s *koffieService) CreateRecipe(ctx context.Context, req model.RecipeRequest) (*model.Recipe, error) {
	menu, err := s.repo.GetMenuByID(ctx, req.MenuID)
	if err != nil {
		return nil, newValidationErr("Pilih menu dan bahan baku yang valid, lalu isi takaran lebih dari 0.")
	}
	ing, err := s.repo.GetIngredientByID(ctx, req.IngredientID)
	if err != nil {
		return nil, newValidationErr("Pilih menu dan bahan baku yang valid, lalu isi takaran lebih dari 0.")
	}
	if math.IsNaN(req.Quantity) || req.Quantity <= 0 {
		return nil, newValidationErr("Pilih menu dan bahan baku yang valid, lalu isi takaran lebih dari 0.")
	}
	id, err := s.repo.NextRecipeID(ctx)
	if err != nil {
		return nil, err
	}
	rec := &model.Recipe{
		ID:             id,
		MenuID:         menu.ID,
		MenuName:       menu.Name,
		IngredientID:   ing.ID,
		IngredientName: ing.Name,
		Quantity:       req.Quantity,
		Unit:           ing.RecipeUnit,
	}
	if err := s.repo.UpsertRecipe(ctx, rec); err != nil {
		return nil, err
	}
	return rec, nil
}

func (s *koffieService) UpdateRecipe(ctx context.Context, id string, req model.RecipeRequest) (*model.Recipe, error) {
	existing, err := s.repo.GetRecipeByID(ctx, id)
	if err != nil {
		return nil, err
	}
	menu, err := s.repo.GetMenuByID(ctx, req.MenuID)
	if err != nil {
		return nil, newValidationErr("Pilih menu dan bahan baku yang valid, lalu isi takaran lebih dari 0.")
	}
	ing, err := s.repo.GetIngredientByID(ctx, req.IngredientID)
	if err != nil {
		return nil, newValidationErr("Pilih menu dan bahan baku yang valid, lalu isi takaran lebih dari 0.")
	}
	if math.IsNaN(req.Quantity) || req.Quantity <= 0 {
		return nil, newValidationErr("Pilih menu dan bahan baku yang valid, lalu isi takaran lebih dari 0.")
	}
	existing.MenuID = menu.ID
	existing.MenuName = menu.Name
	existing.IngredientID = ing.ID
	existing.IngredientName = ing.Name
	existing.Quantity = req.Quantity
	existing.Unit = ing.RecipeUnit
	if err := s.repo.UpsertRecipe(ctx, existing); err != nil {
		return nil, err
	}
	return existing, nil
}

func (s *koffieService) DeleteRecipe(ctx context.Context, id string) error {
	return s.repo.DeleteRecipe(ctx, id)
}

/* ---------------- Transactions / POS & Chatbot Orders ---------------- */

func (s *koffieService) ListTransactions(ctx context.Context) ([]model.Transaction, error) {
	return s.repo.ListTransactions(ctx)
}

func (s *koffieService) GetTransactionByID(ctx context.Context, id string) (*model.Transaction, error) {
	return s.repo.GetTransactionByID(ctx, id)
}

func (s *koffieService) CreateTransaction(ctx context.Context, req model.CreateTransactionRequest) (*model.Transaction, error) {
	if len(req.Items) == 0 {
		return nil, newValidationErr("Tambahkan minimal satu menu ke pesanan.")
	}
	method := strings.TrimSpace(req.PaymentMethod)
	if method == "" {
		return nil, newValidationErr("Pilih metode pembayaran.")
	}
	if !validPaymentMethods[method] {
		return nil, newValidationErr("Metode pembayaran tidak dikenal.")
	}

	menus, err := s.repo.ListMenus(ctx)
	if err != nil {
		return nil, err
	}
	menuMap := make(map[string]model.Menu, len(menus))
	for _, m := range menus {
		menuMap[m.ID] = m
	}

	mergedQty := make(map[string]int)
	orderMenuIDs := make([]string, 0, len(req.Items))
	for _, in := range req.Items {
		qty := in.Quantity
		if qty <= 0 {
			qty = in.Qty
		}
		if qty <= 0 {
			continue
		}
		if _, exists := menuMap[in.MenuID]; !exists {
			return nil, newValidationErr(fmt.Sprintf("Menu %s tidak ditemukan.", in.MenuID))
		}
		if _, seen := mergedQty[in.MenuID]; !seen {
			orderMenuIDs = append(orderMenuIDs, in.MenuID)
		}
		mergedQty[in.MenuID] += qty
	}
	if len(orderMenuIDs) == 0 {
		return nil, newValidationErr("Tambahkan minimal satu menu ke pesanan.")
	}

	items := make([]model.TransactionItem, 0, len(orderMenuIDs))
	total := 0
	for _, mID := range orderMenuIDs {
		m := menuMap[mID]
		qty := mergedQty[mID]
		lineTotal := m.Price * qty
		items = append(items, model.TransactionItem{
			MenuID:    m.ID,
			MenuName:  m.Name,
			Category:  m.Category,
			Quantity:  qty,
			UnitPrice: m.Price,
			Total:     lineTotal,
		})
		total += lineTotal
	}

	var cashReceived *int
	change := 0
	if method == "Tunai" {
		if req.CashReceived == nil || *req.CashReceived < total {
			return nil, newValidationErr("Uang diterima harus sama dengan atau lebih besar dari total.")
		}
		cr := *req.CashReceived
		cashReceived = &cr
		change = cr - total
	} else {
		cr := total
		cashReceived = &cr
	}

	recipes, err := s.repo.ListRecipes(ctx)
	if err != nil {
		return nil, err
	}
	ingredients, err := s.repo.ListIngredients(ctx)
	if err != nil {
		return nil, err
	}
	ingMap := make(map[string]model.Ingredient, len(ingredients))
	for _, ing := range ingredients {
		ingMap[ing.ID] = ing
	}

	// Calculate recipe needs
	needs := make(map[string]float64)
	needOrder := make([]string, 0)
	everyMenuHasRecipe := true
	for _, it := range items {
		hasRecipe := false
		for _, rec := range recipes {
			if rec.MenuID == it.MenuID {
				hasRecipe = true
				if _, seen := needs[rec.IngredientID]; !seen {
					needOrder = append(needOrder, rec.IngredientID)
				}
				needs[rec.IngredientID] = round4(needs[rec.IngredientID] + rec.Quantity*float64(it.Quantity))
			}
		}
		if !hasRecipe {
			everyMenuHasRecipe = false
		}
	}

	// Validate stock for configured ingredients (stock != nil)
	allConfigured := everyMenuHasRecipe
	for _, ingID := range needOrder {
		reqQty := needs[ingID]
		ing, ok := ingMap[ingID]
		if !ok || ing.Stock == nil {
			allConfigured = false
			continue
		}
		if *ing.Stock+1e-9 < reqQty {
			return nil, newValidationErr(fmt.Sprintf("Stok %s tidak mencukupi.", ing.Name))
		}
	}

	dateStr := todayISO()
	seq, err := s.repo.NextTransactionSeq(ctx)
	if err != nil {
		return nil, err
	}
	txID := repository.TransactionIDFor(dateStr, seq)

	servedBy := strings.TrimSpace(req.ServedBy)
	if servedBy == "" {
		servedBy = "Kasir"
	}
	source := strings.TrimSpace(req.Source)
	if source == "" {
		source = "POS"
	}

	tx := &model.Transaction{
		ID:            txID,
		Date:          dateStr,
		Items:         items,
		Total:         total,
		PaymentMethod: method,
		CustomerName:  strings.TrimSpace(req.CustomerName),
		ServedBy:      servedBy,
		Source:        source,
		CashReceived:  cashReceived,
		Change:        change,
		StockDeducted: allConfigured && len(needOrder) > 0,
		RawText:       strings.TrimSpace(req.RawText),
	}

	if err := s.repo.CreateTransaction(ctx, tx); err != nil {
		return nil, err
	}

	// Deduct stock for every ingredient whose stock has been configured
	for _, ingID := range needOrder {
		ing, ok := ingMap[ingID]
		if !ok || ing.Stock == nil {
			continue
		}
		qty := needs[ingID]
		beforeVal := *ing.Stock
		afterVal := round4(beforeVal - qty)
		if afterVal < 0 {
			afterVal = 0
		}
		ing.Stock = &afterVal
		if err := s.repo.UpsertIngredient(ctx, &ing); err != nil {
			return nil, err
		}
		movID, err := s.repo.NextMovementID(ctx)
		if err != nil {
			return nil, err
		}
		_ = s.repo.AddMovement(ctx, &model.Movement{
			ID:             movID,
			TransactionID:  txID,
			IngredientID:   ing.ID,
			IngredientName: ing.Name,
			Type:           "Pemakaian pesanan",
			Quantity:       qty,
			Before:         &beforeVal,
			After:          afterVal,
			Date:           dateStr,
			Reason:         txID,
		})
	}

	if req.ChatLogID != nil && *req.ChatLogID > 0 {
		_ = s.repo.LinkAIChatLogOrder(ctx, *req.ChatLogID, tx.ID)
	}

	return tx, nil
}

/* ---------------- AI Chat Orchestration ---------------- */

func mapJWTRoleToAIRole(jwtRole string) string {
	switch strings.ToLower(strings.TrimSpace(jwtRole)) {
	case "owner", "pemilik":
		return "pemilik"
	default:
		return "kasir"
	}
}

func (s *koffieService) ChatWithAI(ctx context.Context, userID, jwtRole string, req model.AIChatRequest) (*model.AIChatLog, error) {
	msg := strings.TrimSpace(req.Message)
	if msg == "" {
		return nil, newValidationErr("Pesan tidak boleh kosong.")
	}
	if s.aiSvc == nil {
		return nil, ErrAIServiceUnavailable
	}

	aiRole := mapJWTRoleToAIRole(jwtRole)
	sessionID := strings.TrimSpace(req.SessionID)
	if sessionID == "" {
		sessionID = uuid.NewString()
	}

	menus, err := s.repo.ListMenus(ctx)
	if err != nil {
		return nil, err
	}
	ingredients, err := s.repo.ListIngredients(ctx)
	if err != nil {
		return nil, err
	}
	txs, err := s.repo.ListTransactions(ctx)
	if err != nil {
		return nil, err
	}

	aiMenus := make([]map[string]interface{}, 0, len(menus))
	for _, m := range menus {
		aiMenus = append(aiMenus, map[string]interface{}{
			"id":       m.ID,
			"nama":     m.Name,
			"harga":    m.Price,
			"kategori": m.Category,
			"aktif":    m.Active,
		})
	}

	// Convert recipeUnit stock to purchase unit stock expected by AI Chatbot analytics.py
	aiStock := make([]map[string]interface{}, 0, len(ingredients))
	for _, ing := range ingredients {
		if ing.Stock == nil || ing.Contents <= 0 {
			continue
		}
		minUnits := 0.0
		if ing.Minimum != nil {
			minUnits = round4(*ing.Minimum / ing.Contents)
		}
		aiStock = append(aiStock, map[string]interface{}{
			"nama":   ing.Name,
			"stok":   round4(*ing.Stock / ing.Contents),
			"min":    minUnits,
			"satuan": ing.Unit,
		})
	}

	aiOrders := make([]map[string]interface{}, 0, len(txs))
	for _, tx := range txs {
		orderItems := make([]map[string]interface{}, 0, len(tx.Items))
		for _, it := range tx.Items {
			orderItems = append(orderItems, map[string]interface{}{
				"name": it.MenuName,
				"qty":  it.Quantity,
			})
		}
		src := tx.ServedBy
		if src != "Chatbot" {
			src = "Kasir"
		}
		aiOrders = append(aiOrders, map[string]interface{}{
			"createdAt":     tx.Date,
			"paidAt":        tx.Date,
			"paid":          true,
			"paymentMethod": tx.PaymentMethod,
			"total":         tx.Total,
			"source":        src,
			"items":         orderItems,
		})
	}

	ctxPayload := map[string]interface{}{
		"role":   aiRole,
		"now":    time.Now().Format(time.RFC3339),
		"menus":  aiMenus,
		"orders": aiOrders,
	}
	if len(aiStock) > 0 {
		ctxPayload["stock"] = aiStock
	}

	aiResp, err := s.aiSvc.RunInference(ctx, model.AIInferenceRequest{
		Task: "chat",
		Payload: map[string]interface{}{
			"message":    msg,
			"session_id": sessionID,
			"context":    ctxPayload,
		},
	})
	if err != nil {
		return nil, err
	}

	res := aiResp.Result
	logEntry := &model.AIChatLog{
		SessionID: sessionID,
		UserID:    userID,
		Role:      aiRole,
		Message:   msg,
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
	if v, ok := res["intent"].(string); ok {
		logEntry.Intent = v
	}
	if v, ok := res["confidence"].(float64); ok {
		logEntry.Confidence = v
	}
	if v, ok := res["reply"].(string); ok {
		logEntry.Reply = v
	}
	if v, ok := res["order_draft"].(map[string]interface{}); ok {
		logEntry.OrderDraft = v
	}
	if v, ok := res["sources"]; ok {
		logEntry.Sources = v
	}
	if v, ok := res["needs_manual_input"].(bool); ok {
		logEntry.NeedsManualInput = v
	}
	if v, ok := res["fallback_used"].(bool); ok {
		logEntry.FallbackUsed = v
	}
	if v, ok := res["latency_ms"].(float64); ok {
		logEntry.LatencyMs = int(v)
	}

	_ = s.repo.AddAIChatLog(ctx, logEntry)
	return logEntry, nil
}

func (s *koffieService) ListAIHistory(ctx context.Context, userID string) ([]model.AIChatLog, error) {
	return s.repo.ListAIChatLogs(ctx, userID)
}

func (s *koffieService) ClearAIHistory(ctx context.Context, userID string) error {
	return s.repo.ClearAIChatLogs(ctx, userID)
}

func (s *koffieService) GetStockPrediction(ctx context.Context) (map[string]interface{}, error) {
	if s.aiSvc == nil {
		return nil, ErrAIServiceUnavailable
	}
	ingredients, err := s.repo.ListIngredients(ctx)
	if err != nil {
		return nil, err
	}
	recipes, err := s.repo.ListRecipes(ctx)
	if err != nil {
		return nil, err
	}
	txs, err := s.repo.ListTransactions(ctx)
	if err != nil {
		return nil, err
	}

	aiResp, err := s.aiSvc.RunInference(ctx, model.AIInferenceRequest{
		Task: "stock_prediction",
		Payload: map[string]interface{}{
			"ingredients":  ingredients,
			"recipes":      recipes,
			"transactions": txs,
		},
	})
	if err != nil {
		return nil, err
	}
	return aiResp.Result, nil
}
