package usecase

import (
	"github.com/talubik/golang-homeworks/task2_solution/services/collector/internal/domain"
)

type RepoUseCase interface {
	GetRepoInfo(owner, repo string) (*domain.Repo, error)
}

type GetRepoUseCase struct {
	adapter RepoUseCase
}

func NewGetRepoUseCase(adapter RepoUseCase) *GetRepoUseCase {
	return &GetRepoUseCase{adapter: adapter}
}

func (uc *GetRepoUseCase) Execute(owner, repo string) (*domain.Repo, error) {
	return uc.adapter.GetRepoInfo(owner, repo)
}
