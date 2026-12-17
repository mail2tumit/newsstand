package posts

import "testing"

func TestYouTubeID(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
		ok    bool
	}{
		{name: "watch url", input: "https://www.youtube.com/watch?v=dQw4w9WgXcQ", want: "dQw4w9WgXcQ", ok: true},
		{name: "watch with extra params", input: "https://youtube.com/watch?v=dQw4w9WgXcQ&t=10", want: "dQw4w9WgXcQ", ok: true},
		{name: "shorts url", input: "https://www.youtube.com/shorts/dQw4w9WgXcQ", want: "dQw4w9WgXcQ", ok: true},
		{name: "embed url", input: "https://www.youtube.com/embed/dQw4w9WgXcQ", want: "dQw4w9WgXcQ", ok: true},
		{name: "mobile host", input: "https://m.youtube.com/watch?v=dQw4w9WgXcQ", want: "dQw4w9WgXcQ", ok: true},
		{name: "short youtu.be", input: "https://youtu.be/dQw4w9WgXcQ", want: "dQw4w9WgXcQ", ok: true},
		{name: "bare id", input: "dQw4w9WgXcQ", want: "dQw4w9WgXcQ", ok: true},
		{name: "other host rejected", input: "https://example.com/watch?v=dQw4w9WgXcQ", ok: false},
		{name: "bad id length", input: "https://www.youtube.com/watch?v=short", ok: false},
		{name: "not a url", input: "hello", ok: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := YouTubeID(tc.input)
			if ok != tc.ok || got != tc.want {
				t.Errorf("YouTubeID(%q) = %q, %v; want %q, %v", tc.input, got, ok, tc.want, tc.ok)
			}
		})
	}
}

func TestTikTokID(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
		ok    bool
	}{
		{name: "full url", input: "https://www.tiktok.com/@user/video/1234567890123456789", want: "1234567890123456789", ok: true},
		{name: "mobile host", input: "https://m.tiktok.com/@user/video/1234567890123456789", want: "1234567890123456789", ok: true},
		{name: "short link rejected", input: "https://vt.tiktok.com/ZS123456/", ok: false},
		{name: "vm short link rejected", input: "https://vm.tiktok.com/ZM123456/", ok: false},
		{name: "profile url rejected", input: "https://www.tiktok.com/@user", ok: false},
		{name: "other host rejected", input: "https://example.com/@user/video/123", ok: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := TikTokID(tc.input)
			if ok != tc.ok || got != tc.want {
				t.Errorf("TikTokID(%q) = %q, %v; want %q, %v", tc.input, got, ok, tc.want, tc.ok)
			}
		})
	}
}

func TestFacebookReelCanonical(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
		ok    bool
	}{
		{name: "reel url", input: "https://www.facebook.com/reel/1234567890", want: "https://www.facebook.com/reel/1234567890", ok: true},
		{name: "mobile host", input: "https://m.facebook.com/reel/1234567890", want: "https://www.facebook.com/reel/1234567890", ok: true},
		{name: "page video url", input: "https://www.facebook.com/somepage/videos/987654321", want: "https://www.facebook.com/somepage/videos/987654321", ok: true},
		{name: "fb.watch short link rejected", input: "https://fb.watch/abc123/", ok: false},
		{name: "other host rejected", input: "https://example.com/reel/123", ok: false},
		{name: "plain post rejected", input: "https://www.facebook.com/somepage/posts/123", ok: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := FacebookReelCanonical(tc.input)
			if ok != tc.ok || got != tc.want {
				t.Errorf("FacebookReelCanonical(%q) = %q, %v; want %q, %v", tc.input, got, ok, tc.want, tc.ok)
			}
		})
	}
}

func TestVideoEmbedURL(t *testing.T) {
	if got, err := VideoEmbedURL(VideoYouTube, "https://www.youtube.com/shorts/dQw4w9WgXcQ"); err != nil || got != "https://www.youtube.com/embed/dQw4w9WgXcQ" {
		t.Errorf("YouTube embed = %q, %v", got, err)
	}
	if got, err := VideoEmbedURL(VideoTikTok, "https://www.tiktok.com/@user/video/1234567890"); err != nil || got != "https://www.tiktok.com/embed/v2/1234567890" {
		t.Errorf("TikTok embed = %q, %v", got, err)
	}
	got, err := VideoEmbedURL(VideoReel, "https://www.facebook.com/reel/1234567890")
	if err != nil || got != "https://www.facebook.com/plugins/video.php?href=https%3A%2F%2Fwww.facebook.com%2Freel%2F1234567890&show_text=false" {
		t.Errorf("Facebook embed = %q, %v", got, err)
	}
	if _, err := VideoEmbedURL(VideoYouTube, ""); err == nil || err.Code != CodeInvalidBody {
		t.Errorf("empty video tag = %+v, want invalid_body", err)
	}
	if _, err := VideoEmbedURL(VideoTikTok, "https://vt.tiktok.com/ZS123456/"); err == nil || err.Code != CodeInvalidEmbedURL || !err.ShortLink {
		t.Errorf("short link = %+v, want invalid_embed_url with ShortLink", err)
	}
	if _, err := VideoEmbedURL(VideoYouTube, "https://example.com/video"); err == nil || err.Code != CodeInvalidEmbedURL || err.ShortLink {
		t.Errorf("foreign host = %+v, want invalid_embed_url", err)
	}
}

func TestValidateBBCode(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   ErrorCode // "" means valid
		short  bool
	}{
		{name: "plain text and formatting", source: "[b]bold[/b] [i]italic[/i] [u]underline[/u] [quote]hi[/quote]", want: ""},
		{name: "http link is valid", source: "[url=https://example.com]label[/url] and [url]http://example.com/x[/url]", want: ""},
		{name: "image is valid", source: "[img]https://example.com/a.jpg[/img]", want: ""},
		{name: "all three embeds are valid", source: "[youtube]https://youtu.be/dQw4w9WgXcQ[/youtube] [tiktok]https://www.tiktok.com/@u/video/123[/tiktok] [reel]https://www.facebook.com/reel/456[/reel]", want: ""},
		{name: "relative link rejected", source: "[url=/about]about[/url]", want: CodeInvalidURL},
		{name: "javascript link rejected", source: "[url=javascript:alert(1)]x[/url]", want: CodeInvalidURL},
		{name: "bare url tag with bad url rejected", source: "[url]ftp://example.com/file[/url]", want: CodeInvalidURL},
		{name: "image with bad url rejected", source: "[img]data:image/png;base64,abc[/img]", want: CodeInvalidURL},
		{name: "short tiktok link rejected", source: "[tiktok]https://vt.tiktok.com/ZS123456/[/tiktok]", want: CodeInvalidEmbedURL, short: true},
		{name: "vm tiktok link rejected", source: "[tiktok]https://vm.tiktok.com/ZM123456/[/tiktok]", want: CodeInvalidEmbedURL, short: true},
		{name: "fb.watch link rejected", source: "[reel]https://fb.watch/abc123/[/reel]", want: CodeInvalidEmbedURL, short: true},
		{name: "foreign host rejected", source: "[youtube]https://vimeo.com/123[/youtube]", want: CodeInvalidEmbedURL},
		{name: "empty video tag rejected", source: "[youtube][/youtube]", want: CodeInvalidBody},
		{name: "unclosed video tag rejected", source: "[youtube]https://youtu.be/dQw4w9WgXcQ", want: CodeInvalidBody},
		{name: "video tag with attribute rejected", source: "[tiktok=https://www.tiktok.com/@u/video/1]x[/tiktok]", want: CodeInvalidBody},
		{name: "stray closing tag rejected", source: "hello [/youtube]", want: CodeInvalidBody},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateBBCode(tc.source)
			if tc.want == "" {
				if err != nil {
					t.Errorf("ValidateBBCode(%q) = %+v, want nil", tc.source, err)
				}
				return
			}
			if err == nil {
				t.Fatalf("ValidateBBCode(%q) = nil, want %s", tc.source, tc.want)
			}
			if err.Code != tc.want {
				t.Errorf("code = %s, want %s", err.Code, tc.want)
			}
			if err.ShortLink != tc.short {
				t.Errorf("ShortLink = %v, want %v", err.ShortLink, tc.short)
			}
			if err.Message == "" {
				t.Errorf("validation error has no message")
			}
		})
	}
}
