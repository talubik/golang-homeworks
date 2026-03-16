package handler

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/talubik/golang-homeworks/task2_solution/proto/gen"
	"github.com/talubik/golang-homeworks/task2_solution/services/collector/internal/domain"
)

type RepoUseCase interface {
	Execute(owner, repo string) (*domain.Repo, error)
}

type GRPCHandler struct {
	gen.UnimplementedCollectorServiceServer
	useCase RepoUseCase
}

func NewGRPCHandler(useCase RepoUseCase) *GRPCHandler {
	return &GRPCHandler{useCase: useCase}
}

func (h *GRPCHandler) GetRepository(ctx context.Context, req *gen.GetRepositoryRequest) (*gen.GetRepositoryResponse, error) {
	repo, err := h.useCase.Execute(req.GetOwner(), req.GetRepo())
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get repository info: %v", err)
	}

	return &gen.GetRepositoryResponse{
		Name:        repo.Name,
		Description: repo.Description,
		Stars:       int64(repo.Stars),
		Forks:       int64(repo.Forks),
		CreatedAt:   repo.CreatedAt,
	}, nil
}
