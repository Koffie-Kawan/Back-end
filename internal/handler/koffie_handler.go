package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/koffi-kawan/platform-backend/internal/middleware"
	"github.com/koffi-kawan/platform-backend/internal/model"
	"github.com/koffi-kawan/platform-backend/internal/repository"
	"github.com/koffi-kawan/platform-backend/internal/service"
	"github.com/koffi-kawan/platform-backend/pkg/response"
)

// KoffieHandler handles HTTP requests for Koffie Kawan management & AI chat endpoints.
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
	var aiBadReq *service.AIBadRequestError
	if errors.As(err, &aiBadReq) {
		response.Error(c, aiBadReq.StatusCode, aiBadReq.Message, nil)
		return
	}
	if errors.Is(err, service.ErrAIServiceUnavailable) {
		response.Error(c, http.StatusBadGateway, "Asisten AI sedang tidak aktif atau bermasalah, silakan input manual.", nil)
		return
	}
	if errors.Is(err, repository.ErrNotFound) {
		response.Error(c, http.StatusNotFound, "Data tidak ditemukan.", nil)
		return
	}
	response.Error(c, http.StatusInternalServerError, fallbackMsg, nil)
}

func currentUserID(c *gin.Context) string {
	if v, ok := c.Get(middleware.ContextUserIDKey); ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

func currentUserRole(c *gin.Context) string {
	if v, ok := c.Get(middleware.ContextRoleKey); ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return "cashier"
}

// Bootstrap handles GET /api/v1/bootstrap.
func (h *KoffieHandler) Bootstrap(c *gin.Context) {
	data, err := h.svc.Bootstrap(c.Request.Context(), currentUserID(c))
	if err != nil {
		handleKoffieError(c, err, "Gagal memuat data operasional")
		return
	}
	response.Success(c, http.StatusOK, "Data berhasil dimuat", data)
}

// ResetDemo handles POST /api/v1/reset-demo.
func (h *KoffieHandler) ResetDemo(c *gin.Context) {
	data, err := h.svc.ResetDemoData(c.Request.Context(), currentUserID(c))
	if err != nil {
		handleKoffieError(c, err, "Gagal mereset data demo")
		return
	}
	response.Success(c, http.StatusOK, "Data demo berhasil direset", data)
}

/* ---------------- Menus ---------------- */

func (h *KoffieHandler) ListMenus(c *gin.Context) {
	menus, err := h.svc.ListMenus(c.Request.Context())
	if err != nil {
		handleKoffieError(c, err, "Gagal memuat daftar menu")
		return
	}
	response.Success(c, http.StatusOK, "Daftar menu berhasil dimuat", menus)
}

func (h *KoffieHandler) CreateMenu(c *gin.Context) {
	var req model.MenuRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format data menu tidak valid.", nil)
		return
	}
	menu, err := h.svc.CreateMenu(c.Request.Context(), req)
	if err != nil {
		handleKoffieError(c, err, "Gagal menambahkan menu")
		return
	}
	response.Success(c, http.StatusCreated, "Menu berhasil ditambahkan", menu)
}

func (h *KoffieHandler) UpdateMenu(c *gin.Context) {
	var req model.MenuRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format data menu tidak valid.", nil)
		return
	}
	menu, err := h.svc.UpdateMenu(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		handleKoffieError(c, err, "Gagal memperbarui menu")
		return
	}
	response.Success(c, http.StatusOK, "Menu berhasil diperbarui", menu)
}

func (h *KoffieHandler) ToggleMenu(c *gin.Context) {
	menu, err := h.svc.ToggleMenu(c.Request.Context(), c.Param("id"))
	if err != nil {
		handleKoffieError(c, err, "Gagal mengubah status menu")
		return
	}
	response.Success(c, http.StatusOK, "Status menu diperbarui", menu)
}

func (h *KoffieHandler) DeleteMenu(c *gin.Context) {
	if err := h.svc.DeleteMenu(c.Request.Context(), c.Param("id")); err != nil {
		handleKoffieError(c, err, "Gagal menghapus menu")
		return
	}
	response.Success(c, http.StatusOK, "Menu berhasil dihapus", nil)
}

/* ---------------- Ingredients & Stock ---------------- */

func (h *KoffieHandler) ListIngredients(c *gin.Context) {
	list, err := h.svc.ListIngredients(c.Request.Context())
	if err != nil {
		handleKoffieError(c, err, "Gagal memuat daftar bahan baku")
		return
	}
	response.Success(c, http.StatusOK, "Daftar bahan baku berhasil dimuat", list)
}

func (h *KoffieHandler) CreateIngredient(c *gin.Context) {
	var req model.IngredientRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format data bahan baku tidak valid.", nil)
		return
	}
	ing, err := h.svc.CreateIngredient(c.Request.Context(), req)
	if err != nil {
		handleKoffieError(c, err, "Gagal menambahkan bahan baku")
		return
	}
	response.Success(c, http.StatusCreated, "Bahan baku berhasil ditambahkan", ing)
}

func (h *KoffieHandler) UpdateIngredient(c *gin.Context) {
	var req model.IngredientRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format data bahan baku tidak valid.", nil)
		return
	}
	ing, err := h.svc.UpdateIngredient(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		handleKoffieError(c, err, "Gagal memperbarui bahan baku")
		return
	}
	response.Success(c, http.StatusOK, "Bahan baku berhasil diperbarui", ing)
}

func (h *KoffieHandler) MutateStock(c *gin.Context) {
	var req model.StockMutationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format perubahan stok tidak valid.", nil)
		return
	}
	ing, mov, err := h.svc.MutateStock(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		handleKoffieError(c, err, "Gagal memperbarui stok bahan baku")
		return
	}
	response.Success(c, http.StatusOK, "Stok berhasil diperbarui", gin.H{
		"ingredient": ing,
		"movement":   mov,
	})
}

func (h *KoffieHandler) DeleteIngredient(c *gin.Context) {
	if err := h.svc.DeleteIngredient(c.Request.Context(), c.Param("id")); err != nil {
		handleKoffieError(c, err, "Gagal menghapus bahan baku")
		return
	}
	response.Success(c, http.StatusOK, "Bahan baku berhasil dihapus", nil)
}

func (h *KoffieHandler) ListMovements(c *gin.Context) {
	list, err := h.svc.ListMovements(c.Request.Context())
	if err != nil {
		handleKoffieError(c, err, "Gagal memuat riwayat pergerakan stok")
		return
	}
	response.Success(c, http.StatusOK, "Riwayat pergerakan stok berhasil dimuat", list)
}

/* ---------------- Recipes ---------------- */

func (h *KoffieHandler) ListRecipes(c *gin.Context) {
	list, err := h.svc.ListRecipes(c.Request.Context())
	if err != nil {
		handleKoffieError(c, err, "Gagal memuat daftar resep")
		return
	}
	response.Success(c, http.StatusOK, "Daftar resep berhasil dimuat", list)
}

func (h *KoffieHandler) CreateRecipe(c *gin.Context) {
	var req model.RecipeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format resep tidak valid.", nil)
		return
	}
	rec, err := h.svc.CreateRecipe(c.Request.Context(), req)
	if err != nil {
		handleKoffieError(c, err, "Gagal menambahkan resep")
		return
	}
	response.Success(c, http.StatusCreated, "Resep berhasil ditambahkan", rec)
}

func (h *KoffieHandler) UpdateRecipe(c *gin.Context) {
	var req model.RecipeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format resep tidak valid.", nil)
		return
	}
	rec, err := h.svc.UpdateRecipe(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		handleKoffieError(c, err, "Gagal memperbarui resep")
		return
	}
	response.Success(c, http.StatusOK, "Resep berhasil diperbarui", rec)
}

func (h *KoffieHandler) DeleteRecipe(c *gin.Context) {
	if err := h.svc.DeleteRecipe(c.Request.Context(), c.Param("id")); err != nil {
		handleKoffieError(c, err, "Gagal menghapus resep")
		return
	}
	response.Success(c, http.StatusOK, "Resep berhasil dihapus", nil)
}

/* ---------------- Transactions ---------------- */

func (h *KoffieHandler) ListTransactions(c *gin.Context) {
	list, err := h.svc.ListTransactions(c.Request.Context())
	if err != nil {
		handleKoffieError(c, err, "Gagal memuat daftar transaksi")
		return
	}
	response.Success(c, http.StatusOK, "Daftar transaksi berhasil dimuat", list)
}

func (h *KoffieHandler) GetTransactionByID(c *gin.Context) {
	tx, err := h.svc.GetTransactionByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		handleKoffieError(c, err, "Gagal memuat detail transaksi")
		return
	}
	response.Success(c, http.StatusOK, "Detail transaksi berhasil dimuat", tx)
}

func (h *KoffieHandler) CreateTransaction(c *gin.Context) {
	var req model.CreateTransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format data transaksi tidak valid.", nil)
		return
	}
	tx, err := h.svc.CreateTransaction(c.Request.Context(), req)
	if err != nil {
		handleKoffieError(c, err, "Gagal menyimpan transaksi")
		return
	}
	response.Success(c, http.StatusCreated, "Transaksi berhasil disimpan", tx)
}

/* ---------------- AI Assistant Chat ---------------- */

func (h *KoffieHandler) ChatWithAI(c *gin.Context) {
	var req model.AIChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Pesan tidak boleh kosong.", nil)
		return
	}
	logEntry, err := h.svc.ChatWithAI(c.Request.Context(), currentUserID(c), currentUserRole(c), req)
	if err != nil {
		handleKoffieError(c, err, "Asisten AI sedang bermasalah, silakan input manual.")
		return
	}
	response.Success(c, http.StatusOK, "Analisis AI selesai", logEntry)
}

func (h *KoffieHandler) ListAIHistory(c *gin.Context) {
	logs, err := h.svc.ListAIHistory(c.Request.Context(), currentUserID(c))
	if err != nil {
		handleKoffieError(c, err, "Gagal memuat riwayat percakapan AI")
		return
	}
	response.Success(c, http.StatusOK, "Riwayat percakapan AI berhasil dimuat", logs)
}

func (h *KoffieHandler) ClearAIHistory(c *gin.Context) {
	if err := h.svc.ClearAIHistory(c.Request.Context(), currentUserID(c)); err != nil {
		handleKoffieError(c, err, "Gagal menghapus riwayat percakapan AI")
		return
	}
	response.Success(c, http.StatusOK, "Riwayat percakapan AI berhasil dihapus", nil)
}

// StockPrediction handles GET /api/v1/analytics/stock-prediction.
func (h *KoffieHandler) StockPrediction(c *gin.Context) {
	res, err := h.svc.GetStockPrediction(c.Request.Context())
	if err != nil {
		handleKoffieError(c, err, "Gagal menghitung prediksi kebutuhan stok")
		return
	}
	response.Success(c, http.StatusOK, "Prediksi kebutuhan stok berhasil dihitung", res)
}
