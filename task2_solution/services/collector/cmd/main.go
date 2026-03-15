package main

import (
    "log"
    "net"
    "net/http"

    "google.golang.org/grpc"

    "github.com/talubik/golang-homeworks/task2_solution/proto/gen"
    "github.com/talubik/golang-homeworks/task2_solution/services/collector/internal/adapter"
    "github.com/talubik/golang-homeworks/task2_solution/services/collector/internal/handler"
    "github.com/talubik/golang-homeworks/task2_solution/services/collector/internal/usecase"
)

func main() {
    ghAdapter := adapter.NewGHAdapter(&http.Client{})
    getRepoUC := usecase.NewGetRepoUseCase(ghAdapter)
    grpcHandler := handler.NewGRPCHandler(getRepoUC)

    lis, err := net.Listen("tcp", ":50051")
    if err != nil {
        log.Fatalf("failed to listen: %v", err)
    }

    server := grpc.NewServer()
    gen.RegisterCollectorServiceServer(server, grpcHandler)

    log.Println("Collector gRPC server listening on :50051")
    if err := server.Serve(lis); err != nil {
        log.Fatalf("failed to serve: %v", err)
    }
}