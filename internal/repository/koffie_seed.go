package repository

import (
	"fmt"
	"strings"

	"github.com/koffi-kawan/platform-backend/internal/model"
)

// DefaultSeedMenus returns the 26 Koffie Kawan menus matching Excel & Frontend initialData.js.
func DefaultSeedMenus() []model.Menu {
	rows := []struct {
		name     string
		category string
		price    int
	}{
		{"Kopi Susu Kawan", "Minuman", 21000},
		{"Kopi Susu Jawa", "Minuman", 21000},
		{"Kopi Susu Pisang", "Minuman", 21000},
		{"Yakult", "Minuman", 23000},
		{"Mango Yakult", "Minuman", 23000},
		{"Lychee Yakult", "Minuman", 23000},
		{"Kiwi Yakult", "Minuman", 23000},
		{"Choco Banana", "Minuman", 24000},
		{"Choco Hazelnut", "Minuman", 24000},
		{"Choco Origin", "Minuman", 24000},
		{"Chococinno", "Minuman", 24000},
		{"Choco Pandan", "Minuman", 24000},
		{"Redvelvet", "Minuman", 24000},
		{"Matcha", "Minuman", 24000},
		{"Strawberry", "Minuman", 24000},
		{"Americano", "Minuman", 21000},
		{"Long Black", "Minuman", 21000},
		{"Cappuccino", "Minuman", 21000},
		{"Coffee Latte", "Minuman", 21000},
		{"Caramel", "Minuman", 24000},
		{"Pandan", "Minuman", 24000},
		{"Hazelnut", "Minuman", 24000},
		{"Vanilla", "Minuman", 24000},
		{"Butterscotch", "Minuman", 24000},
		{"Extra Espresso", "Add-on", 4000},
		{"Extra Sirup", "Add-on", 6000},
	}

	out := make([]model.Menu, len(rows))
	for i, r := range rows {
		out[i] = model.Menu{
			ID:       fmt.Sprintf("MNU-%03d", i+1),
			Name:     r.name,
			Category: r.category,
			Price:    r.price,
			Active:   true,
		}
	}
	return out
}

// DefaultSeedIngredients returns the 21 Koffie Kawan raw materials matching Excel & AI Chatbot catalog.
func DefaultSeedIngredients() []model.Ingredient {
	rows := []struct {
		name       string
		category   string
		unit       string
		recipeUnit string
		contents   float64
		buyPrice   int
	}{
		{"Biji Kopi", "Kopi", "Kg", "gr", 1000, 150000},
		{"Susu UHT", "Produk Susu", "Kotak", "ml", 1000, 18000},
		{"Susu Kental Manis (SKM)", "Produk Susu", "Kaleng", "gr", 370, 13000},
		{"Gula Aren", "Pemanis", "Kg", "gr", 1000, 35000},
		{"Gula Pasir", "Pemanis", "Kg", "gr", 1000, 17000},
		{"Yakult", "Produk Susu", "Pak", "botol", 5, 11000},
		{"Sirup Pisang", "Pemanis/Perasa", "Botol", "ml", 750, 65000},
		{"Sirup Mangga", "Pemanis/Perasa", "Botol", "ml", 750, 65000},
		{"Sirup Lychee", "Pemanis/Perasa", "Botol", "ml", 750, 65000},
		{"Sirup Kiwi", "Pemanis/Perasa", "Botol", "ml", 750, 65000},
		{"Sirup Strawberry", "Pemanis/Perasa", "Botol", "ml", 750, 65000},
		{"Sirup Pandan", "Pemanis/Perasa", "Botol", "ml", 750, 65000},
		{"Sirup Hazelnut", "Pemanis/Perasa", "Botol", "ml", 750, 90000},
		{"Sirup Vanilla", "Pemanis/Perasa", "Botol", "ml", 750, 90000},
		{"Sirup Caramel", "Pemanis/Perasa", "Botol", "ml", 750, 90000},
		{"Sirup Butterscotch", "Pemanis/Perasa", "Botol", "ml", 750, 90000},
		{"Bubuk Cokelat", "Bubuk Rasa", "Kg", "gr", 1000, 85000},
		{"Bubuk Matcha", "Bubuk Rasa", "Kg", "gr", 1000, 180000},
		{"Bubuk Redvelvet", "Bubuk Rasa", "Kg", "gr", 1000, 95000},
		{"Es Batu", "Pendukung", "Kg", "gr", 1000, 3000},
		{"Gelas Plastik", "Kemasan", "Pak", "pcs", 50, 25000},
	}

	out := make([]model.Ingredient, len(rows))
	for i, r := range rows {
		out[i] = model.Ingredient{
			ID:         fmt.Sprintf("BHN-%03d", i+1),
			Name:       r.name,
			Category:   r.category,
			Unit:       r.unit,
			RecipeUnit: r.recipeUnit,
			Contents:   r.contents,
			BuyPrice:   r.buyPrice,
			Stock:      nil,
			Minimum:    nil,
		}
	}
	return out
}

// DefaultSeedRecipes returns the 112 recipe dosages linking the 26 menus to the 21 ingredients.
func DefaultSeedRecipes() []model.Recipe {
	menus := DefaultSeedMenus()
	ingredients := DefaultSeedIngredients()
	ingMap := make(map[string]model.Ingredient, len(ingredients))
	for _, ing := range ingredients {
		ingMap[ing.ID] = ing
	}

	type tuple struct {
		code string
		qty  float64
	}
	recipeRows := [][]tuple{
		{{"001", 18}, {"002", 100}, {"003", 20}, {"004", 15}, {"020", 120}, {"021", 1}},
		{{"001", 18}, {"002", 100}, {"004", 25}, {"020", 120}, {"021", 1}},
		{{"001", 18}, {"002", 100}, {"007", 20}, {"020", 120}, {"021", 1}},
		{{"006", 2}, {"005", 10}, {"020", 120}, {"021", 1}},
		{{"006", 2}, {"008", 20}, {"020", 120}, {"021", 1}},
		{{"006", 2}, {"009", 20}, {"020", 120}, {"021", 1}},
		{{"006", 2}, {"010", 20}, {"020", 120}, {"021", 1}},
		{{"017", 30}, {"007", 15}, {"002", 120}, {"020", 120}, {"021", 1}},
		{{"017", 30}, {"013", 15}, {"002", 120}, {"020", 120}, {"021", 1}},
		{{"017", 40}, {"002", 120}, {"020", 120}, {"021", 1}},
		{{"017", 30}, {"001", 18}, {"002", 100}, {"020", 120}, {"021", 1}},
		{{"017", 30}, {"012", 15}, {"002", 120}, {"020", 120}, {"021", 1}},
		{{"019", 30}, {"002", 120}, {"003", 15}, {"020", 120}, {"021", 1}},
		{{"018", 15}, {"002", 120}, {"005", 15}, {"020", 120}, {"021", 1}},
		{{"011", 25}, {"002", 120}, {"020", 120}, {"021", 1}},
		{{"001", 18}, {"020", 150}, {"021", 1}},
		{{"001", 18}, {"020", 150}, {"021", 1}},
		{{"001", 18}, {"002", 120}, {"005", 10}, {"020", 120}, {"021", 1}},
		{{"001", 18}, {"002", 150}, {"020", 120}, {"021", 1}},
		{{"001", 18}, {"002", 100}, {"015", 20}, {"020", 120}, {"021", 1}},
		{{"001", 18}, {"002", 100}, {"012", 20}, {"020", 120}, {"021", 1}},
		{{"001", 18}, {"002", 100}, {"013", 20}, {"020", 120}, {"021", 1}},
		{{"001", 18}, {"002", 100}, {"014", 20}, {"020", 120}, {"021", 1}},
		{{"001", 18}, {"002", 100}, {"016", 20}, {"020", 120}, {"021", 1}},
		{{"001", 9}},
		{{"014", 10}},
	}

	out := make([]model.Recipe, 0, 112)
	seq := 1
	for mIdx, rows := range recipeRows {
		menu := menus[mIdx]
		for _, r := range rows {
			ingID := "BHN-" + r.code
			ing := ingMap[ingID]
			out = append(out, model.Recipe{
				ID:             fmt.Sprintf("RSP-%03d", seq),
				MenuID:         menu.ID,
				MenuName:       menu.Name,
				IngredientID:   ing.ID,
				IngredientName: ing.Name,
				Quantity:       r.qty,
				Unit:           ing.RecipeUnit,
			})
			seq++
		}
	}
	return out
}

// TransactionIDFor formats a TRX-YYMMDD-NNN identifier.
func TransactionIDFor(dateStr string, seq int) string {
	clean := strings.ReplaceAll(dateStr, "-", "")
	if len(clean) >= 8 {
		clean = clean[2:8]
	}
	return fmt.Sprintf("TRX-%s-%03d", clean, seq)
}
