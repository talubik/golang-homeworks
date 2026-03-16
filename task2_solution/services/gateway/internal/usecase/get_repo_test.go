package usecase_test

import (
	"fmt"
	"testing"

	"github.com/talubik/golang-homeworks/task2_solution/services/gateway/internal/domain"
	"github.com/talubik/golang-homeworks/task2_solution/services/gateway/internal/usecase"
)

type mockProvider struct {
	repo *domain.Repo
	err  error
}

func (m *mockProvider) GetRepoInfo(_, _ string) (*domain.Repo, error) {
	return m.repo, m.err
}

func TestExecute_Success(t *testing.T) {
	expected := &domain.Repo{Name: "go", Stars: 100, Forks: 50}
	uc := usecase.NewGetRepoUseCase(&mockProvider{repo: expected})

	result, err := uc.Execute("golang", "go")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Name != expected.Name {
		t.Errorf("got name %q, expected %q", result.Name, expected.Name)
	}
}

func TestExecute_Error(t *testing.T) {
	uc := usecase.NewGetRepoUseCase(&mockProvider{err: fmt.Errorf("repository not found")})

	_, err := uc.Execute("golang", "nonexistent")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}
