package application

import (
	"strings"
	"testing"

	"github.com/hendra/honda-api-v1/internal/storage/domain"
	"github.com/hendra/honda-api-v1/internal/storage/infrastructure/stub"
)

func TestService_PresignSuccess(t *testing.T) {
	svc := NewService(stub.NewSigner("", "", 900))
	data, err := svc.Presign(domain.PresignRequest{
		FileName: "ktp.jpg",
		FileType: "jpg",
		FileSize: 1024,
		Purpose:  "customer_document",
	})
	if err != nil {
		t.Fatalf("presign: %v", err)
	}
	if data.UploadURL == "" || data.FileURL == "" {
		t.Fatalf("missing urls")
	}
	if !strings.HasPrefix(data.UploadURL, "https://stub-storage.leasingbdg.id/upload/") {
		t.Fatalf("unexpected upload url: %s", data.UploadURL)
	}
	if !strings.Contains(data.UploadURL, "signature=stub-signature") {
		t.Fatalf("missing signature query: %s", data.UploadURL)
	}
	if data.Method != "PUT" {
		t.Fatalf("unexpected method: %s", data.Method)
	}
}

func TestService_PresignRejectExtensionMismatch(t *testing.T) {
	svc := NewService(stub.NewSigner("", "", 900))
	_, err := svc.Presign(domain.PresignRequest{
		FileName: "ktp.pdf",
		FileType: "jpg",
		FileSize: 1024,
		Purpose:  "customer_document",
	})
	if err == nil {
		t.Fatalf("expected validation error")
	}
}
