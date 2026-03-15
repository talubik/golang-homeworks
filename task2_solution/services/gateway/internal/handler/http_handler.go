package handler

import (
    "net/http"

    "github.com/gin-gonic/gin"
    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/status"

    "github.com/talubik/golang-homeworks/task2_solution/services/gateway/internal/domain"
)

type RepoUseCase interface {
	Execute(owner, repo string) (*domain.Repo, error)
}

type HTTPHandler struct {
	useCase RepoUseCase
}

func NewHTTPHandler(useCase RepoUseCase) *HTTPHandler {
	return &HTTPHandler{useCase: useCase}
}

func (h *HTTPHandler) RegisterRoutes(router *gin.Engine) {
	router.GET("/repo/:owner/:repo", h.GetRepo)
}

// GetRepo godoc
// @Summary      Get repository info
// @Description  Returns GitHub repository information
// @Tags         repos
// @Produce      json
// @Param        owner  path      string  true  "Repository owner"
// @Param        repo   path      string  true  "Repository name"
// @Success      200    {object}  domain.Repo
// @Failure      404    {object}  map[string]string
// @Failure      500    {object}  map[string]string
// @Router       /repo/{owner}/{repo} [get]
func (h *HTTPHandler) GetRepo(c *gin.Context) {
    owner := c.Param("owner")
    repo := c.Param("repo")

    result, err := h.useCase.Execute(owner, repo)
    if err != nil {
        if st, ok := status.FromError(err); ok && st.Code() == codes.NotFound {
            c.JSON(http.StatusNotFound, gin.H{"error": st.Message()})
            return
        }
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, result)
}