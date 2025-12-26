package gin

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"super-duper-system-try-2/docs/models"
	"super-duper-system-try-2/internal/application"
)

func writeError(c *gin.Context, err error) {
	switch err {
	case application.ErrNotFound:
		c.JSON(http.StatusNotFound, models.ErrorResponse{Message: "not found"})
	case application.ErrConflict:
		c.JSON(http.StatusConflict, models.ErrorResponse{Message: "conflict"})
	case application.ErrUnauthorized:
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{Message: "unauthorized"})
	case application.ErrBadRequest:
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Message: "bad request"})
	default:
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Message: "internal error"})
	}
}

func parseUUIDParam(c *gin.Context, name string) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param(name))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Message: "bad request"})
		return uuid.Nil, false
	}
	return id, true
}

func parseUUIDString(s string) (uuid.UUID, error) {
	return uuid.Parse(s)
}

func parsePagination(c *gin.Context) application.Pagination {
	limit := 20
	offset := 0
	if v := c.Query("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			limit = n
		}
	}
	if v := c.Query("offset"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			offset = n
		}
	}
	if limit > 100 {
		limit = 100
	}
	return application.Pagination{Limit: limit, Offset: offset}
}

func ensureOffsetExists(c *gin.Context, total, offset int) bool {
	if total == 0 {
		if offset > 0 {
			c.JSON(http.StatusNotFound, models.ErrorResponse{Message: "not found"})
			return false
		}
		return true
	}
	if offset >= total {
		c.JSON(http.StatusNotFound, models.ErrorResponse{Message: "not found"})
		return false
	}
	return true
}

func parseTimeQuery(c *gin.Context, key string) (*time.Time, bool) {
	v := c.Query(key)
	if v == "" {
		return nil, true
	}
	t, err := time.Parse(time.RFC3339, v)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Message: "bad request"})
		return nil, false
	}
	tt := t.UTC()
	return &tt, true
}


