package httpapi

import (
	"context"
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/tumit/newsstand/apps/api/internal/api"
	"github.com/tumit/newsstand/apps/api/internal/auth"
	"github.com/tumit/newsstand/apps/api/internal/db"
	"github.com/tumit/newsstand/apps/api/internal/ratelimit"
)

func seedPost(t *testing.T, store *stubStore, authorID int64, slug, title, body string) int64 {
	t.Helper()
	id, err := store.CreatePost(context.Background(), db.CreatePostParams{
		AuthorID: authorID, Slug: slug, Title: title, Body: body,
	})
	if err != nil {
		t.Fatalf("seed post: %v", err)
	}
	return id
}

func TestListPostsPagingAndOrder(t *testing.T) {
	store := &stubStore{}
	router := communityRouter(t, store)
	authorID, _ := seedUser(t, store, "g1", "Ada")
	seedPost(t, store, authorID, "first-post-aaaaaa", "First", "one two")
	seedPost(t, store, authorID, "second-post-bbbbbb", "Second", "one two three")
	seedPost(t, store, authorID, "third-post-cccccc", "Third", "one two three four")

	// Default page returns newest first.
	rec := doReq(router, http.MethodGet, "/api/v1/posts", "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("list status = %d body %s", rec.Code, rec.Body.String())
	}
	page := decode[api.PostListResponse](t, rec)
	if len(page.Items) != 3 || page.HasMore || page.NextOffset != nil {
		t.Fatalf("default page = %+v", page)
	}
	if page.Items[0].Slug != "third-post-cccccc" || page.Items[2].Slug != "first-post-aaaaaa" {
		t.Fatalf("order = %s, %s, %s", page.Items[0].Slug, page.Items[1].Slug, page.Items[2].Slug)
	}
	if page.Items[0].WordCount != 4 || page.Items[0].ReadingMinutes != 1 {
		t.Fatalf("word count = %d minutes = %d", page.Items[0].WordCount, page.Items[0].ReadingMinutes)
	}

	// limit=2 pages with hasMore and nextOffset.
	rec = doReq(router, http.MethodGet, "/api/v1/posts?limit=2", "", "")
	page = decode[api.PostListResponse](t, rec)
	if len(page.Items) != 2 || !page.HasMore || page.NextOffset == nil || *page.NextOffset != 2 {
		t.Fatalf("limit=2 page = %+v", page)
	}
	rec = doReq(router, http.MethodGet, "/api/v1/posts?limit=2&offset=2", "", "")
	page = decode[api.PostListResponse](t, rec)
	if len(page.Items) != 1 || page.HasMore || page.NextOffset != nil || page.Items[0].Slug != "first-post-aaaaaa" {
		t.Fatalf("second page = %+v", page)
	}

	// Invalid paging is rejected.
	rec = doReq(router, http.MethodGet, "/api/v1/posts?limit=0", "", "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("limit=0 status = %d body %s", rec.Code, rec.Body.String())
	}
}

func TestListPostsCapsPageSizeAt50(t *testing.T) {
	store := &stubStore{}
	router := communityRouter(t, store)
	authorID, _ := seedUser(t, store, "g1", "Ada")
	for i := 0; i < 55; i++ {
		slug := "post-" + itoa(int64(i)) + "-aaaaaa"
		seedPost(t, store, authorID, slug, "Title", "body text")
	}
	rec := doReq(router, http.MethodGet, "/api/v1/posts?limit=100", "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body %s", rec.Code, rec.Body.String())
	}
	page := decode[api.PostListResponse](t, rec)
	if len(page.Items) != 50 || !page.HasMore {
		t.Fatalf("capped page length = %d hasMore = %v", len(page.Items), page.HasMore)
	}
}

func TestGetPostBySlug(t *testing.T) {
	store := &stubStore{}
	router := communityRouter(t, store)
	authorID, _ := seedUser(t, store, "g1", "Ada")
	// Favourite team badge comes through like a comment author.
	rec := doReq(router, http.MethodPut, "/api/v1/me/favorite-team", `{"teamId":4}`, mustToken(t, authorID))

	body := "[b]Liverpool[/b] ชนะ 3-0\n\nMore in [url=https://example.com/report]the report[/url]"
	_, err := store.CreatePost(context.Background(), db.CreatePostParams{
		AuthorID: authorID, Slug: "derby-day-a3f9k2", Title: "Derby day", Body: body,
		ReferenceUrl: pgtype.Text{String: "https://example.com/source", Valid: true},
		ImageUrl:     pgtype.Text{String: "https://example.com/cover.jpg", Valid: true},
	})
	if err != nil {
		t.Fatalf("seed post: %v", err)
	}
	_ = rec

	rec = doReq(router, http.MethodGet, "/api/v1/posts/derby-day-a3f9k2", "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("get status = %d body %s", rec.Code, rec.Body.String())
	}
	post := decode[api.Post](t, rec)
	if post.Title != "Derby day" || post.Body != body {
		t.Fatalf("post = %+v", post)
	}
	// Tokens: Liverpool, 3-0, More, in, the, report = 6; Thai base chars ชนะ = 3 -> 1.
	if post.WordCount != 7 || post.ReadingMinutes != 1 {
		t.Fatalf("wordCount = %d readingMinutes = %d", post.WordCount, post.ReadingMinutes)
	}
	if post.Author.Name != "Ada" || post.Author.FavoriteTeam == nil || post.Author.FavoriteTeam.Name != "Liverpool FC" {
		t.Fatalf("author = %+v", post.Author)
	}
	if post.ReferenceUrl == nil || *post.ReferenceUrl != "https://example.com/source" {
		t.Fatalf("referenceUrl = %v", post.ReferenceUrl)
	}
	if post.ImageUrl == nil || *post.ImageUrl != "https://example.com/cover.jpg" {
		t.Fatalf("imageUrl = %v", post.ImageUrl)
	}
	if post.CreatedAt.IsZero() {
		t.Fatalf("createdAt is zero")
	}

	rec = doReq(router, http.MethodGet, "/api/v1/posts/no-such-slug", "", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("missing slug status = %d body %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "not_found") {
		t.Fatalf("missing slug body = %s", rec.Body.String())
	}
}

func mustToken(t *testing.T, userID int64) string {
	t.Helper()
	token, err := auth.SignSession(testSessionSecret, userID, time.Now().UTC())
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	return token
}

func postCount(store *stubStore) int {
	return len(store.commState().posts)
}

func TestCreatePost(t *testing.T) {
	store := &stubStore{}
	router := communityRouter(t, store)
	_, token := seedUser(t, store, "g1", "Ada")

	// Anonymous create -> 401.
	rec := doReq(router, http.MethodPost, "/api/v1/posts", `{"title":"Hi","body":"hello"}`, "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("anon create = %d body %s", rec.Code, rec.Body.String())
	}

	// Valid create with optional URLs.
	body := `{"title":"Derby day from the Kop","body":"[b]Liverpool[/b] ชนะ 3-0\n\nMore in [url=https://example.com/report]the report[/url]","referenceUrl":"https://example.com/source","imageUrl":"https://example.com/cover.jpg"}`
	rec = doReq(router, http.MethodPost, "/api/v1/posts", body, token)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create = %d body %s", rec.Code, rec.Body.String())
	}
	post := decode[api.Post](t, rec)
	if !regexp.MustCompile(`^derby-day-from-the-kop-[a-z2-7]{6}$`).MatchString(post.Slug) {
		t.Fatalf("slug = %q", post.Slug)
	}
	if post.Title != "Derby day from the Kop" || post.Author.Name != "Ada" {
		t.Fatalf("post = %+v", post)
	}
	if post.ReferenceUrl == nil || *post.ReferenceUrl != "https://example.com/source" {
		t.Fatalf("referenceUrl = %v", post.ReferenceUrl)
	}
	if post.ImageUrl == nil || *post.ImageUrl != "https://example.com/cover.jpg" {
		t.Fatalf("imageUrl = %v", post.ImageUrl)
	}
	if post.WordCount != 7 || post.ReadingMinutes != 1 {
		t.Fatalf("wordCount = %d readingMinutes = %d", post.WordCount, post.ReadingMinutes)
	}
	if post.CreatedAt.IsZero() {
		t.Fatalf("createdAt is zero")
	}

	// Thai-only title falls back to the post slug plus the random suffix.
	rec = doReq(router, http.MethodPost, "/api/v1/posts", `{"title":"สวัสดีครับ","body":"สวัสดีครับ"}`, token)
	if rec.Code != http.StatusCreated {
		t.Fatalf("thai create = %d body %s", rec.Code, rec.Body.String())
	}
	thai := decode[api.Post](t, rec)
	if !regexp.MustCompile(`^post-[a-z2-7]{6}$`).MatchString(thai.Slug) {
		t.Fatalf("thai slug = %q", thai.Slug)
	}

	if got := postCount(store); got != 2 {
		t.Fatalf("stored posts = %d, want 2", got)
	}
}

func TestCreatePostValidation(t *testing.T) {
	store := &stubStore{}
	router := communityRouter(t, store)
	_, token := seedUser(t, store, "g1", "Ada")

	tests := []struct {
		name string
		body string
		code string
	}{
		{name: "missing title", body: `{"body":"hello"}`, code: "invalid_title"},
		{name: "blank title", body: `{"title":"   ","body":"hello"}`, code: "invalid_title"},
		{name: "title too long", body: `{"title":"` + strings.Repeat("a", 201) + `","body":"hello"}`, code: "invalid_title"},
		{name: "blank body", body: `{"title":"T","body":"   "}`, code: "invalid_body"},
		{name: "body too many characters", body: `{"title":"T","body":"` + strings.Repeat("a", 8001) + `"}`, code: "invalid_body"},
		{name: "over 600 English words", body: `{"title":"T","body":"` + strings.Repeat("word ", 601) + `"}`, code: "post_too_long"},
		{name: "over 600 Thai words", body: `{"title":"T","body":"` + strings.Repeat("ก", 2404) + `"}`, code: "post_too_long"},
		{name: "relative reference url", body: `{"title":"T","body":"hello","referenceUrl":"/about"}`, code: "invalid_reference_url"},
		{name: "too long reference url", body: `{"title":"T","body":"hello","referenceUrl":"https://example.com/` + strings.Repeat("a", 2040) + `"}`, code: "invalid_reference_url"},
		{name: "javascript image url", body: `{"title":"T","body":"hello","imageUrl":"javascript:alert(1)"}`, code: "invalid_image_url"},
		{name: "ftp link in body", body: `{"title":"T","body":"see [url]ftp://example.com/file[/url]"}`, code: "invalid_url"},
		{name: "javascript link label in body", body: `{"title":"T","body":"[url=javascript:alert(1)]click[/url]"}`, code: "invalid_url"},
		{name: "relative image in body", body: `{"title":"T","body":"[img]/pic.png[/img]"}`, code: "invalid_url"},
		{name: "short tiktok link in body", body: `{"title":"T","body":"[tiktok]https://vt.tiktok.com/ZS123456/[/tiktok]"}`, code: "invalid_embed_url"},
		{name: "fb watch link in body", body: `{"title":"T","body":"[reel]https://fb.watch/abc123/[/reel]"}`, code: "invalid_embed_url"},
		{name: "foreign embed host", body: `{"title":"T","body":"[youtube]https://vimeo.com/123[/youtube]"}`, code: "invalid_embed_url"},
		{name: "empty video tag", body: `{"title":"T","body":"[youtube][/youtube]"}`, code: "invalid_body"},
		{name: "unclosed video tag", body: `{"title":"T","body":"[tiktok]https://www.tiktok.com/@u/video/123"}`, code: "invalid_body"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := doReq(router, http.MethodPost, "/api/v1/posts", tc.body, token)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d body %s", rec.Code, rec.Body.String())
			}
			errResp := decode[api.ErrorResponse](t, rec)
			if errResp.Code != tc.code {
				t.Errorf("error code = %q, want %q (message %q)", errResp.Code, tc.code, errResp.Message)
			}
			if postCount(store) != 0 {
				t.Fatalf("rejected write stored a post")
			}
		})
	}
}

func TestCreatePostSlugRetry(t *testing.T) {
	store := &stubStore{postConflicts: 1}
	router := communityRouter(t, store)
	_, token := seedUser(t, store, "g1", "Ada")

	rec := doReq(router, http.MethodPost, "/api/v1/posts", `{"title":"Derby day","body":"hello"}`, token)
	if rec.Code != http.StatusCreated {
		t.Fatalf("retry create = %d body %s", rec.Code, rec.Body.String())
	}
	if postCount(store) != 1 {
		t.Fatalf("stored posts = %d, want 1", postCount(store))
	}

	// Three conflicts in a row fail cleanly and store nothing.
	exhausted := &stubStore{postConflicts: 3}
	router = communityRouter(t, exhausted)
	_, token2 := seedUser(t, exhausted, "g1", "Ada")
	rec = doReq(router, http.MethodPost, "/api/v1/posts", `{"title":"Derby day","body":"hello"}`, token2)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("exhausted create = %d body %s", rec.Code, rec.Body.String())
	}
	if postCount(exhausted) != 0 {
		t.Fatalf("exhausted retries stored a post")
	}
}

func TestCreatePostBotDefenseAndLimiter(t *testing.T) {
	store := &stubStore{}
	_, token := seedUser(t, store, "g1", "Ada")

	// Turnstile configured: missing token rejected, good token accepted.
	router := communityRouter(t, store, WithTurnstileVerifier(fakeTurnstile{}))
	rec := doReq(router, http.MethodPost, "/api/v1/posts", `{"title":"Spam","body":"spam"}`, token)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("bad turnstile = %d body %s", rec.Code, rec.Body.String())
	}
	if postCount(store) != 0 {
		t.Fatalf("rejected turnstile stored a post")
	}
	rec = doReq(router, http.MethodPost, "/api/v1/posts", `{"title":"Real","body":"real","turnstileToken":"good"}`, token)
	if rec.Code != http.StatusCreated {
		t.Fatalf("good turnstile = %d body %s", rec.Code, rec.Body.String())
	}

	// Verifier unavailable fails closed.
	router = communityRouter(t, store, WithTurnstileVerifier(fakeTurnstile{err: auth.ErrTurnstileUnavailable}))
	rec = doReq(router, http.MethodPost, "/api/v1/posts", `{"title":"X","body":"x","turnstileToken":"good"}`, token)
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("unavailable turnstile = %d body %s", rec.Code, rec.Body.String())
	}

	// Post limiter: 2/min; the third create and any delete are rejected.
	limited := &stubStore{}
	_, token2 := seedUser(t, limited, "g1", "Ada")
	router = communityRouter(t, limited, WithRateLimiters(nil, nil, ratelimit.New(2, nil)))
	var firstID int64
	for i := 0; i < 2; i++ {
		rec = doReq(router, http.MethodPost, "/api/v1/posts", `{"title":"Post","body":"one more"}`, token2)
		if rec.Code != http.StatusCreated {
			t.Fatalf("within limit %d = %d body %s", i, rec.Code, rec.Body.String())
		}
		firstID = decode[api.Post](t, rec).Id
	}
	rec = doReq(router, http.MethodPost, "/api/v1/posts", `{"title":"Over","body":"over"}`, token2)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("over limit = %d body %s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Retry-After"); got != "60" {
		t.Fatalf("Retry-After = %q, want 60", got)
	}
	if postCount(limited) != 2 {
		t.Fatalf("rejected create stored a post")
	}
	rec = doReq(router, http.MethodDelete, "/api/v1/posts/"+itoa(firstID), "", token2)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("rate-limited delete = %d body %s", rec.Code, rec.Body.String())
	}
	if postCount(limited) != 2 {
		t.Fatalf("rejected delete removed a post")
	}

	// The comment limiter does not spend the post budget.
	independent := &stubStore{}
	_, token3 := seedUser(t, independent, "g1", "Ada")
	router = communityRouter(t, independent, WithRateLimiters(ratelimit.New(1, nil), nil, nil))
	for i := 0; i < 2; i++ {
		rec = doReq(router, http.MethodPost, "/api/v1/posts", `{"title":"Post","body":"one more"}`, token3)
		if rec.Code != http.StatusCreated {
			t.Fatalf("post under comment limiter %d = %d body %s", i, rec.Code, rec.Body.String())
		}
	}
}

func TestDeletePostOwnership(t *testing.T) {
	store := &stubStore{}
	router := communityRouter(t, store, WithTurnstileVerifier(fakeTurnstile{}))
	_, token1 := seedUser(t, store, "g1", "Ada")
	_, token2 := seedUser(t, store, "g2", "Bob")

	rec := doReq(router, http.MethodPost, "/api/v1/posts", `{"title":"Mine","body":"hello","turnstileToken":"good"}`, token1)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create = %d body %s", rec.Code, rec.Body.String())
	}
	post := decode[api.Post](t, rec)

	// Anonymous delete -> 401.
	rec = doReq(router, http.MethodDelete, "/api/v1/posts/"+itoa(post.Id), "", "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("anon delete = %d body %s", rec.Code, rec.Body.String())
	}
	// Another user -> 403 and the post stays.
	rec = doReq(router, http.MethodDelete, "/api/v1/posts/"+itoa(post.Id), "", token2)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("foreign delete = %d body %s", rec.Code, rec.Body.String())
	}
	if postCount(store) != 1 {
		t.Fatalf("foreign delete removed the post")
	}
	// Missing ID -> 404 for the signed-in user.
	rec = doReq(router, http.MethodDelete, "/api/v1/posts/9999", "", token1)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("missing delete = %d body %s", rec.Code, rec.Body.String())
	}
	// Owner deletes without a Turnstile token; the post disappears.
	rec = doReq(router, http.MethodDelete, "/api/v1/posts/"+itoa(post.Id), "", token1)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("owner delete = %d body %s", rec.Code, rec.Body.String())
	}
	if postCount(store) != 0 {
		t.Fatalf("owner delete left the post")
	}
	rec = doReq(router, http.MethodGet, "/api/v1/posts/"+post.Slug, "", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("deleted post get = %d body %s", rec.Code, rec.Body.String())
	}
}
