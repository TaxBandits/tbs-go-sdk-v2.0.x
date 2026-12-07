package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/TaxBandits/tbs-go-sdk-v2.0.x/server/pkg/config"
	"github.com/TaxBandits/tbs-go-sdk-v2.0.x/server/pkg/dtos"
	"github.com/TaxBandits/tbs-go-sdk-v2.0.x/server/pkg/helper/http"
	"github.com/TaxBandits/tbs-go-sdk-v2.0.x/server/pkg/utils"
)

// AttachmentService proxies summary-attachment operations (upload, view, delete) to the
// TaxBandits public API.
type AttachmentService interface {
	Upload(ctx context.Context, request dtos.UploadAttachmentRequest) (*dtos.ProxyResult, error)
	// UploadFile base64-encodes one PDF and uploads it as the attachment for recordID.
	UploadFile(ctx context.Context, recordID string, pdf []byte) (*dtos.ProxyResult, error)
	View(ctx context.Context, query dtos.ViewAttachmentQuery) (*dtos.ProxyResult, error)
	Delete(ctx context.Context, query dtos.DeleteAttachmentQuery) (*dtos.ProxyResult, error)
}

type attachmentService struct {
	authService AuthService
	client      *http.Client
	baseURL     string
}

// NewAttachmentService builds an AttachmentService that authenticates via authService and calls
// the TaxBandits API described by cfg. A nil client defaults to httphelper.DefaultClient().
func NewAttachmentService(authService AuthService, client *http.Client, cfg config.APIConfig) AttachmentService {
	if client == nil {
		client = httphelper.DefaultClient()
	}
	return &attachmentService{
		authService: authService,
		client:      client,
		baseURL:     strings.TrimRight(cfg.URL, "/"),
	}
}

func (s *attachmentService) Upload(ctx context.Context, request dtos.UploadAttachmentRequest) (*dtos.ProxyResult, error) {
	return s.proxy(ctx, http.MethodPost, utils.AttachmentUploadEndpoint, nil, request)
}

func (s *attachmentService) UploadFile(ctx context.Context, recordID string, pdf []byte) (*dtos.ProxyResult, error) {
	recordID = strings.TrimSpace(recordID)
	if recordID == "" {
		return nil, &dtos.ValidationError{Message: "RecordId is required"}
	}
	if len(pdf) == 0 {
		return nil, &dtos.ValidationError{Message: "file is required"}
	}
	if len(pdf) > utils.MaxAttachmentBytes {
		return nil, &dtos.ValidationError{Message: fmt.Sprintf("file exceeds the %d MB limit", utils.MaxAttachmentBytes>>20)}
	}
	if !bytes.HasPrefix(pdf, []byte("%PDF-")) {
		return nil, &dtos.ValidationError{Message: "file must be a PDF"}
	}

	encoded := base64.StdEncoding.EncodeToString(pdf)
	return s.Upload(ctx, dtos.UploadAttachmentRequest{
		SummaryAttachment: []dtos.SummaryAttachment{{RecordId: recordID, PDFByte: &encoded}},
	})
}

func (s *attachmentService) View(ctx context.Context, query dtos.ViewAttachmentQuery) (*dtos.ProxyResult, error) {
	params := url.Values{}
	addIfNotEmpty(params, "RecordId", query.RecordId)
	return s.proxy(ctx, http.MethodGet, utils.AttachmentViewEndpoint, params, nil)
}

func (s *attachmentService) Delete(ctx context.Context, query dtos.DeleteAttachmentQuery) (*dtos.ProxyResult, error) {
	params := url.Values{}
	addIfNotEmpty(params, "RecordIds", query.RecordIds)
	return s.proxy(ctx, http.MethodDelete, utils.AttachmentDeleteEndpoint, params, nil)
}

func (s *attachmentService) proxy(ctx context.Context, method, endpoint string, params url.Values, payload any) (*dtos.ProxyResult, error) {
	token, err := s.authService.GetJWT(ctx, "", nil, false)
	if err != nil {
		return nil, err
	}

	response, err := httphelper.CallWithRetry(ctx, s.client, func(ctx context.Context) (string, error) {
		return s.authService.GetJWT(ctx, "", nil, true)
	}, s.baseURL, method, endpoint, token, params, payload)
	if err != nil {
		return nil, err
	}

	return &dtos.ProxyResult{StatusCode: response.StatusCode, Payload: response.Data}, nil
}
