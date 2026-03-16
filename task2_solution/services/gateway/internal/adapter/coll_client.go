package adapter

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/talubik/golang-homeworks/task2_solution/proto/gen"
	"github.com/talubik/golang-homeworks/task2_solution/services/gateway/internal/domain"
)

type CollectorClient struct {
	client gen.CollectorServiceClient
}

func NewCollectorClient(addr string) (*CollectorClient, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	client := gen.NewCollectorServiceClient(conn)
	return &CollectorClient{client: client}, nil
}

func (c *CollectorClient) GetRepoInfo(owner, repo string) (*domain.Repo, error) {
	resp, err := c.client.GetRepository(context.Background(), &gen.GetRepositoryRequest{
		Owner: owner,
		Repo:  repo,
	})
	if err != nil {
		return nil, err
	}
	return &domain.Repo{
		Name:        resp.GetName(),
		Description: resp.GetDescription(),
		Stars:       resp.GetStars(),
		Forks:       resp.GetForks(),
		CreatedAt:   resp.GetCreatedAt(),
	}, nil
}
