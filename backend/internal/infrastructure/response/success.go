package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
	json "github.com/goccy/go-json"
)

const contentTypeJSON = "application/json; charset=utf-8"

var internalServerErrorBytes = []byte(`{"status":"error","message":"internal server error"}`)

type SuccessResponse[T any] struct {
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
	Data    T      `json:"data,omitempty"`
}

func NewSuccessResponse[T any](c *gin.Context, status int, message string, data T) {
	writeJSON(c, status, SuccessResponse[T]{
		Status:  "success",
		Message: message,
		Data:    data,
	})
}

func writeJSON(c *gin.Context, status int, payload any) {
	body, err := json.Marshal(payload)
	if err != nil {
		c.Header("Content-Type", contentTypeJSON)
		c.Status(http.StatusInternalServerError)
		_, _ = c.Writer.Write(internalServerErrorBytes)
		return
	}

	c.Header("Content-Type", contentTypeJSON)
	c.Status(status)
	_, _ = c.Writer.Write(body)
}
