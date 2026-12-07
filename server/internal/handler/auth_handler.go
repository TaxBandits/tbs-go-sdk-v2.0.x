package handler

import (
	"net/http"

	"github.com/TaxBandits/tbs-go-sdk-v2.0.x/server/pkg/dtos"
	"github.com/TaxBandits/tbs-go-sdk-v2.0.x/server/pkg/service"
	"github.com/gin-gonic/gin"
)

// AuthHandler handles the manual OAuth token endpoint.
type AuthHandler interface {
	GetJWTToken(c *gin.Context)
}

type authHandler struct {
	service service.AuthService
}

// NewAuthHandler builds an AuthHandler backed by the given AuthService.
func NewAuthHandler(service service.AuthService) AuthHandler {
	return &authHandler{service: service}
}

func (h *authHandler) GetJWTToken(c *gin.Context) {
	var request dtos.AuthTokenRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		WriteValidationError(c, "scope and forms are required")
		return
	}

	scope, err := service.ValidateTokenRequest(request.Scope, request.Forms)
	if err != nil {
		WriteValidationError(c, err.Error())
		return
	}

	token, err := h.service.GetJWT(c.Request.Context(), scope, request.Forms, false)
	if err != nil {
		WriteInternalError(c, err)
		return
	}

	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, gin.H{"Response": token})
}
