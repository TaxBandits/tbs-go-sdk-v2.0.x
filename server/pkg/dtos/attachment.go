package dtos

// UploadAttachmentRequest is the body of POST /attachment/upload. Each item attaches one PDF to a
// form record, given either as base64 bytes (PDFByte) or as a URL the API downloads (FilePath).
type UploadAttachmentRequest struct {
	SummaryAttachment []SummaryAttachment `json:"SummaryAttachment"`
}

// SummaryAttachment attaches one PDF to the record RecordId. Send PDFByte or FilePath, not both.
type SummaryAttachment struct {
	RecordId string  `json:"RecordId"`
	PDFByte  *string `json:"PDFByte,omitempty"`
	FilePath *string `json:"FilePath,omitempty"`
}

// ViewAttachmentQuery holds the query parameters for GET /attachment/view.
type ViewAttachmentQuery struct {
	RecordId string
}

// DeleteAttachmentQuery holds the query parameters for DELETE /attachment/delete.
// RecordIds is a comma-separated list.
type DeleteAttachmentQuery struct {
	RecordIds string
}
