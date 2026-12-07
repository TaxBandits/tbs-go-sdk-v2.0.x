package service

import (
	"context"
	"net/http"
	"net/url"
	"strings"

	"github.com/TaxBandits/tbs-go-sdk-v2.0.x/server/pkg/config"
	"github.com/TaxBandits/tbs-go-sdk-v2.0.x/server/pkg/dtos"
	"github.com/TaxBandits/tbs-go-sdk-v2.0.x/server/pkg/helper/http"
	"github.com/TaxBandits/tbs-go-sdk-v2.0.x/server/pkg/utils"
)

// Form1099UtilityService proxies cross-form operations (list, status,
// draft/post-transmission PDF URLs, delete, transmit, status log) to the
// TaxBandits public API — shared by 1099 and W-2 forms alike.
type Form1099UtilityService interface {
	List(ctx context.Context, request dtos.List1099UtilityRequest) (*dtos.ProxyResult, error)
	Status(ctx context.Context, query dtos.Form1099UtilityStatusQuery) (*dtos.ProxyResult, error)
	RequestDraftPdfUrl(ctx context.Context, query dtos.RequestDraftPdfUrlQuery) (*dtos.ProxyResult, error)
	RequestPdfUrls(ctx context.Context, query dtos.RequestPdfUrlsQuery) (*dtos.ProxyResult, error)
	Delete(ctx context.Context, query dtos.Delete1099UtilityQuery) (*dtos.ProxyResult, error)
	Transmit(ctx context.Context, request dtos.TransmitRequest) (*dtos.ProxyResult, error)
	StatusLog(ctx context.Context, query dtos.StatusLogQuery) (*dtos.ProxyResult, error)
}

type form1099UtilityService struct {
	authService AuthService
	client      *http.Client
	baseURL     string
}

// NewForm1099UtilityService builds a Form1099UtilityService that
// authenticates via authService and calls the TaxBandits API described by
// cfg. A nil client defaults to a 30-second-timeout *http.Client.
func NewForm1099UtilityService(authService AuthService, client *http.Client, cfg config.APIConfig) Form1099UtilityService {
	if client == nil {
		client = httphelper.DefaultClient()
	}
	return &form1099UtilityService{
		authService: authService,
		client:      client,
		baseURL:     strings.TrimRight(cfg.URL, "/"),
	}
}

func (s *form1099UtilityService) List(ctx context.Context, request dtos.List1099UtilityRequest) (*dtos.ProxyResult, error) {
	payload := utils.MapJSON(request)
	delete(payload, "FederalStatus")
	if len(request.FederalStatus) > 0 {
		payload["Federal"] = dtos.ListFederalReq{Status: request.FederalStatus}
	}
	return s.proxy(ctx, http.MethodPost, utils.Form1099UtilityListEndpoint, nil, payload)
}

func (s *form1099UtilityService) Status(ctx context.Context, query dtos.Form1099UtilityStatusQuery) (*dtos.ProxyResult, error) {
	params := url.Values{}
	addIfNotEmpty(params, "SubmissionId", query.SubmissionId)
	addIfNotEmpty(params, "RecordIds", query.RecordIds)

	return s.proxy(ctx, http.MethodGet, utils.Form1099UtilityStatusEndpoint, params, nil)
}

func (s *form1099UtilityService) RequestDraftPdfUrl(ctx context.Context, query dtos.RequestDraftPdfUrlQuery) (*dtos.ProxyResult, error) {
	params := url.Values{}
	addIfNotEmpty(params, "RecordId", query.RecordId)

	return s.proxy(ctx, http.MethodGet, utils.Form1099UtilityRequestDraftPdfUrlEndpoint, params, nil)
}

func (s *form1099UtilityService) RequestPdfUrls(ctx context.Context, query dtos.RequestPdfUrlsQuery) (*dtos.ProxyResult, error) {
	params := url.Values{}
	addIfNotEmpty(params, "SubmissionId", query.SubmissionId)
	addIfNotEmpty(params, "RecordId", query.RecordId)

	return s.proxy(ctx, http.MethodGet, utils.Form1099UtilityRequestPdfUrlsEndpoint, params, nil)
}

func (s *form1099UtilityService) Delete(ctx context.Context, query dtos.Delete1099UtilityQuery) (*dtos.ProxyResult, error) {
	params := url.Values{}
	addIfNotEmpty(params, "SubmissionId", query.SubmissionId)
	addIfNotEmpty(params, "RecordIds", query.RecordIds)

	return s.proxy(ctx, http.MethodDelete, utils.Form1099UtilityDeleteEndpoint, params, nil)
}

// Transmit requests a token that permits Transmit: the API refuses Write and Read_Write tokens
// for this endpoint, and accepts only the Transmit and FullAccess scopes.
func (s *form1099UtilityService) Transmit(ctx context.Context, request dtos.TransmitRequest) (*dtos.ProxyResult, error) {
	return s.proxyWithScope(ctx, ScopeTransmit, http.MethodPost, utils.Form1099UtilityTransmitEndpoint, nil, utils.MapJSON(request))
}

func (s *form1099UtilityService) StatusLog(ctx context.Context, query dtos.StatusLogQuery) (*dtos.ProxyResult, error) {
	params := url.Values{}
	addIfNotEmpty(params, "RecordId", query.RecordId)

	return s.proxy(ctx, http.MethodGet, utils.Form1099UtilityStatusLogEndpoint, params, nil)
}

func (s *form1099UtilityService) proxy(ctx context.Context, method, endpoint string, params url.Values, payload any) (*dtos.ProxyResult, error) {
	return s.proxyWithScope(ctx, "", method, endpoint, params, payload)
}

// proxyWithScope calls the API with a token for scope; an empty scope uses the default token.
func (s *form1099UtilityService) proxyWithScope(ctx context.Context, scope, method, endpoint string, params url.Values, payload any) (*dtos.ProxyResult, error) {
	token, err := s.authService.GetJWT(ctx, scope, nil, false)
	if err != nil {
		return nil, err
	}

	response, err := s.callAPI(ctx, scope, method, endpoint, token, params, payload)
	if err != nil {
		return nil, err
	}

	return &dtos.ProxyResult{StatusCode: response.StatusCode, Payload: response.Data}, nil
}

func (s *form1099UtilityService) callAPI(ctx context.Context, scope, method, endpoint,
	token string,
	query url.Values,
	payload any,
) (*dtos.UpstreamResponse, error) {
	return httphelper.CallWithRetry(ctx, s.client, func(ctx context.Context) (string, error) {
		return s.authService.GetJWT(ctx, scope, nil, true)
	}, s.baseURL, method, endpoint, token, query, payload)
}
