package storage

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/smithy-go/middleware"
)

// Storage uploads objects to an S3-compatible backend (Neon Object Storage)
// and returns a publicly reachable URL for each object.
type Storage interface {
	Configured() bool
	Upload(ctx context.Context, key, contentType string, body io.Reader) (string, error)
}

// S3Storage is the production implementation backed by aws-sdk-go-v2.
type S3Storage struct {
	client           *s3.Client
	bucket           string
	endpoint         string
	region           string
	imageKitEndpoint string
}

// ConfigFromEnv reads storage settings from the environment. It prefers the
// NEON_STORAGE_* names (so real AWS credentials are not clobbered) and
// falls back to the standard AWS_* names written by `neon deploy`.
func ConfigFromEnv() (endpoint, region, bucket, accessKey, secretKey, imageKitEndpoint string) {
	endpoint = firstEnv("NEON_STORAGE_ENDPOINT", "AWS_ENDPOINT_URL_S3")
	region = firstEnv("NEON_STORAGE_REGION", "AWS_REGION")
	bucket = os.Getenv("NEON_STORAGE_BUCKET")
	accessKey = firstEnv("NEON_STORAGE_ACCESS_KEY_ID", "AWS_ACCESS_KEY_ID")
	secretKey = firstEnv("NEON_STORAGE_SECRET_ACCESS_KEY", "AWS_SECRET_ACCESS_KEY")
	imageKitEndpoint = strings.TrimSuffix(os.Getenv("IMAGEKIT_URL_ENDPOINT"), "/")
	return
}

func firstEnv(keys ...string) string {
	for _, k := range keys {
		if v := strings.TrimSpace(os.Getenv(k)); v != "" {
			return v
		}
	}
	return ""
}

// NewFromEnv builds a Storage from environment variables. It returns nil
// when the backend is not configured so callers can degrade gracefully.
func NewFromEnv() Storage {
	endpoint, region, bucket, accessKey, secretKey, imageKitEndpoint := ConfigFromEnv()
	if endpoint == "" || region == "" || bucket == "" || accessKey == "" || secretKey == "" {
		return nil
	}
	client := s3.New(s3.Options{
		Region:                       region,
		BaseEndpoint:                 aws.String(endpoint),
		Credentials:                  credentials.NewStaticCredentialsProvider(accessKey, secretKey, ""),
		UsePathStyle:                 true,
		RequestChecksumCalculation:   aws.RequestChecksumCalculationWhenRequired,
		ResponseChecksumValidation:   aws.ResponseChecksumValidationWhenRequired,
		ContinueHeaderThresholdBytes: -1,
		APIOptions: []func(*middleware.Stack) error{
			v4.SwapComputePayloadSHA256ForUnsignedPayloadMiddleware,
		},
	})
	return &S3Storage{
		client:           client,
		bucket:           bucket,
		endpoint:         strings.TrimSuffix(endpoint, "/"),
		region:           region,
		imageKitEndpoint: imageKitEndpoint,
	}
}

func (s *S3Storage) Configured() bool { return s != nil && s.client != nil }

func (s *S3Storage) Upload(ctx context.Context, key, contentType string, body io.Reader) (string, error) {
	if !s.Configured() {
		return "", fmt.Errorf("storage not configured")
	}
	_, err := s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(s.bucket),
		Key:         aws.String(key),
		Body:        body,
		ContentType: aws.String(contentType),
	})
	if err != nil {
		return "", err
	}
	if s.imageKitEndpoint != "" {
		return s.imageKitEndpoint + "/" + key, nil
	}
	return fmt.Sprintf("%s/%s/%s", s.endpoint, s.bucket, key), nil
}

// SafeExt returns a lowercased extension (with leading dot) for an allowed
// image content type, or "" when the type is not allowed.
func SafeExt(contentType string) string {
	ct := strings.ToLower(strings.TrimSpace(contentType))
	switch ct {
	case "image/jpeg", "image/jpg":
		return ".jpg"
	case "image/png":
		return ".png"
	case "image/webp":
		return ".webp"
	case "image/gif":
		return ".gif"
	}
	return ""
}
