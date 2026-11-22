package model

// Menu represents a Koffie Kawan menu item.
type Menu struct {
	ID       string  `json:"id"`
	Nama     string  `json:"nama"`
	Kategori string  `json:"kategori"`
	Grup     string  `json:"grup"`
	Harga    int     `json:"harga"`
	Aktif    bool    `json:"aktif"`
	Foto     *string `json:"foto"`
}

// SaveMenuRequest represents payload for creating or updating a menu item.
type SaveMenuRequest struct {
	Nama     string  `json:"nama"`
	Harga    float64 `json:"harga"`
	Kategori string  `json:"kategori"`
	Grup     string  `json:"grup"`
	Foto     *string `json:"foto"`
	HasFoto  bool    `json:"-"`
}

// Bahan represents a raw material / ingredient in inventory.
type Bahan struct {
	ID       string  `json:"id"`
	Kode     string  `json:"kode"`
	Nama     string  `json:"nama"`
	Kategori string  `json:"kategori"`
	Satuan   string  `json:"satuan"`
	Stok     float64 `json:"stok"`
	Min      float64 `json:"min"`
	Prediksi float64 `json:"prediksi"`
	Expired  string  `json:"expired"`
}

// CreateBahanRequest represents payload for creating a new ingredient with initial stock.
type CreateBahanRequest struct {
	Nama     string  `json:"nama"`
	Kategori string  `json:"kategori"`
	Satuan   string  `json:"satuan"`
	Qty      float64 `json:"qty"`
	Min      float64 `json:"min"`
	Expired  string  `json:"expired"`
	Note     string  `json:"note"`
}

// UpdateBahanRequest represents payload for updating ingredient stock/min/expired.
type UpdateBahanRequest struct {
	Stok    float64 `json:"stok"`
	Min     float64 `json:"min"`
	Expired string  `json:"expired"`
}

// StockAdjustRequest represents payload for stock-in or stock-out operations.
type StockAdjustRequest struct {
	Qty  float64 `json:"qty"`
	Note string  `json:"note"`
}

// StockLog represents an inventory movement record.
type StockLog struct {
	ID      string  `json:"id"`
	At      string  `json:"at"`
	BahanID string  `json:"bahanId"`
	Type    string  `json:"type"`
	Qty     float64 `json:"qty"`
	Note    string  `json:"note"`
}

// OrderItem represents a line item inside an order.
type OrderItem struct {
	MenuID string `json:"menuId"`
	Name   string `json:"name"`
	Price  int    `json:"price"`
	Qty    int    `json:"qty"`
}

// Order represents a Koffie Kawan transaction/order.
type Order struct {
	ID            string      `json:"id"`
	Code          string      `json:"code"`
	CreatedAt     string      `json:"createdAt"`
	PaidAt        *string     `json:"paidAt"`
	Source        string      `json:"source"`
	Customer      string      `json:"customer"`
	Items         []OrderItem `json:"items"`
	Total         int         `json:"total"`
	PaymentMethod *string     `json:"paymentMethod"`
	Paid          bool        `json:"paid"`
	CashReceived  *int        `json:"cashReceived"`
	Change        int         `json:"change"`
	Status        string      `json:"status"`
	StockApplied  bool        `json:"stockApplied"`
	RawText       string      `json:"rawText,omitempty"`
	Cashier       string      `json:"cashier"`
}

// CreateOrderRequest represents payload for creating an order (Kasir or Chatbot).
type CreateOrderRequest struct {
	Source        string      `json:"source"`
	Customer      string      `json:"customer"`
	Items         []OrderItem `json:"items"`
	Pay           bool        `json:"pay"`
	PaymentMethod *string     `json:"paymentMethod"`
	CashReceived  *int        `json:"cashReceived"`
	Cashier       string      `json:"cashier"`
	ReplaceID     *string     `json:"replaceId"`
	Status        string      `json:"status"`
}

// PayOrderRequest represents payload for paying an unpaid order.
type PayOrderRequest struct {
	PaymentMethod string `json:"paymentMethod"`
	CashReceived  *int   `json:"cashReceived"`
	Cashier       string `json:"cashier"`
}

// UpdateOrderStatusRequest represents payload for updating an order's status.
type UpdateOrderStatusRequest struct {
	Status string `json:"status"`
}

// UnrecognizedChatOrderRequest represents payload for an unrecognized customer chat order.
type UnrecognizedChatOrderRequest struct {
	RawText string `json:"rawText"`
}

// BootstrapData represents the full operational state synced to the frontend store.
type BootstrapData struct {
	Menu      []Menu     `json:"menu"`
	Bahan     []Bahan    `json:"bahan"`
	Orders    []Order    `json:"orders"`
	StockLogs []StockLog `json:"stockLogs"`
}

