package dtos

// TinTokenizationRequest is the Utility API body for POST /utility/tintokenization: TINs that
// were already encrypted on the caller's side. EncryptedKey is the AES key wrapped with the
// caller's RSA public key (RSA-OAEP, SHA-256), base64. Each EncryptedTIN is AES-GCM ciphertext
// (tag appended) and Nonce its 12-byte nonce, both base64.
type TinTokenizationRequest struct {
	KeyId               string               `json:"KeyId,omitempty"`
	EncryptedKey        string               `json:"EncryptedKey"`
	EncryptedTINDetails []EncryptedTINDetail `json:"EncryptedTINDetails"`
}

// EncryptedTINDetail is one encrypted TIN to tokenize.
type EncryptedTINDetail struct {
	SequenceId   string `json:"SequenceId"`
	TINType      string `json:"TINType"`
	EncryptedTIN string `json:"EncryptedTIN"`
	Nonce        string `json:"Nonce"`
}

// TinTokenizePlainRequest is the body of this server's POST /utility/tintokenize: plain TINs that
// the server encrypts with the configured TIN public key (and sends TIN_KEY_ID) before calling the API.
type TinTokenizePlainRequest struct {
	TINDetails []PlainTINDetail `json:"TINDetails"`
}

// PlainTINDetail is one plain TIN (dashes allowed) with its type: SSN, EIN, QI-EIN, WP-EIN, WT-EIN, NQI-EIN, ITIN or IRSN.
type PlainTINDetail struct {
	SequenceId string `json:"SequenceId"`
	TINType    string `json:"TINType"`
	TIN        string `json:"TIN"`
}
