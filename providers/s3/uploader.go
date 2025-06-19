package s3shuttle

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/cofogo/cofogo-cli/internal/shuttle/internal/push"
)

// UploadInput is the specific, type-safe data structure that the Uploader expects.
// The generic Pusher will ensure this type is provided at compile time.
type UploadInput struct {
	FilePath string
	S3Key    string
}

// ProcessResource now has a generic signature.
// It accepts a resource that is guaranteed by the compiler to contain an UploadInput.
func (u *Uploader) ProcessResource(ctx context.Context, resource push.Resource[UploadInput]) error {
	u.semaphore <- struct{}{}
	defer func() { <-u.semaphore }()

	// No type assertion is needed! The `resource.Data` is already the correct type.
	input := resource.Data

	f, err := os.Open(input.FilePath)
	if err != nil {
		return fmt.Errorf("failed to open file %s: %w", input.FilePath, err)
	}
	defer f.Close()

	key := input.S3Key
	if key == "" {
		// Fallback to the base filename if S3Key is not provided.
		key = filepath.Base(input.FilePath)
	}

	u.logger.Printf("Uploading %s to s3://%s/%s", input.FilePath, u.Bucket, key)
	_, err = u.uploader.Upload(ctx, &s3.PutObjectInput{
		Bucket: &u.Bucket,
		Key:    &key,
		Body:   f,
	})
	if err != nil {
		u.logger.Printf("ERROR failed to upload %s: %v", input.FilePath, err)
		return fmt.Errorf("s3 upload failed for key %s: %w", key, err)
	}

	return nil
}
