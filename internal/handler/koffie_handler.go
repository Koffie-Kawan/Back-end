package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/koffi-kawan/platform-backend/internal/model"
	"github.com/koffi-kawan/platform-backend/internal/repository"
	"github.com/koffi-kawan/platform-backend/internal/service"
	"github.com/koffi-kawan/platform-backend/pkg/response"
)

// KoffieHandler handles HTTP requests for Koffie Kawan operations (menus, bahan, orders, stock logs).
type KoffieHandler struct {
	svc service.KoffieService
}

// NewKoffieHandler creates a new KoffieHandler instance.
func NewKoffieHandler(svc service.KoffieService) *KoffieHandler {
	return &KoffieHandler{svc: svc}
}

func handleKoffieError(c *gin.Context, err error, fallbackMsg string) {
	var valErr *service.DomainValidationError
	if errors.As(err, &valErr) {
		response.Error(c, http.StatusBadRequest, valErr.Message, nil)
		return
	}
	if errors.Is(err, repository.ErrNotFound) {
		response.Error(c, http.StatusNotFound, "Data tidak ditemukan.", nil)
		return
	}
	response.Error(c, http.StatusInternalServerError, fallbackMsg, nil)
}

// Bootstrap handles GET /api/v1/bootstrap.
func (h *KoffieHandler) Bootstrap(c *gin.Context) {
	data, err := h.svc.Bootstrap(c.Request.Context())
	if err != nil {
		handleKoffieError(c, err, "Gagal memuat data operasional")
		return
	}
	response.Success(c, http.StatusOK, "Data berhasil dimuat", data)
}

/* ---------------- Menu ---------------- */

// ListMenus handles GET /api/v1/menus.
func (h *KoffieHandler) ListMenus(c *gin.Context) {
	menus, err := h.svc.ListMenus(c.Request.Context())
	if err != nil {
		handleKoffieError(c, err, "Gagal memuat daftar menu")
		return
	}
	response.Success(c, http.StatusOK, "Daftar menu berhasil dimuat", menus)
}

func decodeSaveMenuRequest(c *gin.Context) (model.SaveMenuRequest, error) {
	raw := make(map[string]json.RawMessage)
	if err := c.ShouldBindJSON(&raw); err != nil {
		return model.SaveMenuRequest{}, err
	}
	var req model.SaveMenuRequest
	rawBytes, _ := json.Marshal(raw)
	if err := json.Unmarshal(rawBytes, &req); err != nil {
		return model.SaveMenuRequest{}, err
	}
	_, req.HasFoto = raw["foto"]
	return req, nil
}

// CreateMenu handles POST /api/v1/menus.
func (h *KoffieHandler) CreateMenu(c *gin.Context) {
	req, err := decodeSaveMenuRequest(c)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Format data menu tidak valid.", nil)
		return
	}
	menu, err := h.svc.SaveMenu(c.Request.Context(), "", req)
	if err != nil {
		handleKoffieError(c, err, "Gagal menyimpan menu")
		return
	}
	response.Success(c, http.StatusCreated, "Menu berhasil ditambahkan", menu)
}

// UpdateMenu handles PUT /api/v1/menus/:id.
func (h *KoffieHandler) UpdateMenu(c *gin.Context) {
	req, err := decodeSaveMenuRequest(c)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Format data menu tidak valid.", nil)
		return
	}
	menu, err := h.svc.SaveMenu(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		handleKoffieError(c, err, "Gagal memperbarui menu")
		return
	}
	response.Success(c, http.StatusOK, "Menu berhasil diperbarui", menu)
}

// ToggleMenu handles PATCH /api/v1/menus/:id/toggle.
func (h *KoffieHandler) ToggleMenu(c *gin.Context) {
	menu, err := h.svc.ToggleMenu(c.Request.Context(), c.Param("id"))
	if err != nil {
		handleKoffieError(c, err, "Gagal mengubah status menu")
		return
	}
	response.Success(c, http.StatusOK, "Status menu diperbarui", menu)
}

/* ---------------- Bahan & Stok ---------------- */

// ListBahan handles GET /api/v1/bahan.
func (h *KoffieHandler) ListBahan(c *gin.Context) {
	list, err := h.svc.ListBahan(c.Request.Context())
	if err != nil {
		handleKoffieError(c, err, "Gagal memuat daftar bahan")
		return
	}
	response.Success(c, http.StatusOK, "Daftar bahan berhasil dimuat", list)
}

// CreateBahan handles POST /api/v1/bahan.
func (h *KoffieHandler) CreateBahan(c *gin.Context) {
	var req model.CreateBahanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format data bahan tidak valid.", nil)
		return
	}
	b, err := h.svc.CreateBahanWithStock(c.Request.Context(), req)
	if err != nil {
		handleKoffieError(c, err, "Gagal menambahkan bahan baru")
		return
	}
	response.Success(c, http.StatusCreated, "Bahan baru berhasil ditambahkan", b)
}

// UpdateBahan handles PUT /api/v1/bahan/:id.
func (h *KoffieHandler) UpdateBahan(c *gin.Context) {
	var req model.UpdateBahanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format data bahan tidak valid.", nil)
		return
	}
	b, err := h.svc.UpdateBahan(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		handleKoffieError(c, err, "Gagal memperbarui bahan")
		return
	}
	response.Success(c, http.StatusOK, "Bahan berhasil diperbarui", b)
}

// StockIn handles POST /api/v1/bahan/:id/in.
func (h *KoffieHandler) StockIn(c *gin.Context) {
	var req model.StockAdjustRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format data stok masuk tidak valid.", nil)
		return
	}
	b, err := h.svc.StockIn(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		handleKoffieError(c, err, "Gagal mencatat stok masuk")
		return
	}
	response.Success(c, http.StatusOK, "Stok masuk berhasil dicatat", b)
}

// StockOut handles POST /api/v1/bahan/:id/out.
func (h *KoffieHandler) StockOut(c *gin.Context) {
	var req model.StockAdjustRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format data stok keluar tidak valid.", nil)
		return
	}
	b, err := h.svc.StockOut(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		handleKoffieError(c, err, "Gagal mencatat stok keluar")
		return
	}
	response.Success(c, http.StatusOK, "Stok keluar berhasil dicatat", b)
}

// ListStockLogs handles GET /api/v1/stock-logs.
func (h *KoffieHandler) ListStockLogs(c *gin.Context) {
	logs, err := h.svc.ListStockLogs(c.Request.Context())
	if err != nil {
		handleKoffieError(c, err, "Gagal memuat riwayat stok")
		return
	}
	response.Success(c, http.StatusOK, "Riwayat stok berhasil dimuat", logs)
}

/* ---------------- Pesanan / Orders ---------------- */

// ListOrders handles GET /api/v1/orders.
func (h *KoffieHandler) ListOrders(c *gin.Context) {
	orders, err := h.svc.ListOrders(c.Request.Context())
	if err != nil {
		handleKoffieError(c, err, "Gagal memuat daftar pesanan")
		return
	}
	response.Success(c, http.StatusOK, "Daftar pesanan berhasil dimuat", orders)
}

// GetOrderByID handles GET /api/v1/orders/:id.
func (h *KoffieHandler) GetOrderByID(c *gin.Context) {
	order, err := h.svc.GetOrderByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		handleKoffieError(c, err, "Gagal memuat detail pesanan")
		return
	}
	response.Success(c, http.StatusOK, "Detail pesanan berhasil dimuat", order)
}

// CreateOrder handles POST /api/v1/orders.
func (h *KoffieHandler) CreateOrder(c *gin.Context) {
	var req model.CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format data pesanan tidak valid.", nil)
		return
	}
	order, err := h.svc.CreateOrder(c.Request.Context(), req)
	if err != nil {
		handleKoffieError(c, err, "Gagal membuat pesanan")
		return
	}
	response.Success(c, http.StatusCreated, "Pesanan berhasil dibuat", order)
}

// PayOrder handles POST /api/v1/orders/:id/pay.
func (h *KoffieHandler) PayOrder(c *gin.Context) {
	var req model.PayOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format data pembayaran tidak valid.", nil)
		return
	}
	order, err := h.svc.PayOrder(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		handleKoffieError(c, err, "Gagal memproses pembayaran")
		return
	}
	response.Success(c, http.StatusOK, "Pembayaran berhasil dicatat", order)
}

// UpdateOrderStatus handles PATCH /api/v1/orders/:id/status.
func (h *KoffieHandler) UpdateOrderStatus(c *gin.Context) {
	var req model.UpdateOrderStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format status pesanan tidak valid.", nil)
		return
	}
	if err := h.svc.SetOrderStatus(c.Request.Context(), c.Param("id"), req.Status); err != nil {
		handleKoffieError(c, err, "Gagal memperbarui status pesanan")
		return
	}
	response.Success(c, http.StatusOK, "Status pesanan berhasil diperbarui", nil)
}

// CreateChatbotOrder handles POST /api/v1/orders/chatbot (public customer endpoint).
func (h *KoffieHandler) CreateChatbotOrder(c *gin.Context) {
	var req model.CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format pesanan chatbot tidak valid.", nil)
		return
	}
	order, err := h.svc.CreateChatbotOrder(c.Request.Context(), req)
	if err != nil {
		handleKoffieError(c, err, "Gagal membuat pesanan chatbot")
		return
	}
	response.Success(c, http.StatusCreated, "Pesanan chatbot berhasil dibuat", order)
}

// CreateUnrecognizedChatOrder handles POST /api/v1/orders/chatbot/unrecognized (public customer endpoint).
func (h *KoffieHandler) CreateUnrecognizedChatOrder(c *gin.Context) {
	var req model.UnrecognizedChatOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format pesan tidak valid.", nil)
		return
	}
	order, err := h.svc.CreateUnrecognizedChatOrder(c.Request.Context(), req.RawText)
	if err != nil {
		handleKoffieError(c, err, "Gagal mencatat pesanan manual")
		return
	}
	response.Success(c, http.StatusCreated, "Pesanan diteruskan ke kasir", order)
}

// ResetDemo handles POST /api/v1/reset-demo.
func (h *KoffieHandler) ResetDemo(c *gin.Context) {
	data, err := h.svc.ResetDemoData(c.Request.Context())
	if err != nil {
		handleKoffieError(c, err, "Gagal mereset data demo")
		return
	}
	response.Success(c, http.StatusOK, "Data demo berhasil direset", data)
}

