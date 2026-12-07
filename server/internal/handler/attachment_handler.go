package handler

import (
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/TaxBandits/tbs-go-sdk-v2.0.x/server/pkg/dtos"
	"github.com/TaxBandits/tbs-go-sdk-v2.0.x/server/pkg/service"
	"github.com/TaxBandits/tbs-go-sdk-v2.0.x/server/pkg/utils"
	"github.com/gin-gonic/gin"
)

// AttachmentHandler handles /attachment routes: JSON upload (base64 or URL), multipart file
// upload, view, and delete.
type AttachmentHandler interface {
	Upload(c *gin.Context)
	UploadFile(c *gin.Context)
	View(c *gin.Context)
	Delete(c *gin.Context)
}

type attachmentHandler struct {
	service service.AttachmentService
}

// NewAttachmentHandler builds an AttachmentHandler backed by the given AttachmentService.
func NewAttachmentHandler(service service.AttachmentService) AttachmentHandler {
	return &attachmentHandler{service: service}
}

func (h *attachmentHandler) Upload(c *gin.Context) {
	var request dtos.UploadAttachmentRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		WriteValidationError(c, "invalid request body")
		return
	}

	response, err := h.service.Upload(c.Request.Context(), request)
	if err != nil {
		WriteInternalError(c, err)
		return
	}

	WriteProxyResponse(c, response)
}

// UploadFile accepts multipart/form-data with a RecordId field and a PDF in the "file" field.
func (h *attachmentHandler) UploadFile(c *gin.Context) {
	// Leave headroom for the multipart envelope, then reject anything larger than the API allows.
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, utils.MaxAttachmentBytes+64<<10)

	fileHeader, err := c.FormFile("file")
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			WriteValidationError(c, fmt.Sprintf("file exceeds the %d MB limit", utils.MaxAttachmentBytes>>20))
			return
		}
		WriteValidationError(c, "file is required")
		return
	}
	if fileHeader.Size > utils.MaxAttachmentBytes {
		WriteValidationError(c, fmt.Sprintf("file exceeds the %d MB limit", utils.MaxAttachmentBytes>>20))
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		WriteValidationError(c, "file could not be read")
		return
	}
	defer file.Close()

	pdf, err := io.ReadAll(io.LimitReader(file, utils.MaxAttachmentBytes+1))
	if err != nil {
		WriteValidationError(c, "file could not be read")
		return
	}

	recordID := c.PostForm("RecordId")
	if recordID == "" {
		recordID = c.PostForm("recordId")
	}

	response, err := h.service.UploadFile(c.Request.Context(), recordID, pdf)
	if err != nil {
		WriteInternalError(c, err)
		return
	}

	WriteProxyResponse(c, response)
}

func (h *attachmentHandler) View(c *gin.Context) {
	query := dtos.ViewAttachmentQuery{
		RecordId: utils.GetCaseInsensitive(c.Request.URL.Query(), "RecordId"),
	}

	response, err := h.service.View(c.Request.Context(), query)
	if err != nil {
		WriteInternalError(c, err)
		return
	}

	WriteProxyResponse(c, response)
}

func (h *attachmentHandler) Delete(c *gin.Context) {
	query := dtos.DeleteAttachmentQuery{
		RecordIds: utils.GetCaseInsensitive(c.Request.URL.Query(), "RecordIds"),
	}

	response, err := h.service.Delete(c.Request.Context(), query)
	if err != nil {
		WriteInternalError(c, err)
		return
	}

	WriteProxyResponse(c, response)
}
