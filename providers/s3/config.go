package s3shuttle

// Config holds the public configuration for an S3 uploader.
type Config struct {
	Bucket               string
	Region               string
	MaxConcurrentUploads int // if ≤0, a sensible default will be used
}

type UploadInput struct {
	FilePath string
	S3Key    string
}
