package domain

// PresignRequest carries parameters for upload URL generation.
type PresignRequest struct {
	FileName string
	FileType string
	FileSize float64
	Purpose  string
}

// PresignData is response payload for presign endpoint.
type PresignData struct {
	UploadURL        string            `json:"upload_url"`
	FileURL          string            `json:"file_url"`
	Method           string            `json:"method"`
	ExpiresInSeconds int               `json:"expires_in_seconds"`
	Headers          map[string]string `json:"headers"`
}

// Signer generates presigned data for file upload.
type Signer interface {
	Presign(request PresignRequest) (PresignData, error)
}
