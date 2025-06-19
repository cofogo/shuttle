package s3shuttle

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type uploaderAPI interface {
	Upload(ctx context.Context, input *s3.PutObjectInput, opts ...func(*manager.Uploader)) (*manager.UploadOutput, error)
}

// Uploader implements push.ObjectUploader[UploadInput]
type Uploader struct {
	Bucket    string
	uploader  uploaderAPI
	logger    *log.Logger
	semaphore chan struct{}
}

// NewUploader constructs an *Uploader from the public Config.
func NewUploader(ctx context.Context, cfg Config) (*Uploader, error) {
	awsCfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(cfg.Region))
	if err != nil {
		return nil, fmt.Errorf("failed to load AWS config: %w", err)
	}

	concurrency := cfg.MaxConcurrentUploads
	if concurrency <= 0 {
		concurrency = 10
	}
	sem := make(chan struct{}, concurrency)

	client := s3.NewFromConfig(awsCfg)
	mgr := manager.NewUploader(client)

	return &Uploader{
		Bucket:    cfg.Bucket,
		uploader:  mgr,
		semaphore: sem,
		logger:    log.New(os.Stdout, "[S3Uploader] ", log.LstdFlags),
	}, nil
}
