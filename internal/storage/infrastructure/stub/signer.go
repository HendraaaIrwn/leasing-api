package stub

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/url"
	"path"
	"strings"

	"github.com/hendra/honda-api-v1/internal/storage/domain"
)

// Signer generates deterministic-like stub presigned URLs for MVP.
type Signer struct {
	baseUploadURL string
	baseFileURL   string
	expiresInSec  int
}

// NewSigner builds stub signer with default endpoint.
func NewSigner(baseUploadURL, baseFileURL string, expiresInSec int) *Signer {
	if strings.TrimSpace(baseUploadURL) == "" {
		baseUploadURL = "https://stub-storage.leasingbdg.id/upload"
	}
	if strings.TrimSpace(baseFileURL) == "" {
		baseFileURL = "https://cdn.leasingbdg.id"
	}
	if expiresInSec <= 0 {
		expiresInSec = 900
	}
	return &Signer{baseUploadURL: strings.TrimRight(baseUploadURL, "/"), baseFileURL: strings.TrimRight(baseFileURL, "/"), expiresInSec: expiresInSec}
}

// Presign generates fake pre-signed PUT URL + final file URL.
func (s *Signer) Presign(request domain.PresignRequest) (domain.PresignData, error) {
	uuid := randomHex(16)
	objectPath := fmt.Sprintf("%s/%s-%s", request.Purpose, uuid, sanitizeName(request.FileName))

	uploadURL := buildURL(s.baseUploadURL, objectPath, "signature=stub-signature&expires="+fmt.Sprintf("%d", s.expiresInSec))
	fileURL := buildURL(s.baseFileURL, objectPath, "")

	return domain.PresignData{
		UploadURL:        uploadURL,
		FileURL:          fileURL,
		Method:           "PUT",
		ExpiresInSeconds: s.expiresInSec,
		Headers: map[string]string{
			"Content-Type": mimeFromExt(request.FileType),
		},
	}, nil
}

func buildURL(base, objectPath, rawQuery string) string {
	baseURL, err := url.Parse(base)
	if err != nil {
		clean := strings.TrimRight(base, "/") + "/" + path.Clean(objectPath)
		if rawQuery == "" {
			return clean
		}
		return clean + "?" + rawQuery
	}

	baseURL.Path = path.Join(baseURL.Path, objectPath)
	baseURL.RawQuery = rawQuery
	return baseURL.String()
}

func sanitizeName(value string) string {
	replacer := strings.NewReplacer(" ", "-", "/", "-", "\\", "-", "..", "")
	clean := replacer.Replace(strings.TrimSpace(value))
	if clean == "" {
		return "file"
	}
	return clean
}

func mimeFromExt(fileType string) string {
	switch strings.ToLower(strings.TrimSpace(fileType)) {
	case "png":
		return "image/png"
	case "jpg", "jpeg":
		return "image/jpeg"
	case "pdf":
		return "application/pdf"
	case "doc":
		return "application/msword"
	case "docx":
		return "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	default:
		return "application/octet-stream"
	}
}

func randomHex(size int) string {
	buf := make([]byte, size)
	if _, err := rand.Read(buf); err != nil {
		return "stub"
	}
	return hex.EncodeToString(buf)
}
