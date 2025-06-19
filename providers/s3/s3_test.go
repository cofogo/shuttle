package s3shuttle

import (
	"bytes"
	"context"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// mockUploader simulates an S3 uploader with optional concurrency tracking
type mockUploader struct {
	uploadedKey   string
	body          []byte
	beforeUpload  func()
	afterUpload   func()
	failUpload    bool
	uploadCounter int32
}

func (m *mockUploader) Upload(_ context.Context, input *s3.PutObjectInput, _ ...func(*manager.Uploader)) (*manager.UploadOutput, error) {
	if m.beforeUpload != nil {
		m.beforeUpload()
	}

	if m.failUpload {
		return nil, io.ErrUnexpectedEOF
	}

	m.uploadedKey = *input.Key
	buf := new(bytes.Buffer)
	_, _ = io.Copy(buf, input.Body)
	m.body = buf.Bytes()
	atomic.AddInt32(&m.uploadCounter, 1)

	if m.afterUpload != nil {
		m.afterUpload()
	}

	time.Sleep(20 * time.Millisecond) // simulate upload time
	return &manager.UploadOutput{}, nil
}

func testLogger() *log.Logger {
	return log.New(io.Discard, "", 0)
}

func TestUploader_ProcessResource_FallbackKey(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "example.txt")
	content := []byte("test content")
	err := os.WriteFile(filePath, content, 0644)
	if err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}

	mock := &mockUploader{}
	uploader := &Uploader{
		Bucket:    "my-bucket",
		uploader:  mock,
		semaphore: make(chan struct{}, 1),
		logger:    testLogger(),
	}

	resource := UploadInput{
		FilePath: filePath,
		S3Key:    "", // fallback to filename
	}

	err = uploader.ProcessResource(context.Background(), resource)
	if err != nil {
		t.Errorf("expected no error, got: %v", err)
	}

	expectedKey := "example.txt"
	if mock.uploadedKey != expectedKey {
		t.Errorf("expected key %q, got %q", expectedKey, mock.uploadedKey)
	}
	if string(mock.body) != string(content) {
		t.Errorf("uploaded content mismatch")
	}
}

func TestUploader_ProcessResource_FileMissing(t *testing.T) {
	u := &Uploader{
		Bucket:    "my-bucket",
		semaphore: make(chan struct{}, 1),
		logger:    testLogger(),
		uploader:  &mockUploader{},
	}

	resource := UploadInput{
		FilePath: "/nonexistent/file.txt",
		S3Key:    "",
	}

	err := u.ProcessResource(context.Background(), resource)
	if err == nil || !strings.Contains(err.Error(), "failed to open file") {
		t.Fatalf("expected file open error, got: %v", err)
	}
}

func TestUploader_RespectsMaxConcurrency(t *testing.T) {
	const maxConcurrent = 3
	var maxSeen int32
	var current int32

	mock := &mockUploader{
		beforeUpload: func() {
			n := atomic.AddInt32(&current, 1)
			if n > atomic.LoadInt32(&maxSeen) {
				atomic.StoreInt32(&maxSeen, n)
			}
		},
		afterUpload: func() {
			atomic.AddInt32(&current, -1)
		},
	}

	u := &Uploader{
		Bucket:    "mock-bucket",
		uploader:  mock,
		semaphore: make(chan struct{}, maxConcurrent),
		logger:    testLogger(),
	}

	files := make([]string, 10)
	for i := range files {
		f, err := os.CreateTemp(t.TempDir(), "f*.txt")
		if err != nil {
			t.Fatal(err)
		}
		_, _ = f.WriteString("dummy content")
		f.Close()
		files[i] = f.Name()
	}

	var wg sync.WaitGroup
	for _, path := range files {
		wg.Add(1)
		go func(p string) {
			defer wg.Done()
			err := u.ProcessResource(context.Background(), UploadInput{
				FilePath: p,
				S3Key:    filepath.Base(p),
			})
			if err != nil {
				t.Errorf("upload failed: %v", err)
			}
		}(path)
	}

	wg.Wait()

	if maxSeen > maxConcurrent {
		t.Errorf("expected max %d concurrent uploads, saw %d", maxConcurrent, maxSeen)
	}
}
