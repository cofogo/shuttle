package s3shuttle

import (
	"bytes"
	"context"
	"io"
	"log"
	"os"
	"path/filepath"
	"testing"

	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// mockUploader simulates an S3 uploader
type mockUploader struct {
	uploadedKey string
	body        []byte
}

func (m *mockUploader) Upload(_ context.Context, input *s3.PutObjectInput, _ ...func(*manager.Uploader)) (*manager.UploadOutput, error) {
	m.uploadedKey = *input.Key
	buf := new(bytes.Buffer)
	_, _ = io.Copy(buf, input.Body)
	m.body = buf.Bytes()
	return &manager.UploadOutput{}, nil
}

func TestUploader_ProcessResource_FallbackKey(t *testing.T) {
	// --- 1. Create a temp file to simulate a file upload
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "example.txt")
	content := []byte("test content")
	err := os.WriteFile(filePath, content, 0644)
	if err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}

	// --- 2. Create mock uploader
	mock := &mockUploader{}
	uploader := &Uploader{
		Bucket:    "my-bucket",
		uploader:  mock,
		semaphore: make(chan struct{}, 1),
		logger:    testLogger(),
	}

	// --- 3. Prepare input with missing S3Key (should fallback to filename)
	resource := UploadInput{
		FilePath: filePath,
		S3Key:    "", // force fallback
	}

	// --- 4. Execute
	err = uploader.ProcessResource(context.Background(), resource)
	if err != nil {
		t.Errorf("expected no error, got: %v", err)
	}

	// --- 5. Validate fallback worked
	expectedKey := "example.txt"
	if mock.uploadedKey != expectedKey {
		t.Errorf("expected key %q, got %q", expectedKey, mock.uploadedKey)
	}

	if string(mock.body) != string(content) {
		t.Errorf("uploaded content mismatch")
	}
}

func testLogger() *log.Logger {
	return log.New(io.Discard, "", 0)
}
