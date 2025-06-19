package s3shuttle

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// ProcessResource now has a generic signature.
// It accepts a resource that is guaranteed by the compiler to contain an UploadInput.
func (u *Uploader) ProcessResource(ctx context.Context, resource UploadInput) error {
	u.semaphore <- struct{}{}
	defer func() { <-u.semaphore }()

	// No type assertion is needed! The `resource.Data` is already the correct type.

	f, err := os.Open(resource.FilePath)
	if err != nil {
		return fmt.Errorf("failed to open file %s: %w", resource.FilePath, err)
	}
	defer f.Close()

	key := resource.S3Key
	if key == "" {
		// Fallback to the base filename if S3Key is not provided.
		key = filepath.Base(resource.FilePath)
	}

	u.logger.Printf("Uploading %s to s3://%s/%s", resource.FilePath, u.Bucket, key)
	_, err = u.uploader.Upload(ctx, &s3.PutObjectInput{
		Bucket: &u.Bucket,
		Key:    &key,
		Body:   f,
	})
	if err != nil {
		u.logger.Printf("ERROR failed to upload %s: %v", resource.FilePath, err)
		return fmt.Errorf("s3 upload failed for key %s: %w", key, err)
	}

	return nil
}
