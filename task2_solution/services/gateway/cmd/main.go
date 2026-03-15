package main

import (
    "log"
    "os"

    "github.com/gin-gonic/gin"
    swaggerFiles "github.com/swaggo/files"
    ginSwagger "github.com/swaggo/gin-swagger"

    "github.com/talubik/golang-homeworks/task2_solution/services/gateway/docs"
    "github.com/talubik/golang-homeworks/task2_solution/services/gateway/internal/adapter"
    "github.com/talubik/golang-homeworks/task2_solution/services/gateway/internal/handler"
    "github.com/talubik/golang-homeworks/task2_solution/services/gateway/internal/usecase"
)

// @title           GitHub Repo API
// @version         1.0
// @description     API Gateway for GitHub repository info
// @host            localhost:8080
// @BasePath        /
func main() {
    collectorAddr := os.Getenv("COLLECTOR_ADDR")
    if collectorAddr == "" {
        collectorAddr = "localhost:50051"
    }

    collectorClient, err := adapter.NewCollectorClient(collectorAddr)
    if err != nil {
        log.Fatalf("failed to connect to collector: %v", err)
    }

    getRepoUC := usecase.NewGetRepoUseCase(collectorClient)
    httpHandler := handler.NewHTTPHandler(getRepoUC)
    if host := os.Getenv("SWAGGER_HOST"); host != "" {
        docs.SwaggerInfo.Host = host
    }
    r := gin.Default()
    httpHandler.RegisterRoutes(r)
    r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

    log.Println("Gateway HTTP server listening on :8080")
    if err := r.Run(":8080"); err != nil {
        log.Fatalf("failed to run server: %v", err)
    }
}
