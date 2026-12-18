package httpapi

import (
	"bytes"
	"context"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/tumit/newsstand/apps/api/internal/ratelimit"
	"github.com/tumit/newsstand/apps/api/internal/storage"
)

type fakeStorage struct {
	configured  bool
	uploadErr   error
	uploaded    bool
	key         string
	contentType string
	body        []byte
	url         string
}

var _ storage.Storage = (*fakeStorage)(nil)

func (f *fakeStorage) Configured() bool { return f.configured }

func (f *fakeStorage) Upload(_ context.Context, key, contentType string, body io.Reader) (string, error) {
	f.uploaded = true
	f.key = key
	f.contentType = contentType
	data, err := io.ReadAll(body)
	if err != nil {
		return "", err
	}
	f.body = data
	if f.uploadErr != nil {
		return "", f.uploadErr
	}
	if f.url != "" {
		return f.url, nil
	}
	return "https://cdn.example/" + key, nil
}

var tinyPNG = append([]byte("\x89PNG\r\n\x1a\n"), []byte("fake image bytes")...)

func uploadRequest(t *testing.T, cookie string, filename string, data []byte) *http.Request {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	part, err := mw.CreateFormFile("file", filename)
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	if _, err := part.Write(data); err != nil {
		t.Fatalf("write part: %v", err)
	}
	if err := mw.Close(); err != nil {
		t.Fatalf("close multipart: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/me/images", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	if cookie != "" {
		req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: cookie})
	}
	return req
}

func serveUpload(router *gin.Engine, req *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestUploadImageRequiresSession(t *testing.T) {
	store := &stubStore{}
	fake := &fakeStorage{configured: true, url: "https://cdn.example/x.png"}
	router := communityRouter(t, store, WithStorage(fake))

	rec := serveUpload(router, uploadRequest(t, "", "cover.png", tinyPNG))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d body %s, want 401", rec.Code, rec.Body.String())
	}
	if fake.uploaded {
		t.Fatal("storage upload was called for an anonymous request")
	}
}

func TestUploadImageUnavailableWhenStorageMissing(t *testing.T) {
	store := &stubStore{}
	_, token := seedUser(t, store, "g1", "Ada")
	router := communityRouter(t, store)

	rec := serveUpload(router, uploadRequest(t, token, "cover.png", tinyPNG))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d body %s, want 503", rec.Code, rec.Body.String())
	}
	if got := decode[apiError](t, rec).Code; got != "storage_unavailable" {
		t.Fatalf("code = %q, want storage_unavailable", got)
	}
}

func TestUploadImageRejectsInvalidType(t *testing.T) {
	store := &stubStore{}
	_, token := seedUser(t, store, "g1", "Ada")
	fake := &fakeStorage{configured: true}
	router := communityRouter(t, store, WithStorage(fake))

	rec := serveUpload(router, uploadRequest(t, token, "note.txt", []byte("not an image")))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d body %s, want 400", rec.Code, rec.Body.String())
	}
	if got := decode[apiError](t, rec).Code; got != "invalid_type" {
		t.Fatalf("code = %q, want invalid_type", got)
	}
	if fake.uploaded {
		t.Fatal("storage upload was called for an invalid file type")
	}
}

func TestUploadImageRejectsTooLarge(t *testing.T) {
	store := &stubStore{}
	_, token := seedUser(t, store, "g1", "Ada")
	fake := &fakeStorage{configured: true}
	router := communityRouter(t, store, WithStorage(fake))

	data := make([]byte, maxImageBytes+1)
	copy(data, tinyPNG)
	rec := serveUpload(router, uploadRequest(t, token, "huge.png", data))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d body %s, want 400", rec.Code, rec.Body.String())
	}
	if got := decode[apiError](t, rec).Code; got != "file_too_large" {
		t.Fatalf("code = %q, want file_too_large", got)
	}
	if fake.uploaded {
		t.Fatal("storage upload was called for an oversized file")
	}
}

func TestUploadImageSuccess(t *testing.T) {
	store := &stubStore{}
	userID, token := seedUser(t, store, "g1", "Ada")
	fake := &fakeStorage{configured: true, url: "https://cdn.example/posts/" + "x.png"}
	router := communityRouter(t, store, WithStorage(fake))

	rec := serveUpload(router, uploadRequest(t, token, "cover.png", tinyPNG))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body %s, want 200", rec.Code, rec.Body.String())
	}
	body := decode[struct {
		URL string `json:"url"`
	}](t, rec)
	if body.URL != fake.url {
		t.Fatalf("url = %q, want %q", body.URL, fake.url)
	}
	if !fake.uploaded {
		t.Fatal("storage upload was not called")
	}
	if !strings.HasPrefix(fake.key, "posts/"+strconv.FormatInt(userID, 10)+"/") || !strings.HasSuffix(fake.key, ".png") {
		t.Fatalf("key = %q, want posts/%d/<uuid>.png", fake.key, userID)
	}
	if fake.contentType != "image/png" {
		t.Fatalf("content type = %q, want image/png", fake.contentType)
	}
	if !bytes.Equal(fake.body, tinyPNG) {
		t.Fatalf("uploaded bytes = %q, want original bytes", fake.body)
	}
}

func TestUploadImageStorageFailure(t *testing.T) {
	store := &stubStore{}
	_, token := seedUser(t, store, "g1", "Ada")
	fake := &fakeStorage{configured: true, uploadErr: errors.New("storage down")}
	router := communityRouter(t, store, WithStorage(fake))

	rec := serveUpload(router, uploadRequest(t, token, "cover.png", tinyPNG))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d body %s, want 500", rec.Code, rec.Body.String())
	}
	if got := decode[apiError](t, rec).Code; got != "upload_failed" {
		t.Fatalf("code = %q, want upload_failed", got)
	}
}

func TestUploadImageRateLimited(t *testing.T) {
	store := &stubStore{}
	_, token := seedUser(t, store, "g1", "Ada")
	fake := &fakeStorage{configured: true, url: "https://cdn.example/x.png"}
	router := communityRouter(t, store,
		WithStorage(fake),
		WithUploadRateLimiter(ratelimit.New(1, nil)),
	)

	first := serveUpload(router, uploadRequest(t, token, "one.png", tinyPNG))
	if first.Code != http.StatusOK {
		t.Fatalf("first status = %d body %s, want 200", first.Code, first.Body.String())
	}
	second := serveUpload(router, uploadRequest(t, token, "two.png", tinyPNG))
	if second.Code != http.StatusTooManyRequests {
		t.Fatalf("second status = %d body %s, want 429", second.Code, second.Body.String())
	}
	if second.Header().Get("Retry-After") != "60" {
		t.Fatalf("Retry-After = %q, want 60", second.Header().Get("Retry-After"))
	}
}

func TestUploadImageDoesNotSpendPostLimiter(t *testing.T) {
	store := &stubStore{}
	_, token := seedUser(t, store, "g1", "Ada")
	fake := &fakeStorage{configured: true}
	router := communityRouter(t, store,
		WithStorage(fake),
		WithRateLimiters(nil, nil, ratelimit.New(1, nil)),
	)

	for i := 0; i < 2; i++ {
		rec := serveUpload(router, uploadRequest(t, token, "cover.png", tinyPNG))
		if rec.Code != http.StatusOK {
			t.Fatalf("upload %d status = %d body %s, want 200", i+1, rec.Code, rec.Body.String())
		}
	}
}

type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
