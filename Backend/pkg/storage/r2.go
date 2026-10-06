package storage

import (
	"context"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// R2Options configures two Cloudflare R2 buckets. Avatars live in the public
// bucket behind a custom domain. Resumes live in a private bucket.
type R2Options struct {
	Endpoint      string
	AccessKey     string
	SecretKey     string
	PublicBucket  string
	PublicBaseURL string
	PrivateBucket string
}

// R2 stores objects in Cloudflare R2 using the S3 API.
type R2 struct {
	client        *s3.Client
	presign       *s3.PresignClient
	publicBucket  string
	privateBucket string
	publicBase    string
	maxBytes      int64
}

func NewR2(opts R2Options, maxBytes int64) (*R2, error) {
	endpoint := strings.TrimRight(strings.TrimSpace(opts.Endpoint), "/")
	publicBase := strings.TrimRight(strings.TrimSpace(opts.PublicBaseURL), "/")
	if endpoint == "" || opts.AccessKey == "" || opts.SecretKey == "" || opts.PublicBucket == "" || opts.PrivateBucket == "" || publicBase == "" {
		return nil, ErrNotConfigured
	}
	client := s3.New(s3.Options{
		Region:       "auto",
		BaseEndpoint: aws.String(endpoint),
		Credentials:  credentials.NewStaticCredentialsProvider(opts.AccessKey, opts.SecretKey, ""),
		UsePathStyle: true,
		// Default checksums add headers a browser PUT cannot send. R2 rejects those.
		RequestChecksumCalculation: aws.RequestChecksumCalculationWhenRequired,
		ResponseChecksumValidation: aws.ResponseChecksumValidationWhenRequired,
	})
	return &R2{
		client:        client,
		presign:       s3.NewPresignClient(client),
		publicBucket:  opts.PublicBucket,
		privateBucket: opts.PrivateBucket,
		publicBase:    publicBase,
		maxBytes:      maxBytes,
	}, nil
}

func (r *R2) bucket(kind string) (string, error) {
	switch kind {
	case KindAvatar:
		return r.publicBucket, nil
	case KindResume:
		return r.privateBucket, nil
	default:
		return "", ErrBadType
	}
}

func (r *R2) PresignPut(ctx context.Context, kind string, userID uint64, contentType string, size int64) (UploadIntent, error) {
	contentType = canonicalType(contentType)
	if size <= 0 || size > r.maxBytes {
		return UploadIntent{}, ErrTooLarge
	}
	key, err := newObjectKey(kind, userID, contentType)
	if err != nil {
		return UploadIntent{}, err
	}
	bucket, err := r.bucket(kind)
	if err != nil {
		return UploadIntent{}, err
	}
	input := &s3.PutObjectInput{
		Bucket:        aws.String(bucket),
		Key:           aws.String(key),
		ContentType:   aws.String(contentType),
		ContentLength: aws.Int64(size),
	}
	headers := map[string]string{"Content-Type": contentType}
	if kind == KindAvatar {
		cache := "public, max-age=31536000, immutable"
		input.CacheControl = aws.String(cache)
		headers["Cache-Control"] = cache
	}
	out, err := r.presign.PresignPutObject(ctx, input, s3.WithPresignExpires(10*time.Minute))
	if err != nil {
		return UploadIntent{}, err
	}
	return UploadIntent{Key: key, UploadURL: out.URL, Headers: headers}, nil
}

func (r *R2) Confirm(_ context.Context, kind string, userID uint64, key string) (string, error) {
	// The browser PUT is already signed for content type and length, so confirming
	// must not Head or Get the object. That second read is a Class B operation,
	// and the photo is read again when the page displays it.
	if err := ValidateKey(kind, userID, key); err != nil {
		return "", err
	}
	if kind == KindAvatar {
		return r.publicBase + "/" + key, nil
	}
	return key, nil
}

func (r *R2) DeleteStored(ctx context.Context, kind, stored string) error {
	key, ok := r.keyFromStored(kind, stored)
	if !ok {
		return nil
	}
	bucket, err := r.bucket(kind)
	if err != nil {
		return nil
	}
	return r.deleteKey(ctx, bucket, key)
}

func (r *R2) PresignGet(ctx context.Context, stored string) (string, error) {
	if stored == "" {
		return "", ErrNotFound
	}
	if isHTTPURL(stored) {
		return stored, nil
	}
	if err := ValidateKey(KindResume, 0, stored); err != nil {
		return "", err
	}
	out, err := r.presign.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket:                     aws.String(r.privateBucket),
		Key:                        aws.String(stored),
		ResponseContentType:        aws.String("application/pdf"),
		ResponseContentDisposition: aws.String(`inline; filename="resume.pdf"`),
	}, s3.WithPresignExpires(time.Minute))
	if err != nil {
		return "", err
	}
	return out.URL, nil
}

func (r *R2) deleteKey(ctx context.Context, bucket, key string) error {
	_, err := r.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	return err
}

func (r *R2) keyFromStored(kind, stored string) (string, bool) {
	if stored == "" {
		return "", false
	}
	if isHTTPURL(stored) {
		if kind != KindAvatar {
			return "", false
		}
		prefix := r.publicBase + "/"
		if !strings.HasPrefix(stored, prefix) {
			return "", false
		}
		stored = strings.TrimPrefix(stored, prefix)
	}
	if err := ValidateKey(kind, 0, stored); err != nil {
		return "", false
	}
	return stored, true
}
