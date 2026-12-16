package httpapi

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/tumit/newsstand/apps/api/internal/api"
	"github.com/tumit/newsstand/apps/api/internal/auth"
	"github.com/tumit/newsstand/apps/api/internal/db"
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
