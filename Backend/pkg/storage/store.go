// Package storage stores profile photos and resumes.
//
// Production uses Cloudflare R2. The browser uploads directly with a presigned
// PUT so file bytes never pass through the API. Development without R2
// credentials uses local disk with the same presign/complete contract.
package storage

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/google/uuid"
)

const (
	KindAvatar = "avatar"
	KindResume = "resume"
)

var (
	ErrNotConfigured = errors.New("file storage is not configured")
	ErrTooLarge      = errors.New("file is too large")
	ErrBadType       = errors.New("unsupported file type")
	ErrBadKey        = errors.New("invalid upload")
	ErrNotFound      = errors.New("upload not found, try again")
	ErrMismatch      = errors.New("uploaded file does not match the expected type")
)

// Store is the upload contract used by the profile module.
// Confirm returns the value to persist: a public CDN URL for avatars, an object
// key for resumes. PresignGet turns a stored resume into a short-lived URL.
type Store interface {
	PresignPut(ctx context.Context, kind string, userID uint64, contentType string, size int64) (UploadIntent, error)
	Confirm(ctx context.Context, kind string, userID uint64, key string) (stored string, err error)
	DeleteStored(ctx context.Context, kind string, stored string) error
	PresignGet(ctx context.Context, stored string) (string, error)
}

// UploadIntent is what the browser needs to PUT the file itself.
type UploadIntent struct {
	Key       string            `json:"key"`
	UploadURL string            `json:"upload_url"`
	Headers   map[string]string `json:"headers"`
}

var objectKey = regexp.MustCompile(`^(avatars|resumes)/([1-9][0-9]*)/([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12})\.(jpg|png|webp|pdf)$`)

func folder(kind string) (string, error) {
	switch kind {
	case KindAvatar:
		return "avatars", nil
	case KindResume:
		return "resumes", nil
	default:
		return "", ErrBadType
	}
}

func canonicalType(ct string) string {
	ct = strings.ToLower(strings.TrimSpace(ct))
	if i := strings.Index(ct, ";"); i >= 0 {
		ct = strings.TrimSpace(ct[:i])
	}
	return ct
}

func extFor(kind, contentType string) (string, error) {
	switch kind {
	case KindAvatar:
		switch canonicalType(contentType) {
		case "image/jpeg":
			return ".jpg", nil
		case "image/png":
			return ".png", nil
		case "image/webp":
			return ".webp", nil
		default:
			return "", ErrBadType
		}
	case KindResume:
		if canonicalType(contentType) == "application/pdf" {
			return ".pdf", nil
		}
		return "", ErrBadType
	default:
		return "", ErrBadType
	}
}

func typeForExt(ext string) string {
	switch ext {
	case ".jpg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".webp":
		return "image/webp"
	case ".pdf":
		return "application/pdf"
	default:
		return ""
	}
}

func newObjectKey(kind string, userID uint64, contentType string) (string, error) {
	dir, err := folder(kind)
	if err != nil {
		return "", err
	}
	ext, err := extFor(kind, contentType)
	if err != nil {
		return "", err
	}
	if userID == 0 {
		return "", ErrBadKey
	}
	return fmt.Sprintf("%s/%d/%s%s", dir, userID, uuid.NewString(), ext), nil
}

// ValidateKey checks the object key shape. userID 0 skips the owner check
// (used when opening another person's resume).
func ValidateKey(kind string, userID uint64, key string) error {
	dir, err := folder(kind)
	if err != nil {
		return err
	}
	m := objectKey.FindStringSubmatch(key)
	if m == nil || m[1] != dir {
		return ErrBadKey
	}
	if userID != 0 && m[2] != strconv.FormatUint(userID, 10) {
		return ErrBadKey
	}
	want := typeForExt("." + m[4])
	if kind == KindResume && want != "application/pdf" {
		return ErrBadKey
	}
	if kind == KindAvatar && want == "application/pdf" {
		return ErrBadKey
	}
	return nil
}

func extOfKey(key string) string {
	m := objectKey.FindStringSubmatch(key)
	if m == nil {
		return ""
	}
	return "." + m[4]
}

// CardResume splits a stored resume into a legacy public URL (if the value is
// already a URL) and whether a resume exists. Object keys are not returned.
func CardResume(stored string) (legacyURL string, has bool) {
	stored = strings.TrimSpace(stored)
	if stored == "" {
		return "", false
	}
	if strings.HasPrefix(stored, "http://") || strings.HasPrefix(stored, "https://") {
		return stored, true
	}
	return "", true
}

func isHTTPURL(s string) bool {
	return strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://")
}
