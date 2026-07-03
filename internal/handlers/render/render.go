package render

import (
	"errors"
	"net/http"

	"agnos_backend_test/internal/core/appcontext"
	"agnos_backend_test/internal/core/apperror"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func JSON(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, data)
}

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Error renders *apperror.Error with its status/message (locale-aware);
// anything else is logged and returned as a 500.
func Error(c *gin.Context, err error) {
	locale := c.GetString(appcontext.LangKey)
	if locale == "" {
		locale = "th"
	}

	var appErr *apperror.Error
	if errors.As(err, &appErr) {
		// Log the underlying cause (raw driver/HTTP error) when present — the
		// client only ever sees the friendly message, but ops keeps the detail.
		if cause := errors.Unwrap(appErr); cause != nil {
			logrus.Errorf("%s: %v", appErr.Code, cause)
		}
		c.JSON(appErr.Status, errorBody{Code: appErr.Code, Message: appErr.Message(locale)})
		return
	}

	logrus.Errorf("unhandled error: %s", err)
	c.JSON(apperror.ErrInternal.Status, errorBody{
		Code:    apperror.ErrInternal.Code,
		Message: apperror.ErrInternal.Message(locale),
	})
}
