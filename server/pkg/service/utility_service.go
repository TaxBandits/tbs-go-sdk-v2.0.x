package service

import (
	"context"
	"crypto/rsa"
	"net/http"
	"strings"

	"github.com/TaxBandits/tbs-go-sdk-v2.0.x/server/pkg/config"
	"github.com/TaxBandits/tbs-go-sdk-v2.0.x/server/pkg/dtos"
	"github.com/TaxBandits/tbs-go-sdk-v2.0.x/server/pkg/helper/http"
	"github.com/TaxBandits/tbs-go-sdk-v2.0.x/server/pkg/helper/tincrypto"
	"github.com/TaxBandits/tbs-go-sdk-v2.0.x/server/pkg/utils"
)

// UtilityService proxies TaxBandits /utility operations on the public API. Today that is TIN tokenization.
type UtilityService interface {
	// TinTokenization forwards TINs the caller already encrypted.
	TinTokenization(ctx context.Context, request dtos.TinTokenizationRequest) (*dtos.ProxyResult, error)
	// TinTokenizePlain encrypts plain TINs with the configured public key, then tokenizes them.
	TinTokenizePlain(ctx context.Context, request dtos.TinTokenizePlainRequest) (*dtos.ProxyResult, error)
}

type utilityService struct {
	authService  AuthService
	client       *http.Client
	baseURL      string
	publicKey    *rsa.PublicKey
	publicKeyErr error
	keyID        string
}

// NewUtilityService builds a UtilityService for the public API at apiCfg. A missing or invalid
// TIN public key does not stop the server; TinTokenizePlain reports it when called.
func NewUtilityService(authService AuthService, client *http.Client, apiCfg config.APIConfig, tinCfg config.TINConfig) UtilityService {
	if client == nil {
		client = httphelper.DefaultClient()
	}
	s := &utilityService{
		authService: authService,
		client:      client,
		baseURL:     strings.TrimRight(apiCfg.URL, "/"),
		keyID:       strings.TrimSpace(tinCfg.KeyID),
	}
	if strings.TrimSpace(tinCfg.PublicKeyPEM) == "" {
		s.publicKeyErr = tincrypto.ErrNoPublicKey
	} else {
		s.publicKey, s.publicKeyErr = tincrypto.ParsePublicKey(tinCfg.PublicKeyPEM)
	}
	return s
}

func (s *utilityService) TinTokenization(ctx context.Context, request dtos.TinTokenizationRequest) (*dtos.ProxyResult, error) {
	return s.proxy(ctx, http.MethodPost, utils.UtilityTinTokenizationEndpoint, request)
}

func (s *utilityService) TinTokenizePlain(ctx context.Context, request dtos.TinTokenizePlainRequest) (*dtos.ProxyResult, error) {
	if s.publicKeyErr != nil {
		return nil, &dtos.ValidationError{Message: s.publicKeyErr.Error() + " (set TIN_PUBLIC_KEY)"}
	}
	if len(request.TINDetails) == 0 {
		return nil, &dtos.ValidationError{Message: "TINDetails is required"}
	}

	session, err := tincrypto.NewSession(s.publicKey)
	if err != nil {
		return nil, err
	}

	encrypted := dtos.TinTokenizationRequest{
		KeyId:               s.keyID,
		EncryptedKey:        session.EncryptedKey,
		EncryptedTINDetails: make([]dtos.EncryptedTINDetail, 0, len(request.TINDetails)),
	}
	// Records with no TIN are still sent, empty, so the API reports them per SequenceId.
	for _, item := range request.TINDetails {
		detail := dtos.EncryptedTINDetail{SequenceId: item.SequenceId, TINType: strings.ToUpper(strings.TrimSpace(item.TINType))}
		if tin := strings.TrimSpace(item.TIN); tin != "" {
			if detail.EncryptedTIN, detail.Nonce, err = session.Seal(tin); err != nil {
				return nil, err
			}
		}
		encrypted.EncryptedTINDetails = append(encrypted.EncryptedTINDetails, detail)
	}

	return s.TinTokenization(ctx, encrypted)
}

func (s *utilityService) proxy(ctx context.Context, method, endpoint string, payload any) (*dtos.ProxyResult, error) {
	if s.baseURL == "" {
		return nil, &dtos.ValidationError{Message: "PUBLIC_API_URL is not configured"}
	}

	token, err := s.authService.GetJWT(ctx, "", nil, false)
	if err != nil {
		return nil, err
	}

	response, err := httphelper.CallWithRetry(ctx, s.client, func(ctx context.Context) (string, error) {
		return s.authService.GetJWT(ctx, "", nil, true)
	}, s.baseURL, method, endpoint, token, nil, payload)
	if err != nil {
		return nil, err
	}

	return &dtos.ProxyResult{StatusCode: response.StatusCode, Payload: response.Data}, nil
}
