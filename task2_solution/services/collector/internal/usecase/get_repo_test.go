package usecase_test

import (
	"fmt"
	"testing"

	"github.com/talubik/golang-homeworks/task2_solution/services/collector/internal/domain"
	"github.com/talubik/golang-homeworks/task2_solution/services/collector/internal/usecase"
)

type mockAdapter struct {
	repo *domain.Repo
	err  error
}

func (m *mockAdapter) GetRepoInfo(owner, repo string) (*domain.Repo, error) {
	return m.repo, m.err
}

func TestGetRepoUseCase_Execute(t *testing.T) {
	expected := &domain.Repo{Name: "go", Stars: 100}
	uc := usecase.NewGetRepoUseCase(&mockAdapter{repo: expected})

	result, err := uc.Execute("golang", "go")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Name != expected.Name {
		t.Errorf("got %s, want %s", result.Name, expected.Name)
	}
}

func TestGetRepoUseCase_Error(t *testing.T) {
	uc := usecase.NewGetRepoUseCase(&mockAdapter{err: fmt.Errorf("not found")})

	_, err := uc.Execute("golang", "go")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}
