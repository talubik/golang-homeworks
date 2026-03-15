package usecase

import (
    "github.com/talubik/golang-homeworks/task2_solution/services/gateway/internal/domain"
)

type RepoProvider interface {
    GetRepoInfo(owner, repo string) (*domain.Repo, error)
}

type GetRepoUseCase struct {
    provider RepoProvider
}

func NewGetRepoUseCase(provider RepoProvider) *GetRepoUseCase {
    return &GetRepoUseCase{provider: provider}
}

func (uc *GetRepoUseCase) Execute(owner, repo string) (*domain.Repo, error) {
    return uc.provider.GetRepoInfo(owner, repo)
}
