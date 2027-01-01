package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
	Rule    string `json:"rule"`
}

type ResponseData struct {
	Code    Code         `json:"code"`
	Message string       `json:"message"`
	Data    any          `json:"data"`
	Errors  []FieldError `json:"errors,omitempty"`
}

func Success(c *gin.Context, code Code, data interface{}) {
	c.JSON(http.StatusOK, ResponseData{
		Code:    code,
		Message: GetMessage(code),
		Data:    data,
	})
}

func Error(c *gin.Context, status int, code Code, message string, fieldErrors ...FieldError) {
	if message == "" {
		message = GetMessage(code)
	}
	c.JSON(status, ResponseData{
		Code:    code,
		Message: message,
		Data:    nil,
		Errors:  fieldErrors,
	})
}
