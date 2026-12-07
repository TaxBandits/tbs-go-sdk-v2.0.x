// Package router wires the Gin engine, registering middleware and every
// HTTP route the server exposes onto the handlers that implement them.
package router

import (
	"github.com/TaxBandits/tbs-go-sdk-v2.0.x/server/internal/handler"
	"github.com/TaxBandits/tbs-go-sdk-v2.0.x/server/internal/middleware"
	"github.com/gin-gonic/gin"
)

// Options configures the security-sensitive parts of the router.
type Options struct {
	// CORSAllowedOrigins lists the browser origins allowed to call the server; "*" allows any.
	CORSAllowedOrigins []string
	// TokenEndpointEnabled registers POST /auth/gettoken, which hands a raw access token to the
	// caller. When enabled it answers only requests from loopback addresses.
	TokenEndpointEnabled bool
}

// New builds the Gin engine for the server, registering CORS/logging/
// recovery middleware and every /auth, /business, /recipient,
// /form1099utility, /form1099nec, /form1099misc, /attachment, and /utility route onto the given
// handlers.
func New(
	opts Options,
	authHandler handler.AuthHandler,
	businessHandler handler.BusinessHandler,
	recipientHandler handler.RecipientHandler,
	form1099UtilityHandler handler.Form1099UtilityHandler,
	form1099NecHandler handler.Form1099NecHandler,
	form1099MiscHandler handler.Form1099MiscHandler,
	attachmentHandler handler.AttachmentHandler,
	utilityHandler handler.UtilityHandler,
) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)

	router := gin.New()
	// Log the connection's peer address rather than a client-supplied X-Forwarded-For.
	_ = router.SetTrustedProxies(nil)
	router.Use(middleware.CORS(opts.CORSAllowedOrigins), middleware.Logger(), middleware.Recovery())

	if opts.TokenEndpointEnabled {
		router.POST("/auth/gettoken", middleware.LoopbackOnly(), authHandler.GetJWTToken)
	}

	businessRoutes := router.Group("/business")
	{
		businessRoutes.POST("/create", businessHandler.Create)
		businessRoutes.GET("/get", businessHandler.Get)
		businessRoutes.PUT("/update", businessHandler.Update)
		businessRoutes.GET("/list", businessHandler.List)
		businessRoutes.DELETE("/delete", businessHandler.Remove)
		businessRoutes.GET("/reactivate", businessHandler.Reactivate)
		businessRoutes.GET("/deactivate", businessHandler.Deactivate)
		businessRoutes.POST("/adddba", businessHandler.AddDBA)
		businessRoutes.PUT("/updatedba", businessHandler.UpdateDBA)
		businessRoutes.GET("/listdba", businessHandler.ListDBA)
		businessRoutes.DELETE("/deletedba", businessHandler.DeleteDBA)
	}

	recipientRoutes := router.Group("/recipient")
	{
		recipientRoutes.GET("/list", recipientHandler.List)
		recipientRoutes.GET("/get", recipientHandler.Get)
		recipientRoutes.POST("/create", recipientHandler.Create)
		recipientRoutes.PUT("/update", recipientHandler.Update)
		recipientRoutes.DELETE("/delete", recipientHandler.Remove)
		recipientRoutes.GET("/reactivate", recipientHandler.Reactivate)
		recipientRoutes.GET("/deactivate", recipientHandler.Deactivate)
		recipientRoutes.POST("/assignrecipients", recipientHandler.AssignRecipients)
		recipientRoutes.POST("/unassignrecipients", recipientHandler.UnassignRecipients)
		recipientRoutes.POST("/adddba", recipientHandler.AddDBA)
		recipientRoutes.PUT("/updatedba", recipientHandler.UpdateDBA)
		recipientRoutes.GET("/listdba", recipientHandler.ListDBA)
		recipientRoutes.DELETE("/deletedba", recipientHandler.DeleteDBA)
	}

	form1099UtilityRoutes := router.Group("/form1099utility")
	{
		form1099UtilityRoutes.POST("/list", form1099UtilityHandler.List)
		form1099UtilityRoutes.GET("/status", form1099UtilityHandler.Status)
		form1099UtilityRoutes.GET("/requestdraftpdfurl", form1099UtilityHandler.RequestDraftPdfUrl)
		form1099UtilityRoutes.GET("/draftpdffile", form1099UtilityHandler.DraftPdfFile)
		form1099UtilityRoutes.GET("/requestpdfurls", form1099UtilityHandler.RequestPdfUrls)
		form1099UtilityRoutes.DELETE("/delete", form1099UtilityHandler.Delete)
		form1099UtilityRoutes.POST("/transmit", form1099UtilityHandler.Transmit)
		form1099UtilityRoutes.GET("/statuslog", form1099UtilityHandler.StatusLog)
	}

	form1099NecRoutes := router.Group("/form1099nec")
	{
		form1099NecRoutes.POST("/create", form1099NecHandler.Create)
		form1099NecRoutes.GET("/get", form1099NecHandler.Get)
		form1099NecRoutes.PUT("/update", form1099NecHandler.Update)
		form1099NecRoutes.POST("/validateform", form1099NecHandler.ValidateForm)
	}

	form1099MiscRoutes := router.Group("/form1099misc")
	{
		form1099MiscRoutes.POST("/create", form1099MiscHandler.Create)
		form1099MiscRoutes.PUT("/update", form1099MiscHandler.Update)
		form1099MiscRoutes.GET("/get", form1099MiscHandler.Get)
		form1099MiscRoutes.POST("/validateform", form1099MiscHandler.ValidateForm)
	}

	attachmentRoutes := router.Group("/attachment")
	{
		attachmentRoutes.POST("/upload", attachmentHandler.Upload)
		attachmentRoutes.POST("/uploadfile", attachmentHandler.UploadFile)
		attachmentRoutes.GET("/view", attachmentHandler.View)
		attachmentRoutes.DELETE("/delete", attachmentHandler.Delete)
	}

	utilityRoutes := router.Group("/utility")
	{
		utilityRoutes.POST("/tintokenization", utilityHandler.TinTokenization)
		utilityRoutes.POST("/tintokenize", utilityHandler.TinTokenize)
	}

	return router
}
