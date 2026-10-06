package storage

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func newUploadRequest(t *testing.T, intent UploadIntent, body []byte) *http.Request {
	t.Helper()
	u, err := url.Parse(intent.UploadURL)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPut, u.RequestURI(), bytes.NewReader(body))
	for k, v := range intent.Headers {
		req.Header.Set(k, v)
	}
	return req
}

func newRecorder() *httptest.ResponseRecorder { return httptest.NewRecorder() }
