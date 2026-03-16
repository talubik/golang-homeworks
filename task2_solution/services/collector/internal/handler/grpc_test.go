package handler_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/talubik/golang-homeworks/task2_solution/proto/gen"
	"github.com/talubik/golang-homeworks/task2_solution/services/collector/internal/domain"
	"github.com/talubik/golang-homeworks/task2_solution/services/collector/internal/handler"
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

func TestGetRepository_Success(t *testing.T) {
	repo := &domain.Repo{Name: "go", Description: "golang", Stars: 100, Forks: 50, CreatedAt: "01.01.2026"}
	h := handler.NewGRPCHandler(&mockUseCase{repo: repo})

	resp, err := h.GetRepository(context.Background(), &gen.GetRepositoryRequest{
		Owner: "golang",
		Repo:  "go",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Name != repo.Name {
		t.Errorf("got name %q, expected %q", resp.Name, repo.Name)
	}
	if resp.Stars != int64(repo.Stars) {
		t.Errorf("got stars %d, expected %d", resp.Stars, repo.Stars)
	}
}

func TestGetRepository_Error(t *testing.T) {
	h := handler.NewGRPCHandler(&mockUseCase{err: fmt.Errorf("repository not found")})

	_, err := h.GetRepository(context.Background(), &gen.GetRepositoryRequest{
		Owner: "golang",
		Repo:  "nonexistent",
	})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	st, ok := status.FromError(err)
	if !ok {
		t.Fatal("expected gRPC status error")
	}
	if st.Code() != codes.Internal {
		t.Errorf("got code %v, expected %v", st.Code(), codes.Internal)
	}
}
