package storage

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Local implements Store on disk for development. The browser still PUTs the
// bytes itself, to a short-lived HMAC URL on this API, so the frontend matches
// production.
type Local struct {
	baseDir   string
	publicURL string
	apiBase   string
	secret    string
	maxBytes  int64
}

func NewLocal(baseDir, publicURL, apiBase, secret string, maxBytes int64) (*Local, error) {
	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		return nil, fmt.Errorf("create upload dir: %w", err)
	}
	if secret == "" {
		return nil, fmt.Errorf("local storage requires a signing secret")
	}
	return &Local{
		baseDir:   baseDir,
		publicURL: strings.TrimRight(publicURL, "/"),
		apiBase:   strings.TrimRight(apiBase, "/"),
		secret:    secret,
		maxBytes:  maxBytes,
	}, nil
}

func (l *Local) BaseDir() string { return l.baseDir }

func (l *Local) PresignPut(_ context.Context, kind string, userID uint64, contentType string, size int64) (UploadIntent, error) {
	contentType = canonicalType(contentType)
	if size <= 0 || size > l.maxBytes {
		return UploadIntent{}, ErrTooLarge
	}
	key, err := newObjectKey(kind, userID, contentType)
	if err != nil {
		return UploadIntent{}, err
	}
	exp := time.Now().Add(10 * time.Minute).Unix()
	q := url.Values{}
	q.Set("key", key)
	q.Set("exp", strconv.FormatInt(exp, 10))
	q.Set("size", strconv.FormatInt(size, 10))
	q.Set("sig", l.sign(key, contentType, size, exp))
	return UploadIntent{
		Key:       key,
		UploadURL: l.apiBase + "/api/v1/media/upload?" + q.Encode(),
		Headers:   map[string]string{"Content-Type": contentType},
	}, nil
}

func (l *Local) Confirm(_ context.Context, kind string, userID uint64, key string) (string, error) {
	if err := ValidateKey(kind, userID, key); err != nil {
		return "", err
	}
	path, err := l.safePath(key)
	if err != nil {
		return "", err
	}
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", ErrNotFound
		}
		return "", err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return "", err
	}
	if info.Size() <= 0 || info.Size() > l.maxBytes {
		_ = os.Remove(path)
		return "", ErrTooLarge
	}
	header := make([]byte, 16)
	n, err := io.ReadFull(f, header)
	if err != nil && err != io.ErrUnexpectedEOF && err != io.EOF {
		return "", err
	}
	want := typeForExt(extOfKey(key))
	if !sniffMatches(want, header[:n]) {
		_ = os.Remove(path)
		return "", ErrMismatch
	}
	if kind == KindAvatar {
		return l.publicURL + "/" + key, nil
	}
	return key, nil
}

func (l *Local) DeleteStored(_ context.Context, kind, stored string) error {
	key, ok := l.keyFromStored(kind, stored)
	if !ok {
		return nil
	}
	path, err := l.safePath(key)
	if err != nil {
		return nil
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func (l *Local) PresignGet(_ context.Context, stored string) (string, error) {
	if stored == "" {
		return "", ErrNotFound
	}
	if isHTTPURL(stored) {
		return stored, nil
	}
	if err := ValidateKey(KindResume, 0, stored); err != nil {
		return "", err
	}
	return l.publicURL + "/" + stored, nil
}

// UploadHandler accepts the raw PUT issued from the presigned local URL.
func (l *Local) UploadHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		q := r.URL.Query()
		key := q.Get("key")
		exp, errExp := strconv.ParseInt(q.Get("exp"), 10, 64)
		size, errSize := strconv.ParseInt(q.Get("size"), 10, 64)
		if errExp != nil || errSize != nil || key == "" || time.Now().Unix() > exp {
			http.Error(w, "expired upload", http.StatusForbidden)
			return
		}
		ct := canonicalType(r.Header.Get("Content-Type"))
		if !hmacEqual(q.Get("sig"), l.sign(key, ct, size, exp)) {
			http.Error(w, "invalid upload", http.StatusForbidden)
			return
		}
		kind := KindResume
		if strings.HasPrefix(key, "avatars/") {
			kind = KindAvatar
		}
		if err := ValidateKey(kind, 0, key); err != nil || size <= 0 || size > l.maxBytes {
			http.Error(w, "invalid upload", http.StatusBadRequest)
			return
		}
		body, err := io.ReadAll(io.LimitReader(r.Body, size+1))
		if err != nil || int64(len(body)) != size {
			http.Error(w, "invalid upload", http.StatusBadRequest)
			return
		}
		path, err := l.safePath(key)
		if err != nil {
			http.Error(w, "invalid upload", http.StatusBadRequest)
			return
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			http.Error(w, "upload failed", http.StatusInternalServerError)
			return
		}
		if err := os.WriteFile(path, body, 0o644); err != nil {
			http.Error(w, "upload failed", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
}

func (l *Local) sign(key, contentType string, size, exp int64) string {
	mac := hmac.New(sha256.New, []byte(l.secret))
	fmt.Fprintf(mac, "%s\n%s\n%d\n%d", key, contentType, size, exp)
	return hex.EncodeToString(mac.Sum(nil))
}

func (l *Local) keyFromStored(kind, stored string) (string, bool) {
	if stored == "" {
		return "", false
	}
	if isHTTPURL(stored) {
		prefix := l.publicURL + "/"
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

func (l *Local) safePath(key string) (string, error) {
	if err := ValidateKey(KindAvatar, 0, key); err != nil {
		if err := ValidateKey(KindResume, 0, key); err != nil {
			return "", ErrBadKey
		}
	}
	full := filepath.Join(l.baseDir, filepath.FromSlash(key))
	rel, err := filepath.Rel(l.baseDir, full)
	if err != nil || strings.HasPrefix(rel, "..") || filepath.IsAbs(rel) {
		return "", ErrBadKey
	}
	return full, nil
}

func hmacEqual(got, want string) bool {
	a, err1 := hex.DecodeString(got)
	b, err2 := hex.DecodeString(want)
	if err1 != nil || err2 != nil {
		return false
	}
	return hmac.Equal(a, b)
}
