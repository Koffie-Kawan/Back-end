package model

// Menu represents a Koffie Kawan menu item (aligned with Frontend & Excel catalog).
type Menu struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Price    int    `json:"price"`
	Active   bool   `json:"active"`
	Image    string `json:"image,omitempty"`
}

// MenuRequest represents payload for creating or updating a menu item.
type MenuRequest struct {
	Name     string `json:"name"`
	Category string `json:"category"`
	Price    int    `json:"price"`
	Active   *bool  `json:"active"`
	Image    string `json:"image"`
}

// Ingredient represents one of the 21 raw materials / ingredients.
type Ingredient struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	Category   string   `json:"category"`
	Unit       string   `json:"unit"`
	RecipeUnit string   `json:"recipeUnit"`
	Contents   float64  `json:"contents"`
	BuyPrice   int      `json:"buyPrice"`
	Stock      *float64 `json:"stock"`
	Minimum    *float64 `json:"minimum"`
}

// IngredientRequest represents payload for creating or updating ingredient metadata.
type IngredientRequest struct {
	Name       string  `json:"name"`
	Category   string  `json:"category"`
	Unit       string  `json:"unit"`
	RecipeUnit string  `json:"recipeUnit"`
	Contents   float64 `json:"contents"`
	BuyPrice   int     `json:"buyPrice"`
}

// StockMutationRequest represents payload for setting initial stock or recording stock in/out.
type StockMutationRequest struct {
	Mode     string   `json:"mode"` // "initial" | "in" | "out"
	Quantity float64  `json:"quantity"`
	Minimum  *float64 `json:"minimum"`
	Reason   string   `json:"reason"`
}

// Recipe represents an ingredient dosage per 1 serving of a menu item.
type Recipe struct {
	ID             string  `json:"id"`
	MenuID         string  `json:"menuId"`
	MenuName       string  `json:"menuName"`
	IngredientID   string  `json:"ingredientId"`
	IngredientName string  `json:"ingredientName"`
	Quantity       float64 `json:"quantity"`
	Unit           string  `json:"unit"`
}

// RecipeRequest represents payload for creating or updating a recipe row.
type RecipeRequest struct {
	MenuID       string  `json:"menuId"`
	IngredientID string  `json:"ingredientId"`
	Quantity     float64 `json:"quantity"`
}

// TransactionItem represents a line item in a transaction.
type TransactionItem struct {
	MenuID    string `json:"menuId"`
	MenuName  string `json:"menuName"`
	Category  string `json:"category"`
	Quantity  int    `json:"quantity"`
	UnitPrice int    `json:"unitPrice"`
	Total     int    `json:"total"`
}

// Transaction represents a completed or recorded Koffie Kawan order/transaction.
type Transaction struct {
	ID            string            `json:"id"`
	Date          string            `json:"date"`
	Items         []TransactionItem `json:"items"`
	Total         int               `json:"total"`
	PaymentMethod string            `json:"paymentMethod"`
	CustomerName  string            `json:"customerName,omitempty"`
	ServedBy      string            `json:"servedBy"`
	Source        string            `json:"source"`
	CashReceived  *int              `json:"cashReceived,omitempty"`
	Change        int               `json:"change,omitempty"`
	StockDeducted bool              `json:"stockDeducted"`
	RawText       string            `json:"rawText,omitempty"`
}

// CreateTransactionItemInput accepts item payloads from POS or Chatbot draft confirmation.
type CreateTransactionItemInput struct {
	MenuID   string `json:"menuId"`
	Quantity int    `json:"quantity"`
	Qty      int    `json:"qty"`
}

// CreateTransactionRequest represents payload for creating a transaction (POS or AI Chatbot draft).
type CreateTransactionRequest struct {
	Items         []CreateTransactionItemInput `json:"items"`
	PaymentMethod string                       `json:"paymentMethod"`
	CustomerName  string                       `json:"customerName"`
	CashReceived  *int                         `json:"cashReceived"`
	ServedBy      string                       `json:"servedBy"`
	Source        string                       `json:"source"`
	RawText       string                       `json:"rawText"`
	ChatLogID     *int64                       `json:"chatLogId"`
}

// Movement represents an inventory movement record.
type Movement struct {
	ID             string   `json:"id"`
	TransactionID  string   `json:"transactionId,omitempty"`
	IngredientID   string   `json:"ingredientId"`
	IngredientName string   `json:"ingredientName"`
	Type           string   `json:"type"`
	Quantity       float64  `json:"quantity"`
	Before         *float64 `json:"before"`
	After          float64  `json:"after"`
	Date           string   `json:"date"`
	Reason         string   `json:"reason"`
}

// AIChatRequest represents a user message sent from Frontend Assistant to POST /api/v1/ai/chat.
type AIChatRequest struct {
	Message   string `json:"message" binding:"required"`
	SessionID string `json:"session_id"`
}

// AIChatLog represents a stored Gen-AI interaction record.
type AIChatLog struct {
	ID               int64                  `json:"id"`
	SessionID        string                 `json:"sessionId"`
	UserID           string                 `json:"userId,omitempty"`
	Role             string                 `json:"role"`
	Message          string                 `json:"message"`
	Intent           string                 `json:"intent"`
	Confidence       float64                `json:"confidence"`
	Reply            string                 `json:"reply"`
	OrderDraft       map[string]interface{} `json:"orderDraft,omitempty"`
	Sources          interface{}            `json:"sources,omitempty"`
	NeedsManualInput bool                   `json:"needsManualInput"`
	FallbackUsed     bool                   `json:"fallbackUsed"`
	LatencyMs        int                    `json:"latencyMs"`
	ConfirmedOrderID *string                `json:"confirmedOrderId,omitempty"`
	CreatedAt        string                 `json:"createdAt"`
}

// BootstrapData represents the complete management state returned to the React Frontend.
type BootstrapData struct {
	Menus        []Menu        `json:"menus"`
	Ingredients  []Ingredient  `json:"ingredients"`
	Recipes      []Recipe      `json:"recipes"`
	Transactions []Transaction `json:"transactions"`
	Movements    []Movement    `json:"movements"`
	AIHistory    []AIChatLog   `json:"aiHistory"`
}
