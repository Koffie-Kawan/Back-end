package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/koffi-kawan/platform-backend/internal/model"
)

var (
	ErrAIServiceUnavailable = errors.New("ai service is temporarily unavailable")
)

// AIBadRequestError carries a 4xx error message returned by the Python AI Service.
type AIBadRequestError struct {
	StatusCode int
	Message    string
}

func (e *AIBadRequestError) Error() string {
	return e.Message
}

// AIService defines communication with the external Python/FastAPI AI Service.
type AIService interface {
	RunInference(ctx context.Context, req model.AIInferenceRequest) (*model.AIInferenceResponse, error)
}

type aiService struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

// NewAIService creates a new AIService client with strict timeouts and service authentication.
func NewAIService(baseURL, apiKey string, timeout time.Duration) AIService {
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	return &aiService{
		baseURL: strings.TrimRight(baseURL, "/"),
		apiKey:  apiKey,
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

func (s *aiService) RunInference(ctx context.Context, req model.AIInferenceRequest) (*model.AIInferenceResponse, error) {
	bodyBytes, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal AI request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		s.baseURL+"/internal/v1/inference",
		bytes.NewReader(bodyBytes),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create AI service request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	if s.apiKey != "" {
		httpReq.Header.Set("X-Internal-Service-Key", s.apiKey)
	}

	resp, err := s.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrAIServiceUnavailable, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= http.StatusInternalServerError {
		return nil, ErrAIServiceUnavailable
	}

	var aiResp model.AIInferenceResponse
	if err := json.NewDecoder(resp.Body).Decode(&aiResp); err != nil {
		return nil, fmt.Errorf("failed to decode AI service response: %w", err)
	}

	if resp.StatusCode >= http.StatusBadRequest {
		msg := strings.TrimSpace(aiResp.Error)
		if msg == "" {
			msg = fmt.Sprintf("Layanan AI menolak permintaan (HTTP %d).", resp.StatusCode)
		}
		return &aiResp, &AIBadRequestError{
			StatusCode: resp.StatusCode,
			Message:    msg,
		}
	}

	return &aiResp, nil
}
