package objectstorage

import (
	"context"
	"fmt"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// Storage wraps the S3/MinIO object store (attendance photos, LMS attachments).
// API operations use the internal client; presigned URLs use the public client
// when one is configured so browsers/devices can reach them.
type Storage struct {
	client   *minio.Client
	presign  *minio.Client
	bucket   string
}

func OpenStorage(ctx context.Context, endpoint, accessKey, secretKey, bucket string, useSSL bool) (*Storage, error) {
	return OpenStorageWithPublic(ctx, endpoint, accessKey, secretKey, bucket, useSSL, "", false)
}

// OpenStorageWithPublic builds the storage wrapper. When publicEndpoint is
// non-empty, presigned URLs are minted against that host (e.g. a domain the
// gateway proxies to MinIO), while data operations stay on the internal endpoint.
func OpenStorageWithPublic(ctx context.Context, endpoint, accessKey, secretKey, bucket string, useSSL bool, publicEndpoint string, publicSSL bool) (*Storage, error) {
	client, err := newMinioClient(endpoint, accessKey, secretKey, useSSL)
	if err != nil {
		return nil, err
	}
	presign := client
	if publicEndpoint != "" {
		presign, err = newMinioClient(publicEndpoint, accessKey, secretKey, publicSSL)
		if err != nil {
			return nil, err
		}
	}

	pingCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if _, err := client.ListBuckets(pingCtx); err != nil {
		return nil, fmt.Errorf("connect to object storage: %w", err)
	}

	return &Storage{client: client, presign: presign, bucket: bucket}, nil
}

func newMinioClient(endpoint, accessKey, secretKey string, useSSL bool) (*minio.Client, error) {
	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("create storage client: %w", err)
	}
	return client, nil
}

// EnsureBucket creates the working bucket when missing (private by default).
func (s *Storage) EnsureBucket(ctx context.Context) error {
	exists, err := s.client.BucketExists(ctx, s.bucket)
	if err != nil {
		return fmt.Errorf("check bucket: %w", err)
	}
	if exists {
		return nil
	}
	if err := s.client.MakeBucket(ctx, s.bucket, minio.MakeBucketOptions{}); err != nil {
		return fmt.Errorf("create bucket: %w", err)
	}
	return nil
}

// PresignPutURL issues a short-lived upload URL bound to one object key.
func (s *Storage) PresignPutURL(ctx context.Context, key string, ttl time.Duration) (string, error) {
	url, err := s.presign.PresignedPutObject(ctx, s.bucket, key, ttl)
	if err != nil {
		return "", fmt.Errorf("presign upload: %w", err)
	}
	return url.String(), nil
}

// PresignGetURL issues a short-lived download URL bound to one object key.
func (s *Storage) PresignGetURL(ctx context.Context, key string, ttl time.Duration) (string, error) {
	url, err := s.presign.PresignedGetObject(ctx, s.bucket, key, ttl, nil)
	if err != nil {
		return "", fmt.Errorf("presign download: %w", err)
	}
	return url.String(), nil
}

// Remove deletes one object; missing objects are treated as success.
func (s *Storage) Remove(ctx context.Context, key string) error {
	err := s.client.RemoveObject(ctx, s.bucket, key, minio.RemoveObjectOptions{})
	if err != nil {
		resp := minio.ToErrorResponse(err)
		if resp.Code == "NoSuchKey" {
			return nil
		}
		return fmt.Errorf("remove object: %w", err)
	}
	return nil
}

// Exists reports whether the object key is stored.
func (s *Storage) Exists(ctx context.Context, key string) (bool, error) {
	_, err := s.client.StatObject(ctx, s.bucket, key, minio.StatObjectOptions{})
	if err != nil {
		resp := minio.ToErrorResponse(err)
		if resp.Code == "NoSuchKey" {
			return false, nil
		}
		return false, fmt.Errorf("stat object: %w", err)
	}
	return true, nil
}
