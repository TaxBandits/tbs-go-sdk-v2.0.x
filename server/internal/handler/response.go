package handler

import (
	"errors"
	"net/http"

	model "github.com/TaxBandits/tbs-go-sdk-v2.0.x/server/pkg/dtos"
	"github.com/gin-gonic/gin"
)

// WriteValidationError writes a 400 response with the given message,
// used when request binding/validation fails before a service is called.
func WriteValidationError(c *gin.Context, message string) {
	c.JSON(http.StatusBadRequest, gin.H{"message": message})
}

// WriteProxyResponse writes the upstream TaxBandits status code and
// payload straight through to the client.
func WriteProxyResponse(c *gin.Context, result *model.ProxyResult) {
	c.JSON(result.StatusCode, gin.H{"Response": result.Payload})
}

// WriteInternalError writes the response for a service-layer error: 400 for a request the SDK
// rejected before sending, otherwise 500, unwrapping CriticalAPIError/PayloadError to surface the
// upstream payload when available.
func WriteInternalError(c *gin.Context, err error) {
	var validationErr *model.ValidationError
	if errors.As(err, &validationErr) {
		WriteValidationError(c, validationErr.Message)
		return
	}

	var criticalErr *model.CriticalAPIError
	if errors.As(err, &criticalErr) {
		c.JSON(http.StatusInternalServerError, gin.H{"Response": criticalErr})
		return
	}

	var payloadErr *model.PayloadError
	if errors.As(err, &payloadErr) {
		c.JSON(http.StatusInternalServerError, gin.H{"Response": payloadErr.Payload})
		return
	}

	c.JSON(http.StatusInternalServerError, gin.H{"Response": err.Error()})
}
