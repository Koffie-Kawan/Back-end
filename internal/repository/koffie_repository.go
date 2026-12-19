package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/koffi-kawan/platform-backend/internal/model"
)

var trailingDigits = regexp.MustCompile(`(\d+)$`)

// KoffieRepository defines data operations for Menus, Ingredients, Recipes, Transactions, Movements, and AI Chat Logs.
type KoffieRepository interface {
	// Menus
	ListMenus(ctx context.Context) ([]model.Menu, error)
	GetMenuByID(ctx context.Context, id string) (*model.Menu, error)
	NextMenuID(ctx context.Context) (string, error)
	UpsertMenu(ctx context.Context, m *model.Menu) error
	DeleteMenu(ctx context.Context, id string) error

	// Ingredients
	ListIngredients(ctx context.Context) ([]model.Ingredient, error)
	GetIngredientByID(ctx context.Context, id string) (*model.Ingredient, error)
	NextIngredientID(ctx context.Context) (string, error)
	UpsertIngredient(ctx context.Context, ing *model.Ingredient) error
	DeleteIngredient(ctx context.Context, id string) error

	// Recipes
	ListRecipes(ctx context.Context) ([]model.Recipe, error)
	GetRecipeByID(ctx context.Context, id string) (*model.Recipe, error)
	NextRecipeID(ctx context.Context) (string, error)
	UpsertRecipe(ctx context.Context, rec *model.Recipe) error
	DeleteRecipe(ctx context.Context, id string) error
	DeleteRecipesByMenuID(ctx context.Context, menuID string) error

	// Transactions
	ListTransactions(ctx context.Context) ([]model.Transaction, error)
	GetTransactionByID(ctx context.Context, id string) (*model.Transaction, error)
	NextTransactionSeq(ctx context.Context) (int, error)
	CreateTransaction(ctx context.Context, tx *model.Transaction) error

	// Movements
	ListMovements(ctx context.Context) ([]model.Movement, error)
	NextMovementID(ctx context.Context) (string, error)
	AddMovement(ctx context.Context, mov *model.Movement) error

	// AI Chat Logs
	ListAIChatLogs(ctx context.Context, userID string) ([]model.AIChatLog, error)
	AddAIChatLog(ctx context.Context, log *model.AIChatLog) error
	LinkAIChatLogOrder(ctx context.Context, logID int64, orderID string) error
	ClearAIChatLogs(ctx context.Context, userID string) error

	// Demo reset
	ResetDemoData(ctx context.Context) error
}

func nextPrefixedID(existingIDs []string, seq *int, prefix string) string {
	maxVal := *seq
	for _, id := range existingIDs {
		if m := trailingDigits.FindStringSubmatch(id); len(m) == 2 {
			if n, err := strconv.Atoi(m[1]); err == nil && n > maxVal {
				maxVal = n
			}
		}
	}
	maxVal++
	*seq = maxVal
	return fmt.Sprintf("%s%03d", prefix, maxVal)
}

func copyFloatPtr(p *float64) *float64 {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

func copyIntPtr(p *int) *int {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

/* ================= In-Memory Implementation ================= */

type memoryKoffieRepository struct {
	mu           sync.RWMutex
	menus        []model.Menu
	ingredients  []model.Ingredient
	recipes      []model.Recipe
	transactions []model.Transaction
	movements    []model.Movement
	aiLogs       []model.AIChatLog
	menuSeq      int
	ingSeq       int
	recSeq       int
	txSeq        int
	movSeq       int
	aiSeq        int64
}

// NewMemoryKoffieRepository creates an in-memory KoffieRepository seeded with Excel dataset.
func NewMemoryKoffieRepository() KoffieRepository {
	r := &memoryKoffieRepository{}
	_ = r.ResetDemoData(context.Background())
	return r
}

func (r *memoryKoffieRepository) ResetDemoData(_ context.Context) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.menus = DefaultSeedMenus()
	r.ingredients = DefaultSeedIngredients()
	r.recipes = DefaultSeedRecipes()
	r.transactions, r.txSeq = DefaultSeedTransactions()
	r.movements = make([]model.Movement, 0)
	r.aiLogs = make([]model.AIChatLog, 0)
	r.menuSeq = len(r.menus)
	r.ingSeq = len(r.ingredients)
	r.recSeq = len(r.recipes)
	r.movSeq = 0
	r.aiSeq = 0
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

func (r *memoryKoffieRepository) NextMenuID(_ context.Context) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	ids := make([]string, len(r.menus))
	for i, m := range r.menus {
		ids[i] = m.ID
	}
	return nextPrefixedID(ids, &r.menuSeq, "MNU-"), nil
}

func (r *memoryKoffieRepository) UpsertMenu(_ context.Context, menu *model.Menu) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := range r.menus {
		if r.menus[i].ID == menu.ID {
			r.menus[i] = *menu
			for j := range r.recipes {
				if r.recipes[j].MenuID == menu.ID {
					r.recipes[j].MenuName = menu.Name
				}
			}
			return nil
		}
	}
	r.menus = append(r.menus, *menu)
	return nil
}

func (r *memoryKoffieRepository) DeleteMenu(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := range r.menus {
		if r.menus[i].ID == id {
			r.menus = append(r.menus[:i], r.menus[i+1:]...)
			filtered := r.recipes[:0]
			for _, rec := range r.recipes {
				if rec.MenuID != id {
					filtered = append(filtered, rec)
				}
			}
			r.recipes = filtered
			return nil
		}
	}
	return ErrNotFound
}

func (r *memoryKoffieRepository) ListIngredients(_ context.Context) ([]model.Ingredient, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]model.Ingredient, len(r.ingredients))
	for i, ing := range r.ingredients {
		ing.Stock = copyFloatPtr(ing.Stock)
		ing.Minimum = copyFloatPtr(ing.Minimum)
		out[i] = ing
	}
	return out, nil
}

func (r *memoryKoffieRepository) GetIngredientByID(_ context.Context, id string) (*model.Ingredient, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, ing := range r.ingredients {
		if ing.ID == id {
			c := ing
			c.Stock = copyFloatPtr(ing.Stock)
			c.Minimum = copyFloatPtr(ing.Minimum)
			return &c, nil
		}
	}
	return nil, ErrNotFound
}

func (r *memoryKoffieRepository) NextIngredientID(_ context.Context) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	ids := make([]string, len(r.ingredients))
	for i, ing := range r.ingredients {
		ids[i] = ing.ID
	}
	return nextPrefixedID(ids, &r.ingSeq, "BHN-"), nil
}

func (r *memoryKoffieRepository) UpsertIngredient(_ context.Context, ing *model.Ingredient) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	copied := *ing
	copied.Stock = copyFloatPtr(ing.Stock)
	copied.Minimum = copyFloatPtr(ing.Minimum)
	for i := range r.ingredients {
		if r.ingredients[i].ID == copied.ID {
			r.ingredients[i] = copied
			for j := range r.recipes {
				if r.recipes[j].IngredientID == copied.ID {
					r.recipes[j].IngredientName = copied.Name
					r.recipes[j].Unit = copied.RecipeUnit
				}
			}
			return nil
		}
	}
	r.ingredients = append(r.ingredients, copied)
	return nil
}

func (r *memoryKoffieRepository) DeleteIngredient(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := range r.ingredients {
		if r.ingredients[i].ID == id {
			r.ingredients = append(r.ingredients[:i], r.ingredients[i+1:]...)
			return nil
		}
	}
	return ErrNotFound
}

func (r *memoryKoffieRepository) ListRecipes(_ context.Context) ([]model.Recipe, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]model.Recipe, len(r.recipes))
	copy(out, r.recipes)
	return out, nil
}

func (r *memoryKoffieRepository) GetRecipeByID(_ context.Context, id string) (*model.Recipe, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, rec := range r.recipes {
		if rec.ID == id {
			c := rec
			return &c, nil
		}
	}
	return nil, ErrNotFound
}

func (r *memoryKoffieRepository) NextRecipeID(_ context.Context) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	ids := make([]string, len(r.recipes))
	for i, rec := range r.recipes {
		ids[i] = rec.ID
	}
	return nextPrefixedID(ids, &r.recSeq, "RSP-"), nil
}

func (r *memoryKoffieRepository) UpsertRecipe(_ context.Context, rec *model.Recipe) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := range r.recipes {
		if r.recipes[i].ID == rec.ID {
			r.recipes[i] = *rec
			return nil
		}
	}
	r.recipes = append(r.recipes, *rec)
	return nil
}

func (r *memoryKoffieRepository) DeleteRecipe(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := range r.recipes {
		if r.recipes[i].ID == id {
			r.recipes = append(r.recipes[:i], r.recipes[i+1:]...)
			return nil
		}
	}
	return ErrNotFound
}

func (r *memoryKoffieRepository) DeleteRecipesByMenuID(_ context.Context, menuID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := r.recipes[:0]
	for _, rec := range r.recipes {
		if rec.MenuID != menuID {
			out = append(out, rec)
		}
	}
	r.recipes = out
	return nil
}

func (r *memoryKoffieRepository) ListTransactions(_ context.Context) ([]model.Transaction, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]model.Transaction, len(r.transactions))
	for i, tx := range r.transactions {
		items := make([]model.TransactionItem, len(tx.Items))
		copy(items, tx.Items)
		tx.Items = items
		tx.CashReceived = copyIntPtr(tx.CashReceived)
		out[i] = tx
	}
	return out, nil
}

func (r *memoryKoffieRepository) GetTransactionByID(_ context.Context, id string) (*model.Transaction, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, tx := range r.transactions {
		if tx.ID == id {
			items := make([]model.TransactionItem, len(tx.Items))
			copy(items, tx.Items)
			tx.Items = items
			tx.CashReceived = copyIntPtr(tx.CashReceived)
			return &tx, nil
		}
	}
	return nil, ErrNotFound
}

func (r *memoryKoffieRepository) NextTransactionSeq(_ context.Context) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.txSeq++
	return r.txSeq, nil
}

func (r *memoryKoffieRepository) CreateTransaction(_ context.Context, tx *model.Transaction) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	items := make([]model.TransactionItem, len(tx.Items))
	copy(items, tx.Items)
	copied := *tx
	copied.Items = items
	copied.CashReceived = copyIntPtr(tx.CashReceived)
	r.transactions = append(r.transactions, copied)
	return nil
}

func (r *memoryKoffieRepository) ListMovements(_ context.Context) ([]model.Movement, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]model.Movement, len(r.movements))
	for i, m := range r.movements {
		m.Before = copyFloatPtr(m.Before)
		out[i] = m
	}
	return out, nil
}

func (r *memoryKoffieRepository) NextMovementID(_ context.Context) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	ids := make([]string, len(r.movements))
	for i, m := range r.movements {
		ids[i] = m.ID
	}
	return nextPrefixedID(ids, &r.movSeq, "MOV-"), nil
}

func (r *memoryKoffieRepository) AddMovement(_ context.Context, mov *model.Movement) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	copied := *mov
	copied.Before = copyFloatPtr(mov.Before)
	r.movements = append(r.movements, copied)
	return nil
}

func (r *memoryKoffieRepository) ListAIChatLogs(_ context.Context, userID string) ([]model.AIChatLog, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]model.AIChatLog, 0, len(r.aiLogs))
	for _, l := range r.aiLogs {
		if userID == "" || l.UserID == "" || l.UserID == userID {
			out = append(out, l)
		}
	}
	return out, nil
}

func (r *memoryKoffieRepository) AddAIChatLog(_ context.Context, logEntry *model.AIChatLog) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.aiSeq++
	logEntry.ID = r.aiSeq
	if logEntry.CreatedAt == "" {
		logEntry.CreatedAt = time.Now().UTC().Format(time.RFC3339)
	}
	r.aiLogs = append(r.aiLogs, *logEntry)
	return nil
}

func (r *memoryKoffieRepository) LinkAIChatLogOrder(_ context.Context, logID int64, orderID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := range r.aiLogs {
		if r.aiLogs[i].ID == logID {
			oid := orderID
			r.aiLogs[i].ConfirmedOrderID = &oid
			return nil
		}
	}
	return nil
}

func (r *memoryKoffieRepository) ClearAIChatLogs(_ context.Context, userID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if userID == "" {
		r.aiLogs = make([]model.AIChatLog, 0)
		return nil
	}
	kept := make([]model.AIChatLog, 0, len(r.aiLogs))
	for _, l := range r.aiLogs {
		if l.UserID != userID {
			kept = append(kept, l)
		}
	}
	r.aiLogs = kept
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
	rows, err := r.db.Query(qCtx, `SELECT id, name, category, price, active, image FROM kk_menus ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]model.Menu, 0)
	for rows.Next() {
		var m model.Menu
		if err := rows.Scan(&m.ID, &m.Name, &m.Category, &m.Price, &m.Active, &m.Image); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (r *postgresKoffieRepository) GetMenuByID(ctx context.Context, id string) (*model.Menu, error) {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	var m model.Menu
	err := r.db.QueryRow(qCtx, `SELECT id, name, category, price, active, image FROM kk_menus WHERE id = $1`, id).
		Scan(&m.ID, &m.Name, &m.Category, &m.Price, &m.Active, &m.Image)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &m, err
}

func (r *postgresKoffieRepository) NextMenuID(ctx context.Context) (string, error) {
	menus, err := r.ListMenus(ctx)
	if err != nil {
		return "", err
	}
	ids := make([]string, len(menus))
	for i, m := range menus {
		ids[i] = m.ID
	}
	seq := len(menus)
	return nextPrefixedID(ids, &seq, "MNU-"), nil
}

func (r *postgresKoffieRepository) UpsertMenu(ctx context.Context, m *model.Menu) error {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	_, err := r.db.Exec(qCtx, `
		INSERT INTO kk_menus (id, name, category, price, active, image, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,NOW())
		ON CONFLICT (id) DO UPDATE SET
			name = EXCLUDED.name, category = EXCLUDED.category, price = EXCLUDED.price,
			active = EXCLUDED.active, image = EXCLUDED.image, updated_at = NOW()
	`, m.ID, m.Name, m.Category, m.Price, m.Active, m.Image)
	if err != nil {
		return err
	}
	_, _ = r.db.Exec(qCtx, `UPDATE kk_recipes SET menu_name = $1 WHERE menu_id = $2`, m.Name, m.ID)
	return nil
}

func (r *postgresKoffieRepository) DeleteMenu(ctx context.Context, id string) error {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	cmd, err := r.db.Exec(qCtx, `DELETE FROM kk_menus WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *postgresKoffieRepository) ListIngredients(ctx context.Context) ([]model.Ingredient, error) {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	rows, err := r.db.Query(qCtx, `SELECT id, name, category, unit, recipe_unit, contents, buy_price, stock, minimum FROM kk_ingredients ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]model.Ingredient, 0)
	for rows.Next() {
		var ing model.Ingredient
		if err := rows.Scan(&ing.ID, &ing.Name, &ing.Category, &ing.Unit, &ing.RecipeUnit, &ing.Contents, &ing.BuyPrice, &ing.Stock, &ing.Minimum); err != nil {
			return nil, err
		}
		out = append(out, ing)
	}
	return out, rows.Err()
}

func (r *postgresKoffieRepository) GetIngredientByID(ctx context.Context, id string) (*model.Ingredient, error) {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	var ing model.Ingredient
	err := r.db.QueryRow(qCtx, `SELECT id, name, category, unit, recipe_unit, contents, buy_price, stock, minimum FROM kk_ingredients WHERE id = $1`, id).
		Scan(&ing.ID, &ing.Name, &ing.Category, &ing.Unit, &ing.RecipeUnit, &ing.Contents, &ing.BuyPrice, &ing.Stock, &ing.Minimum)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &ing, err
}

func (r *postgresKoffieRepository) NextIngredientID(ctx context.Context) (string, error) {
	list, err := r.ListIngredients(ctx)
	if err != nil {
		return "", err
	}
	ids := make([]string, len(list))
	for i, ing := range list {
		ids[i] = ing.ID
	}
	seq := len(list)
	return nextPrefixedID(ids, &seq, "BHN-"), nil
}

func (r *postgresKoffieRepository) UpsertIngredient(ctx context.Context, ing *model.Ingredient) error {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	_, err := r.db.Exec(qCtx, `
		INSERT INTO kk_ingredients (id, name, category, unit, recipe_unit, contents, buy_price, stock, minimum, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,NOW())
		ON CONFLICT (id) DO UPDATE SET
			name = EXCLUDED.name, category = EXCLUDED.category, unit = EXCLUDED.unit,
			recipe_unit = EXCLUDED.recipe_unit, contents = EXCLUDED.contents, buy_price = EXCLUDED.buy_price,
			stock = EXCLUDED.stock, minimum = EXCLUDED.minimum, updated_at = NOW()
	`, ing.ID, ing.Name, ing.Category, ing.Unit, ing.RecipeUnit, ing.Contents, ing.BuyPrice, ing.Stock, ing.Minimum)
	if err != nil {
		return err
	}
	_, _ = r.db.Exec(qCtx, `UPDATE kk_recipes SET ingredient_name = $1, unit = $2 WHERE ingredient_id = $3`, ing.Name, ing.RecipeUnit, ing.ID)
	return nil
}

func (r *postgresKoffieRepository) DeleteIngredient(ctx context.Context, id string) error {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	cmd, err := r.db.Exec(qCtx, `DELETE FROM kk_ingredients WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *postgresKoffieRepository) ListRecipes(ctx context.Context) ([]model.Recipe, error) {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	rows, err := r.db.Query(qCtx, `SELECT id, menu_id, menu_name, ingredient_id, ingredient_name, quantity, unit FROM kk_recipes ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]model.Recipe, 0)
	for rows.Next() {
		var rec model.Recipe
		if err := rows.Scan(&rec.ID, &rec.MenuID, &rec.MenuName, &rec.IngredientID, &rec.IngredientName, &rec.Quantity, &rec.Unit); err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	return out, rows.Err()
}

func (r *postgresKoffieRepository) GetRecipeByID(ctx context.Context, id string) (*model.Recipe, error) {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	var rec model.Recipe
	err := r.db.QueryRow(qCtx, `SELECT id, menu_id, menu_name, ingredient_id, ingredient_name, quantity, unit FROM kk_recipes WHERE id = $1`, id).
		Scan(&rec.ID, &rec.MenuID, &rec.MenuName, &rec.IngredientID, &rec.IngredientName, &rec.Quantity, &rec.Unit)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &rec, err
}

func (r *postgresKoffieRepository) NextRecipeID(ctx context.Context) (string, error) {
	list, err := r.ListRecipes(ctx)
	if err != nil {
		return "", err
	}
	ids := make([]string, len(list))
	for i, rec := range list {
		ids[i] = rec.ID
	}
	seq := len(list)
	return nextPrefixedID(ids, &seq, "RSP-"), nil
}

func (r *postgresKoffieRepository) UpsertRecipe(ctx context.Context, rec *model.Recipe) error {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	_, err := r.db.Exec(qCtx, `
		INSERT INTO kk_recipes (id, menu_id, menu_name, ingredient_id, ingredient_name, quantity, unit)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
		ON CONFLICT (id) DO UPDATE SET
			menu_id = EXCLUDED.menu_id, menu_name = EXCLUDED.menu_name,
			ingredient_id = EXCLUDED.ingredient_id, ingredient_name = EXCLUDED.ingredient_name,
			quantity = EXCLUDED.quantity, unit = EXCLUDED.unit
	`, rec.ID, rec.MenuID, rec.MenuName, rec.IngredientID, rec.IngredientName, rec.Quantity, rec.Unit)
	return err
}

func (r *postgresKoffieRepository) DeleteRecipe(ctx context.Context, id string) error {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	cmd, err := r.db.Exec(qCtx, `DELETE FROM kk_recipes WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *postgresKoffieRepository) DeleteRecipesByMenuID(ctx context.Context, menuID string) error {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	_, err := r.db.Exec(qCtx, `DELETE FROM kk_recipes WHERE menu_id = $1`, menuID)
	return err
}

func (r *postgresKoffieRepository) ListTransactions(ctx context.Context) ([]model.Transaction, error) {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	rows, err := r.db.Query(qCtx, `
		SELECT id, date, total, payment_method, customer_name, served_by, source, cash_received, change_amount, stock_deducted, raw_text
		FROM kk_transactions ORDER BY date ASC, id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	txs := make([]model.Transaction, 0)
	idxMap := make(map[string]int)
	for rows.Next() {
		var tx model.Transaction
		if err := rows.Scan(&tx.ID, &tx.Date, &tx.Total, &tx.PaymentMethod, &tx.CustomerName, &tx.ServedBy, &tx.Source, &tx.CashReceived, &tx.Change, &tx.StockDeducted, &tx.RawText); err != nil {
			return nil, err
		}
		tx.Items = make([]model.TransactionItem, 0)
		idxMap[tx.ID] = len(txs)
		txs = append(txs, tx)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	itemRows, err := r.db.Query(qCtx, `SELECT transaction_id, menu_id, menu_name, category, quantity, unit_price, total FROM kk_transaction_items ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer itemRows.Close()
	for itemRows.Next() {
		var txID string
		var it model.TransactionItem
		if err := itemRows.Scan(&txID, &it.MenuID, &it.MenuName, &it.Category, &it.Quantity, &it.UnitPrice, &it.Total); err != nil {
			return nil, err
		}
		if idx, ok := idxMap[txID]; ok {
			txs[idx].Items = append(txs[idx].Items, it)
		}
	}
	return txs, itemRows.Err()
}

func (r *postgresKoffieRepository) GetTransactionByID(ctx context.Context, id string) (*model.Transaction, error) {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	var tx model.Transaction
	err := r.db.QueryRow(qCtx, `
		SELECT id, date, total, payment_method, customer_name, served_by, source, cash_received, change_amount, stock_deducted, raw_text
		FROM kk_transactions WHERE id = $1
	`, id).Scan(&tx.ID, &tx.Date, &tx.Total, &tx.PaymentMethod, &tx.CustomerName, &tx.ServedBy, &tx.Source, &tx.CashReceived, &tx.Change, &tx.StockDeducted, &tx.RawText)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Query(qCtx, `SELECT menu_id, menu_name, category, quantity, unit_price, total FROM kk_transaction_items WHERE transaction_id = $1 ORDER BY id ASC`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	tx.Items = make([]model.TransactionItem, 0)
	for rows.Next() {
		var it model.TransactionItem
		if err := rows.Scan(&it.MenuID, &it.MenuName, &it.Category, &it.Quantity, &it.UnitPrice, &it.Total); err != nil {
			return nil, err
		}
		tx.Items = append(tx.Items, it)
	}
	return &tx, rows.Err()
}

func (r *postgresKoffieRepository) NextTransactionSeq(ctx context.Context) (int, error) {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	var count int
	if err := r.db.QueryRow(qCtx, `SELECT COUNT(*) FROM kk_transactions`).Scan(&count); err != nil {
		return 0, err
	}
	return count + 1, nil
}

func (r *postgresKoffieRepository) CreateTransaction(ctx context.Context, t *model.Transaction) error {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	dbTx, err := r.db.Begin(qCtx)
	if err != nil {
		return err
	}
	defer dbTx.Rollback(qCtx)

	_, err = dbTx.Exec(qCtx, `
		INSERT INTO kk_transactions (id, date, total, payment_method, customer_name, served_by, source, cash_received, change_amount, stock_deducted, raw_text)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
	`, t.ID, t.Date, t.Total, t.PaymentMethod, t.CustomerName, t.ServedBy, t.Source, t.CashReceived, t.Change, t.StockDeducted, t.RawText)
	if err != nil {
		return err
	}

	for _, it := range t.Items {
		if _, err := dbTx.Exec(qCtx, `
			INSERT INTO kk_transaction_items (transaction_id, menu_id, menu_name, category, quantity, unit_price, total)
			VALUES ($1,$2,$3,$4,$5,$6,$7)
		`, t.ID, it.MenuID, it.MenuName, it.Category, it.Quantity, it.UnitPrice, it.Total); err != nil {
			return err
		}
	}
	return dbTx.Commit(qCtx)
}

func (r *postgresKoffieRepository) ListMovements(ctx context.Context) ([]model.Movement, error) {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	rows, err := r.db.Query(qCtx, `
		SELECT id, transaction_id, ingredient_id, ingredient_name, type, quantity, before_stock, after_stock, date, reason
		FROM kk_movements ORDER BY created_at ASC, id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]model.Movement, 0)
	for rows.Next() {
		var m model.Movement
		if err := rows.Scan(&m.ID, &m.TransactionID, &m.IngredientID, &m.IngredientName, &m.Type, &m.Quantity, &m.Before, &m.After, &m.Date, &m.Reason); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (r *postgresKoffieRepository) NextMovementID(ctx context.Context) (string, error) {
	list, err := r.ListMovements(ctx)
	if err != nil {
		return "", err
	}
	ids := make([]string, len(list))
	for i, m := range list {
		ids[i] = m.ID
	}
	seq := len(list)
	return nextPrefixedID(ids, &seq, "MOV-"), nil
}

func (r *postgresKoffieRepository) AddMovement(ctx context.Context, m *model.Movement) error {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	_, err := r.db.Exec(qCtx, `
		INSERT INTO kk_movements (id, transaction_id, ingredient_id, ingredient_name, type, quantity, before_stock, after_stock, date, reason)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
	`, m.ID, m.TransactionID, m.IngredientID, m.IngredientName, m.Type, m.Quantity, m.Before, m.After, m.Date, m.Reason)
	return err
}

func (r *postgresKoffieRepository) ListAIChatLogs(ctx context.Context, userID string) ([]model.AIChatLog, error) {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	rows, err := r.db.Query(qCtx, `
		SELECT id, session_id, user_id, role, message, intent, confidence, reply, order_draft, fallback_used, latency_ms, confirmed_order_id, created_at
		FROM ai_chat_logs
		WHERE ($1 = '' OR user_id = '' OR user_id = $1)
		ORDER BY created_at ASC, id ASC
		LIMIT 100
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]model.AIChatLog, 0)
	for rows.Next() {
		var l model.AIChatLog
		var draftBytes []byte
		var createdAt time.Time
		if err := rows.Scan(&l.ID, &l.SessionID, &l.UserID, &l.Role, &l.Message, &l.Intent, &l.Confidence, &l.Reply, &draftBytes, &l.FallbackUsed, &l.LatencyMs, &l.ConfirmedOrderID, &createdAt); err != nil {
			return nil, err
		}
		if len(draftBytes) > 0 {
			_ = json.Unmarshal(draftBytes, &l.OrderDraft)
		}
		l.CreatedAt = createdAt.UTC().Format(time.RFC3339)
		out = append(out, l)
	}
	return out, rows.Err()
}

func (r *postgresKoffieRepository) AddAIChatLog(ctx context.Context, l *model.AIChatLog) error {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	var draftJSON []byte
	if l.OrderDraft != nil {
		draftJSON, _ = json.Marshal(l.OrderDraft)
	}
	var createdAt time.Time
	err := r.db.QueryRow(qCtx, `
		INSERT INTO ai_chat_logs (session_id, user_id, role, message, intent, confidence, reply, order_draft, fallback_used, latency_ms)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		RETURNING id, created_at
	`, l.SessionID, l.UserID, l.Role, l.Message, l.Intent, l.Confidence, l.Reply, draftJSON, l.FallbackUsed, l.LatencyMs).Scan(&l.ID, &createdAt)
	if err == nil {
		l.CreatedAt = createdAt.UTC().Format(time.RFC3339)
	}
	return err
}

func (r *postgresKoffieRepository) LinkAIChatLogOrder(ctx context.Context, logID int64, orderID string) error {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	_, err := r.db.Exec(qCtx, `UPDATE ai_chat_logs SET confirmed_order_id = $1 WHERE id = $2`, orderID, logID)
	return err
}

func (r *postgresKoffieRepository) ClearAIChatLogs(ctx context.Context, userID string) error {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if userID == "" {
		_, err := r.db.Exec(qCtx, `TRUNCATE TABLE ai_chat_logs`)
		return err
	}
	_, err := r.db.Exec(qCtx, `DELETE FROM ai_chat_logs WHERE user_id = $1`, userID)
	return err
}

func (r *postgresKoffieRepository) ResetDemoData(ctx context.Context) error {
	qCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	if _, err := r.db.Exec(qCtx, `TRUNCATE TABLE ai_chat_logs, kk_movements, kk_transaction_items, kk_transactions, kk_recipes, kk_ingredients, kk_menus CASCADE`); err != nil {
		return err
	}
	for _, m := range DefaultSeedMenus() {
		mc := m
		if err := r.UpsertMenu(qCtx, &mc); err != nil {
			return err
		}
	}
	for _, ing := range DefaultSeedIngredients() {
		ic := ing
		if err := r.UpsertIngredient(qCtx, &ic); err != nil {
			return err
		}
	}
	for _, rec := range DefaultSeedRecipes() {
		rc := rec
		if err := r.UpsertRecipe(qCtx, &rc); err != nil {
			return err
		}
	}
	txs, _ := DefaultSeedTransactions()
	for _, tx := range txs {
		tc := tx
		if err := r.CreateTransaction(qCtx, &tc); err != nil {
			return err
		}
	}
	return nil
}
