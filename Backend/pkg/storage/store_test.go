package storage

import (
	"bytes"
	"strings"
	"testing"
)

func TestPresignPutSignsOnlyContentHeaders(t *testing.T) {
	r, err := NewR2(R2Options{
		Endpoint:      "https://example.r2.cloudflarestorage.com",
		AccessKey:     "access",
		SecretKey:     "secret",
		PublicBucket:  "public",
		PublicBaseURL: "https://media.findmykru.com",
		PrivateBucket: "private",
	}, 5<<20)
	if err != nil {
		t.Fatal(err)
	}
	intent, err := r.PresignPut(t.Context(), KindAvatar, 7, "image/webp", 128)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(intent.UploadURL, "checksum") || strings.Contains(strings.ToLower(intent.UploadURL), "x-amz-sdk-checksum") {
		t.Fatalf("presigned upload includes a checksum the browser cannot send: %s", intent.UploadURL)
	}
	stored, err := r.Confirm(t.Context(), KindAvatar, 7, intent.Key)
	if err != nil {
		t.Fatal(err)
	}
	if stored != "https://media.findmykru.com/"+intent.Key {
		t.Fatalf("stored %q", stored)
	}
	resumeKey := "resumes/7/11111111-1111-1111-1111-111111111111.pdf"
	got, err := r.Confirm(t.Context(), KindResume, 7, resumeKey)
	if err != nil || got != resumeKey {
		t.Fatalf("resume confirm %q %v", got, err)
	}
}

func TestValidateKey(t *testing.T) {
	ok := "avatars/42/11111111-1111-1111-1111-111111111111.webp"
	if err := ValidateKey(KindAvatar, 42, ok); err != nil {
		t.Fatal(err)
	}
	if err := ValidateKey(KindAvatar, 7, ok); err != ErrBadKey {
		t.Fatalf("other user: got %v", err)
	}
	if err := ValidateKey(KindResume, 42, ok); err != ErrBadKey {
		t.Fatalf("wrong kind: got %v", err)
	}
	if err := ValidateKey(KindAvatar, 42, "../avatars/42/11111111-1111-1111-1111-111111111111.webp"); err != ErrBadKey {
		t.Fatalf("traversal: got %v", err)
	}
}

func TestCardResume(t *testing.T) {
	url, has := CardResume("https://cdn.example/avatars/1/a.webp")
	if !has || url == "" {
		t.Fatalf("legacy url: %q %v", url, has)
	}
	url, has = CardResume("resumes/7/11111111-1111-1111-1111-111111111111.pdf")
	if !has || url != "" {
		t.Fatalf("object key should stay private: %q %v", url, has)
	}
	_, has = CardResume("")
	if has {
		t.Fatal("empty should not count")
	}
}

func TestSniff(t *testing.T) {
	cases := []struct {
		ct   string
		body []byte
		ok   bool
	}{
		{"image/jpeg", []byte{0xFF, 0xD8, 0xFF, 0xE0}, true},
		{"image/png", []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n', 0, 0}, true},
		{"image/webp", []byte("RIFF----WEBP"), true},
		{"application/pdf", []byte("%PDF-1.7"), true},
		{"application/pdf", []byte{0xFF, 0xD8, 0xFF, 0xE0}, false},
		{"image/jpeg", []byte("%PDF"), false},
	}
	for _, tc := range cases {
		if sniffMatches(tc.ct, tc.body) != tc.ok {
			t.Fatalf("%s %q", tc.ct, tc.body)
		}
	}
}

func TestLocalRoundTrip(t *testing.T) {
	dir := t.TempDir()
	local, err := NewLocal(dir, "http://localhost:8080/uploads", "http://localhost:8080", "test-secret", 1024)
	if err != nil {
		t.Fatal(err)
	}
	pdf := []byte("%PDF-1.4\nresume")
	intent, err := local.PresignPut(t.Context(), KindResume, 9, "application/pdf", int64(len(pdf)))
	if err != nil {
		t.Fatal(err)
	}
	if err := ValidateKey(KindResume, 9, intent.Key); err != nil {
		t.Fatal(err)
	}
	req := newUploadRequest(t, intent, pdf)
	rr := newRecorder()
	local.UploadHandler().ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("upload status %d body %s", rr.Code, rr.Body.String())
	}
	stored, err := local.Confirm(t.Context(), KindResume, 9, intent.Key)
	if err != nil {
		t.Fatal(err)
	}
	if stored != intent.Key {
		t.Fatalf("stored %q", stored)
	}
	if _, err := local.Confirm(t.Context(), KindResume, 8, intent.Key); err != ErrBadKey {
		t.Fatalf("expected bad key, got %v", err)
	}
	link, err := local.PresignGet(t.Context(), stored)
	if err != nil || link != "http://localhost:8080/uploads/"+stored {
		t.Fatalf("link %q err %v", link, err)
	}
	legacy, has := CardResume(stored)
	if has != true || legacy != "" {
		t.Fatalf("card resume %q %v", legacy, has)
	}

	bad := bytes.Repeat([]byte("x"), len(pdf))
	badIntent, err := local.PresignPut(t.Context(), KindResume, 9, "application/pdf", int64(len(bad)))
	if err != nil {
		t.Fatal(err)
	}
	badReq := newUploadRequest(t, badIntent, bad)
	badRR := newRecorder()
	local.UploadHandler().ServeHTTP(badRR, badReq)
	if badRR.Code != 200 {
		t.Fatal(badRR.Body.String())
	}
	if _, err := local.Confirm(t.Context(), KindResume, 9, badIntent.Key); err != ErrMismatch {
		t.Fatalf("expected mismatch, got %v", err)
	}
}
