package handler_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/talubik/golang-homeworks/task2_solution/services/gateway/internal/domain"
	"github.com/talubik/golang-homeworks/task2_solution/services/gateway/internal/handler"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type mockUseCase struct {
	repo *domain.Repo
	err  error
}

func (m *mockUseCase) Execute(_, _ string) (*domain.Repo, error) {
	return m.repo, m.err
}

func setupRouter(uc handler.RepoUseCase) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := handler.NewHTTPHandler(uc)
	h.RegisterRoutes(r)
	return r
}

func TestGetRepo_Success(t *testing.T) {
	expected := &domain.Repo{Name: "go", Stars: 100, Forks: 50}
	r := setupRouter(&mockUseCase{repo: expected})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/repo/golang/go", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("got status %d, expected %d", w.Code, http.StatusOK)
	}

	var result domain.Repo
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if result.Name != expected.Name {
		t.Errorf("got name %q, expected %q", result.Name, expected.Name)
	}
}

func TestGetRepo_NotFound(t *testing.T) {
	grpcErr := status.Error(codes.NotFound, "repository not found")
	r := setupRouter(&mockUseCase{err: grpcErr})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/repo/golang/nonexistent", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("got status %d, expected %d", w.Code, http.StatusNotFound)
	}
}

func TestGetRepo_InternalError(t *testing.T) {
	r := setupRouter(&mockUseCase{err: fmt.Errorf("internal error")})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/repo/golang/go", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("got status %d, expected %d", w.Code, http.StatusInternalServerError)
	}
}
