package response

import (
	"math"
	"net/http"
	"sociomile/pkg/validator"

	"github.com/gin-gonic/gin"
)

type Meta struct {
	Page      int  `json:"page"`
	Limit     int  `json:"limit"`
	Total     int  `json:"total"`
	TotalPage int  `json:"total_page"`
	HasPrev   bool `json:"has_prev"`
	HasNext   bool `json:"has_next"`
}

func Metadata(page, limit, total int) *Meta {
	totalPage := int(math.Ceil(float64(total) / float64(limit)))
	return &Meta{
		Page:      page,
		Limit:     limit,
		Total:     total,
		TotalPage: totalPage,
		HasPrev:   page > 1,
		HasNext:   page < totalPage,
	}
}

type DataWrapper[T any] struct {
	Success  bool   `json:"success"`
	Message  string `json:"message"`
	Data     T      `json:"data"`
	Metadata *Meta  `json:"meta,omitempty"`
}

func Success[T any](c *gin.Context, message string, data T, metadata *Meta) {
	c.JSON(http.StatusOK, DataWrapper[T]{
		Success:  true,
		Message:  message,
		Data:     data,
		Metadata: metadata,
	})
}

func Created[T any](c *gin.Context, message string, data T) {
	c.JSON(http.StatusCreated, DataWrapper[T]{
		Success: true,
		Message: message,
		Data:    data,
	})
}

func Error(c *gin.Context, statusCode int, message string) {
	c.JSON(statusCode, DataWrapper[any]{
		Success: false,
		Message: message,
		Data:    nil,
	})
}

func ErrorWithCode(c *gin.Context, statusCode int, message string) {
	c.JSON(statusCode, gin.H{
		"success": false,
		"message": message,
		"data":    nil,
	})
}

func HandleError(c *gin.Context, err error) {
	switch e := err.(type) {
	case *validator.ValidationError:
		ErrorWithCode(c, http.StatusBadRequest, e.Message)
	case *validator.ConflictError:
		ErrorWithCode(c, http.StatusConflict, e.Message)
	case *validator.NotFoundError:
		ErrorWithCode(c, http.StatusNotFound, e.Message)
	case *validator.ForbiddenError:
		ErrorWithCode(c, http.StatusForbidden, e.Message)
	default:
		Error(c, http.StatusInternalServerError, "internal server error")
	}
}
