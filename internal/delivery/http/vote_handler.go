package http

import (
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/RedditUclaista/vote-service/internal/dto"
	"github.com/RedditUclaista/vote-service/internal/usecases"
)

type VoteHandler struct {
	useCase usecases.VoteUseCase
}

func NewVoteHandler(e *echo.Echo, useCase usecases.VoteUseCase) {
	handler := &VoteHandler{useCase: useCase}

	api := e.Group("/api/v1/votes")
	api.PUT("/:target_type/:target_id", handler.CastVote)
	api.DELETE("/:target_type/:target_id", handler.RemoveVote)
	api.POST("/batch", handler.GetBatchVotes)
}

func (h *VoteHandler) CastVote(c *echo.Context) error {
	targetType := c.Param("target_type")
	targetID := c.Param("target_id")
	userID := c.Request().Header.Get("X-User-Id")
	userRole := c.Request().Header.Get("X-User-Role") // e.g., STUDENT or TEACHER

	if userID == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "missing user id"})
	}

	var req dto.VoteRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid payload"})
	}

	err := h.useCase.CastVote(c.Request().Context(), userID, targetID, targetType, userRole, req.Vote, req.AuthorID)
	if err != nil {
		if err == usecases.ErrInvalidTargetType || err == usecases.ErrInvalidVoteValue {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "internal server error"})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "vote casted successfully"})
}

func (h *VoteHandler) RemoveVote(c *echo.Context) error {
	targetType := c.Param("target_type")
	targetID := c.Param("target_id")
	userID := c.Request().Header.Get("X-User-Id")

	if userID == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "missing user id"})
	}

	err := h.useCase.RemoveVote(c.Request().Context(), userID, targetID, targetType)
	if err != nil {
		if err == usecases.ErrInvalidTargetType {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "internal server error"})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "vote removed successfully"})
}

func (h *VoteHandler) GetBatchVotes(c *echo.Context) error {
	userID := c.Request().Header.Get("X-User-Id")
	if userID == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "missing user id"})
	}

	var req struct {
		TargetIDs []string `json:"target_ids"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid payload"})
	}

	votes, err := h.useCase.GetUserVotesBatch(c.Request().Context(), userID, req.TargetIDs)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "internal server error"})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{"votes": votes})
}
