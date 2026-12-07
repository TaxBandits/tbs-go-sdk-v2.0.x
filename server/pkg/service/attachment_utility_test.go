package service

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"net/http"
	"testing"

	"github.com/TaxBandits/tbs-go-sdk-v2.0.x/server/pkg/config"
	"github.com/TaxBandits/tbs-go-sdk-v2.0.x/server/pkg/dtos"
	"github.com/TaxBandits/tbs-go-sdk-v2.0.x/server/pkg/utils"
)

func TestAttachmentUploadFileSendsBase64(t *testing.T) {
	srv, got := newServer(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`{}`)) })
	svc := NewAttachmentService(&stubAuth{token: "tok"}, srv.Client(), config.APIConfig{URL: srv.URL})

	pdf := []byte("%PDF-1.4 test")
	if _, err := svc.UploadFile(context.Background(), " rec-1 ", pdf); err != nil {
		t.Fatal(err)
	}
	if got.method != http.MethodPost || got.path != utils.AttachmentUploadEndpoint {
		t.Fatalf("sent %s %s", got.method, got.path)
	}
	var body dtos.UploadAttachmentRequest
	if err := json.Unmarshal([]byte(got.body), &body); err != nil {
		t.Fatal(err)
	}
	item := body.SummaryAttachment[0]
	if item.RecordId != "rec-1" || item.PDFByte == nil || *item.PDFByte != base64.StdEncoding.EncodeToString(pdf) || item.FilePath != nil {
		t.Fatalf("body %s", got.body)
	}
}

func TestAttachmentUploadFileRejectsBadInput(t *testing.T) {
	svc := NewAttachmentService(&stubAuth{token: "tok"}, nil, config.APIConfig{URL: "http://unused"})
	cases := map[string]struct {
		record string
		pdf    []byte
	}{
		"no record": {"", []byte("%PDF-")},
		"empty":     {"r", nil},
		"not pdf":   {"r", []byte("hello")},
		"too large": {"r", append([]byte("%PDF-"), make([]byte, utils.MaxAttachmentBytes)...)},
	}
	for name, tc := range cases {
		_, err := svc.UploadFile(context.Background(), tc.record, tc.pdf)
		var verr *dtos.ValidationError
		if !errors.As(err, &verr) {
			t.Errorf("%s: got %v", name, err)
		}
	}
}

func TestTinTokenizePlainEncryptsForUtilityAPI(t *testing.T) {
	priv, _ := rsa.GenerateKey(rand.Reader, 2048)
	der, _ := x509.MarshalPKIXPublicKey(&priv.PublicKey)
	pemKey := string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}))

	srv, got := newServer(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`{}`)) })
	svc := NewUtilityService(&stubAuth{token: "tok"}, srv.Client(), config.APIConfig{URL: srv.URL}, config.TINConfig{PublicKeyPEM: pemKey, KeyID: "cfg-key"})

	_, err := svc.TinTokenizePlain(context.Background(), dtos.TinTokenizePlainRequest{
		TINDetails: []dtos.PlainTINDetail{{SequenceId: "1", TINType: "ssn", TIN: "123-45-6789"}, {SequenceId: "2", TINType: "EIN"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.path != utils.UtilityTinTokenizationEndpoint {
		t.Fatalf("path %s", got.path)
	}
	var body dtos.TinTokenizationRequest
	_ = json.Unmarshal([]byte(got.body), &body)
	if body.KeyId != "cfg-key" || body.EncryptedKey == "" || len(body.EncryptedTINDetails) != 2 {
		t.Fatalf("body %s", got.body)
	}
	first := body.EncryptedTINDetails[0]
	if first.TINType != "SSN" || first.EncryptedTIN == "" || first.Nonce == "" || first.EncryptedTIN == "123-45-6789" {
		t.Fatalf("first %+v", first)
	}
	if second := body.EncryptedTINDetails[1]; second.EncryptedTIN != "" || second.Nonce != "" {
		t.Fatalf("empty TIN should be sent empty, got %+v", second)
	}
}

func TestTinTokenizePlainWithoutKey(t *testing.T) {
	svc := NewUtilityService(&stubAuth{token: "tok"}, nil, config.APIConfig{URL: "http://unused"}, config.TINConfig{})
	_, err := svc.TinTokenizePlain(context.Background(), dtos.TinTokenizePlainRequest{TINDetails: []dtos.PlainTINDetail{{TIN: "1"}}})
	var verr *dtos.ValidationError
	if !errors.As(err, &verr) {
		t.Fatalf("got %v", err)
	}
}

func TestTinTokenizationNeedsUtilityURL(t *testing.T) {
	svc := NewUtilityService(&stubAuth{token: "tok"}, nil, config.APIConfig{}, config.TINConfig{})
	_, err := svc.TinTokenization(context.Background(), dtos.TinTokenizationRequest{})
	var verr *dtos.ValidationError
	if !errors.As(err, &verr) {
		t.Fatalf("got %v", err)
	}
}
