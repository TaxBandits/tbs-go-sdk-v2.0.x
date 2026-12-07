package handler

import (
	"github.com/TaxBandits/tbs-go-sdk-v2.0.x/server/pkg/dtos"
	"github.com/TaxBandits/tbs-go-sdk-v2.0.x/server/pkg/service"
	"github.com/gin-gonic/gin"
)

// UtilityHandler handles /utility routes on the TaxBandits public API.
type UtilityHandler interface {
	TinTokenization(c *gin.Context)
	TinTokenize(c *gin.Context)
}

type utilityHandler struct {
	service service.UtilityService
}

// NewUtilityHandler builds a UtilityHandler backed by the given UtilityService.
func NewUtilityHandler(service service.UtilityService) UtilityHandler {
	return &utilityHandler{service: service}
}

// TinTokenization forwards already-encrypted TINs unchanged.
func (h *utilityHandler) TinTokenization(c *gin.Context) {
	var request dtos.TinTokenizationRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		WriteValidationError(c, "invalid request body")
		return
	}

	response, err := h.service.TinTokenization(c.Request.Context(), request)
	if err != nil {
		WriteInternalError(c, err)
		return
	}

	WriteProxyResponse(c, response)
}

// TinTokenize takes plain TINs, encrypts them server-side, and tokenizes them.
func (h *utilityHandler) TinTokenize(c *gin.Context) {
	var request dtos.TinTokenizePlainRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		WriteValidationError(c, "invalid request body")
		return
	}

	response, err := h.service.TinTokenizePlain(c.Request.Context(), request)
	if err != nil {
		WriteInternalError(c, err)
		return
	}

	WriteProxyResponse(c, response)
}
