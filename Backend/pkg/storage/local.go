// Package storage abstracts file storage for uploads (profile photos, resumes).
// The MVP ships a local-disk implementation; the interface maps 1:1 to a future
// GCS/S3 implementation that returns signed URLs.
package storage

import (
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

// Storage saves an uploaded file and returns a public URL for it.
type Storage interface {
	Save(ctx context.Context, folder string, fh *multipart.FileHeader, allowedExt []string, maxBytes int64) (url string, err error)
	Delete(ctx context.Context, url string) error
}

type Local struct {
	baseDir   string
	publicURL string // e.g. http://localhost:8080/uploads
}

// NewLocal ensures baseDir exists. publicURL is the URL prefix at which baseDir is served.
func NewLocal(baseDir, publicURL string) (*Local, error) {
	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		return nil, fmt.Errorf("create upload dir: %w", err)
	}
	return &Local{baseDir: baseDir, publicURL: strings.TrimRight(publicURL, "/")}, nil
}

func (l *Local) Save(_ context.Context, folder string, fh *multipart.FileHeader, allowedExt []string, maxBytes int64) (string, error) {
	if fh.Size > maxBytes {
		return "", fmt.Errorf("file too large (max %d bytes)", maxBytes)
	}
	ext := strings.ToLower(filepath.Ext(fh.Filename))
	if !contains(allowedExt, ext) {
		return "", fmt.Errorf("unsupported file type %q (allowed: %s)", ext, strings.Join(allowedExt, ", "))
	}
	dir := filepath.Join(l.baseDir, folder)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	name := uuid.NewString() + ext
	dst, err := os.Create(filepath.Join(dir, name))
	if err != nil {
		return "", err
	}
	defer dst.Close()

	src, err := fh.Open()
	if err != nil {
		return "", err
	}
	defer src.Close()
	if _, err := io.Copy(dst, io.LimitReader(src, maxBytes)); err != nil {
		return "", err
	}
	return l.publicURL + "/" + path.Join(folder, name), nil
}

func (l *Local) Delete(_ context.Context, url string) error {
	if url == "" || !strings.HasPrefix(url, l.publicURL+"/") {
		return nil
	}
	rel := strings.TrimPrefix(url, l.publicURL+"/")
	p := filepath.Join(l.baseDir, filepath.FromSlash(rel))
	if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// BaseDir is the directory that should be served statically.
func (l *Local) BaseDir() string { return l.baseDir }

func contains(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}
