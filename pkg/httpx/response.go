// Package httpx contains HTTP helpers shared by all handlers: a uniform JSON
// envelope, error mapping, request binding and pagination parsing.
package httpx

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"github.com/Atharvmm/KRU/pkg/apperror"
	"github.com/Atharvmm/KRU/pkg/logger"
)

type envelope struct {
	Success bool            `json:"success"`
	Data    any             `json:"data,omitempty"`
	Meta    any             `json:"meta,omitempty"`
	Error   *apperror.Error `json:"error,omitempty"`
}

func OK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, envelope{Success: true, Data: data})
}

func OKWithMeta(c *gin.Context, data, meta any) {
	c.JSON(http.StatusOK, envelope{Success: true, Data: data, Meta: meta})
}

func Created(c *gin.Context, data any) {
	c.JSON(http.StatusCreated, envelope{Success: true, Data: data})
}

func NoContent(c *gin.Context) { c.Status(http.StatusNoContent) }

// Error writes an error envelope, logging internal errors with the request logger.
func Error(c *gin.Context, err error) {
	ae := apperror.From(err)
	if ae.Status >= 500 {
		logger.FromContext(c.Request.Context()).Error("request failed", "err", err, "path", c.FullPath())
	}
	c.AbortWithStatusJSON(ae.Status, envelope{Success: false, Error: ae})
}

// BindJSON binds and validates the body, converting validation failures into a
// 422 with per-field details.
func BindJSON(c *gin.Context, dst any) bool {
	if err := c.ShouldBindJSON(dst); err != nil {
		var verr validator.ValidationErrors
		if errors.As(err, &verr) {
			details := make(map[string]string, len(verr))
			for _, fe := range verr {
				details[fe.Field()] = fe.Tag()
			}
			Error(c, apperror.Validation("validation failed").WithDetails(details))
			return false
		}
		Error(c, apperror.BadRequest("invalid request body: "+err.Error()))
		return false
	}
	return true
}

// ParamUint64 parses a positive integer path parameter.
func ParamUint64(c *gin.Context, name string) (uint64, bool) {
	v, err := strconv.ParseUint(c.Param(name), 10, 64)
	if err != nil || v == 0 {
		Error(c, apperror.BadRequest("invalid "+name))
		return 0, false
	}
	return v, true
}

// QueryUint64 parses an optional unsigned query param (0 when absent).
func QueryUint64(c *gin.Context, name string) uint64 {
	v, _ := strconv.ParseUint(c.Query(name), 10, 64)
	return v
}

// Pagination is a simple limit/offset pair derived from ?limit=&offset=.
type Pagination struct {
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

func GetPagination(c *gin.Context, defLimit, maxLimit int) Pagination {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", strconv.Itoa(defLimit)))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	if limit <= 0 {
		limit = defLimit
	}
	if limit > maxLimit {
		limit = maxLimit
	}
	if offset < 0 {
		offset = 0
	}
	return Pagination{Limit: limit, Offset: offset}
}
