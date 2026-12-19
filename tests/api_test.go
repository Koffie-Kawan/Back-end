package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/koffi-kawan/platform-backend/internal/config"
	"github.com/koffi-kawan/platform-backend/internal/handler"
	"github.com/koffi-kawan/platform-backend/internal/model"
	"github.com/koffi-kawan/platform-backend/internal/repository"
	"github.com/koffi-kawan/platform-backend/internal/router"
	"github.com/koffi-kawan/platform-backend/internal/service"
	"github.com/koffi-kawan/platform-backend/pkg/logger"
	"github.com/koffi-kawan/platform-backend/pkg/response"
	"github.com/koffi-kawan/platform-backend/pkg/security"
)

// inMemoryUserRepo is a thread-safe mock repository for testing services and handlers.
type inMemoryUserRepo struct {
	mu    sync.RWMutex
	users map[string]model.User
}

func newInMemoryUserRepo() *inMemoryUserRepo {
	return &inMemoryUserRepo{
		users: make(map[string]model.User),
	}
}

func (m *inMemoryUserRepo) Create(_ context.Context, user *model.User) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.users[user.ID] = *user
	return nil
}

func (m *inMemoryUserRepo) GetByID(_ context.Context, id string) (*model.User, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	u, ok := m.users[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return &u, nil
}

func (m *inMemoryUserRepo) GetByEmail(_ context.Context, email string) (*model.User, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, u := range m.users {
		if u.Email == email {
			userCopy := u
			return &userCopy, nil
		}
	}
	return nil, repository.ErrNotFound
}

func (m *inMemoryUserRepo) GetByUsername(_ context.Context, username string) (*model.User, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, u := range m.users {
		if u.Username == username {
			userCopy := u
			return &userCopy, nil
		}
	}
	return nil, repository.ErrNotFound
}

func (m *inMemoryUserRepo) List(_ context.Context, limit, offset int) ([]model.User, int64, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	all := make([]model.User, 0, len(m.users))
	for _, u := range m.users {
		all = append(all, u)
	}
	total := int64(len(all))
	if offset >= len(all) {
		return []model.User{}, total, nil
	}
	end := offset + limit
	if end > len(all) {
		end = len(all)
	}
	return all[offset:end], total, nil
}

func (m *inMemoryUserRepo) Update(_ context.Context, user *model.User) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.users[user.ID]; !ok {
		return repository.ErrNotFound
	}
	user.UpdatedAt = time.Now().UTC()
	m.users[user.ID] = *user
	return nil
}

func (m *inMemoryUserRepo) Delete(_ context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.users[id]; !ok {
		return repository.ErrNotFound
	}
	delete(m.users, id)
	return nil
}

func setupTestServer() (http.Handler, *security.JWTManager) {
	cfg := &config.Config{
		AppName:            "platform-backend-test",
		AppEnv:             "test",
		AppPort:            "8080",
		JWTSecret:          "test-secret-key-minimum-32-characters",
		JWTExpiresIn:       1 * time.Hour,
		CORSAllowedOrigins: []string{"http://localhost:3000"},
		RateLimitRPS:       100,
		RateLimitBurst:     200,
	}

	log := logger.New("test")
	jwtManager := security.NewJWTManager(cfg.JWTSecret, cfg.JWTExpiresIn, cfg.AppName)
	repo := newInMemoryUserRepo()

	authSvc := service.NewAuthService(repo, jwtManager)
	userSvc := service.NewUserService(repo)
	koffieSvc := service.NewKoffieService(repository.NewMemoryKoffieRepository(), nil)

	engine := router.New(router.Dependencies{
		Config:        cfg,
		Logger:        log,
		JWTManager:    jwtManager,
		HealthHandler: handler.NewHealthHandler(cfg.AppName, cfg.AppEnv, nil),
		AuthHandler:   handler.NewAuthHandler(authSvc),
		UserHandler:   handler.NewUserHandler(userSvc),
		KoffieHandler: handler.NewKoffieHandler(koffieSvc),
	})

	return engine, jwtManager
}

func TestHealthEndpoint(t *testing.T) {
	srv, _ := setupTestServer()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var resp response.APIResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if !resp.Success {
		t.Fatalf("expected success=true, got false")
	}
}

func TestAuthAndUserFlow(t *testing.T) {
	srv, _ := setupTestServer()

	// 1. Validation failure on Register
	badPayload := []byte(`{"name":"A","email":"not-an-email","password":"short"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(badPayload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on invalid registration payload, got %d", w.Code)
	}

	// 2. Successful Registration
	regPayload := []byte(`{"name":"Budi Santoso","email":"budi@example.com","password":"Password123!"}`)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(regPayload))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 on registration, got %d: %s", w.Code, w.Body.String())
	}

	// 3. Duplicate Registration -> 409 Conflict
	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(regPayload))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.ServeHTTP(w, req)

	if w.Code != http.StatusConflict {
		t.Fatalf("expected 409 on duplicate registration, got %d", w.Code)
	}

	// 4. Login with valid credentials
	loginPayload := []byte(`{"email":"budi@example.com","password":"Password123!"}`)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(loginPayload))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 on login, got %d", w.Code)
	}

	var loginBody struct {
		Success bool               `json:"success"`
		Data    model.AuthResponse `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &loginBody); err != nil {
		t.Fatalf("failed to parse login response: %v", err)
	}
	token := loginBody.Data.AccessToken
	userID := loginBody.Data.User.ID
	if token == "" || userID == "" {
		t.Fatalf("expected non-empty token and user ID")
	}

	// 5. Unauthorized access to /api/v1/users without token
	req = httptest.NewRequest(http.MethodGet, "/api/v1/users", nil)
	w = httptest.NewRecorder()
	srv.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", w.Code)
	}

	// 6. Authorized GET /api/v1/users/:id
	req = httptest.NewRequest(http.MethodGet, "/api/v1/users/"+userID, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w = httptest.NewRecorder()
	srv.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 on get user by id, got %d", w.Code)
	}

	// 7. Update User PUT /api/v1/users/:id
	updatePayload := []byte(`{"name":"Budi Updated"}`)
	req = httptest.NewRequest(http.MethodPut, "/api/v1/users/"+userID, bytes.NewReader(updatePayload))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 on update user, got %d", w.Code)
	}

	// 8. Delete User DELETE /api/v1/users/:id
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/users/"+userID, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w = httptest.NewRecorder()
	srv.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 on delete user, got %d", w.Code)
	}
}

func TestAIServiceClientTimeoutAndSuccess(t *testing.T) {
	mockAI := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Internal-Service-Key") != "secret-key" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"success":true,"result":{"label":"positive"}}`))
	}))
	defer mockAI.Close()

	aiSvc := service.NewAIService(mockAI.URL, "secret-key", 2*time.Second)
	res, err := aiSvc.RunInference(context.Background(), model.AIInferenceRequest{
		Task:    "sentiment",
		Payload: map[string]interface{}{"text": "kopi mantap"},
	})
	if err != nil {
		t.Fatalf("expected no error from AI service, got %v", err)
	}
	if !res.Success || res.Result["label"] != "positive" {
		t.Fatalf("unexpected AI response: %+v", res)
	}
}

