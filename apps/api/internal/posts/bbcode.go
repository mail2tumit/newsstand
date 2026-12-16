package posts

import (
	"net/url"
	"regexp"
	"strings"
)

// VideoKind names the three supported short-video platforms.
type VideoKind string

const (
	VideoYouTube VideoKind = "youtube"
	VideoTikTok  VideoKind = "tiktok"
	VideoReel    VideoKind = "reel"
)

// ErrorCode is an API error code a validation failure maps to.
type ErrorCode string

const (
	CodeInvalidURL      ErrorCode = "invalid_url"
	CodeInvalidEmbedURL ErrorCode = "invalid_embed_url"
	CodeInvalidBody     ErrorCode = "invalid_body"
)

// ValidationError is a pure description of the first BBCode failure.
type ValidationError struct {
	Code      ErrorCode
	Message   string
	ShortLink bool
}

func (e *ValidationError) Error() string { return e.Message }

var (
	youtubeIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)
	tiktokIDPattern  = regexp.MustCompile(`/video/([0-9]+)`)
	reelPathPattern  = regexp.MustCompile(`^/reel/([A-Za-z0-9_-]+)`)
	videoPathPattern = regexp.MustCompile(`^/([^/]+)/videos/([A-Za-z0-9_-]+)`)

	imgTagPattern     = regexp.MustCompile(`(?is)\[img\](.*?)\[/img\]`)
	urlAttrTagPattern = regexp.MustCompile(`(?is)\[url=([^\]]*)\].*?\[/url\]`)
	urlBareTagPattern = regexp.MustCompile(`(?is)\[url\](.*?)\[/url\]`)

	youtubePairPattern   = regexp.MustCompile(`(?is)\[youtube\](.*?)\[/youtube\]`)
	tiktokPairPattern    = regexp.MustCompile(`(?is)\[tiktok\](.*?)\[/tiktok\]`)
	reelPairPattern      = regexp.MustCompile(`(?is)\[reel\](.*?)\[/reel\]`)
	leftoverVideoPattern = regexp.MustCompile(`(?i)\[/?(youtube|tiktok|reel)\b[^\]]*\]`)
)

// IsHTTPURL reports whether raw is an absolute http or https URL with a host.
func IsHTTPURL(raw string) bool {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return false
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return false
	}
	return parsed.Host != ""
}

// IsShortVideoLink reports whether raw points at a known short-link host that
// hides the canonical video id. The server never follows these links.
func IsShortVideoLink(raw string) bool {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return false
	}
	switch strings.ToLower(parsed.Hostname()) {
	case "vt.tiktok.com", "vm.tiktok.com", "fb.watch":
		return true
	}
	return false
}

func parseHost(raw string) (*url.URL, string, bool) {
	trimmed := strings.TrimSpace(raw)
	if !IsHTTPURL(trimmed) {
		return nil, "", false
	}
	parsed, err := url.Parse(trimmed)
	if err != nil {
		return nil, "", false
	}
	host := strings.ToLower(parsed.Hostname())
	host = strings.TrimPrefix(host, "www.")
	return parsed, host, true
}

// YouTubeID extracts the video id from a YouTube watch, Shorts, embed, or
// youtu.be URL, or from a bare 11-character id.
func YouTubeID(raw string) (string, bool) {
	input := strings.TrimSpace(raw)
	if youtubeIDPattern.MatchString(input) {
		return input, true
	}
	parsed, host, ok := parseHost(input)
	if !ok {
		return "", false
	}
	switch host {
	case "youtu.be":
		segments := strings.Split(strings.Trim(parsed.Path, "/"), "/")
		if len(segments) > 0 && youtubeIDPattern.MatchString(segments[0]) {
			return segments[0], true
		}
	case "youtube.com", "m.youtube.com":
		if parsed.Path == "/watch" {
			id := parsed.Query().Get("v")
			if youtubeIDPattern.MatchString(id) {
				return id, true
			}
			return "", false
		}
		for _, prefix := range []string{"/shorts/", "/embed/"} {
			if strings.HasPrefix(parsed.Path, prefix) {
				id := strings.TrimPrefix(parsed.Path, prefix)
				id = strings.Split(strings.Trim(id, "/"), "/")[0]
				if youtubeIDPattern.MatchString(id) {
					return id, true
				}
			}
		}
	}
	return "", false
}

// TikTokID extracts the numeric video id from a full TikTok video URL.
func TikTokID(raw string) (string, bool) {
	parsed, host, ok := parseHost(raw)
	if !ok {
		return "", false
	}
	if host != "tiktok.com" && host != "m.tiktok.com" {
		return "", false
	}
	match := tiktokIDPattern.FindStringSubmatch(parsed.Path)
	if len(match) == 2 {
		return match[1], true
	}
	return "", false
}

// FacebookReelCanonical returns the canonical Facebook URL for a Reel, either
// /reel/<id> or /<page>/videos/<id>.
func FacebookReelCanonical(raw string) (string, bool) {
	parsed, host, ok := parseHost(raw)
	if !ok {
		return "", false
	}
	if host != "facebook.com" && host != "m.facebook.com" {
		return "", false
	}
	if match := reelPathPattern.FindStringSubmatch(parsed.Path); len(match) == 2 {
		return "https://www.facebook.com/reel/" + match[1], true
	}
	if match := videoPathPattern.FindStringSubmatch(parsed.Path); len(match) == 3 {
		return "https://www.facebook.com/" + match[1] + "/videos/" + match[2], true
	}
	return "", false
}

// YouTubeEmbedURL builds the iframe source from an extracted video id.
func YouTubeEmbedURL(id string) string {
	return "https://www.youtube.com/embed/" + id
}

// TikTokEmbedURL builds the iframe source from an extracted video id.
func TikTokEmbedURL(id string) string {
	return "https://www.tiktok.com/embed/v2/" + id
}

// FacebookEmbedURL builds the Facebook video plugin source from the canonical
// Reel URL.
func FacebookEmbedURL(canonical string) string {
	return "https://www.facebook.com/plugins/video.php?href=" + url.QueryEscape(canonical) + "&show_text=false"
}

// VideoEmbedURL validates raw against the platform's allowlist and returns the
// iframe source built from the extracted id or canonical URL.
func VideoEmbedURL(kind VideoKind, raw string) (string, *ValidationError) {
	input := strings.TrimSpace(raw)
	if input == "" {
		return "", &ValidationError{Code: CodeInvalidBody, Message: "a video tag needs a full video URL"}
	}
	if IsShortVideoLink(input) {
		return "", &ValidationError{
			Code:      CodeInvalidEmbedURL,
			Message:   "short video links are not supported; paste the full video URL from the address bar",
			ShortLink: true,
		}
	}
	switch kind {
	case VideoYouTube:
		if id, ok := YouTubeID(input); ok {
			return YouTubeEmbedURL(id), nil
		}
	case VideoTikTok:
		if id, ok := TikTokID(input); ok {
			return TikTokEmbedURL(id), nil
		}
	case VideoReel:
		if canonical, ok := FacebookReelCanonical(input); ok {
			return FacebookEmbedURL(canonical), nil
		}
	default:
		return "", &ValidationError{Code: CodeInvalidBody, Message: "unknown video tag"}
	}
	return "", &ValidationError{Code: CodeInvalidEmbedURL, Message: "only full YouTube, TikTok, and Facebook Reel links can be embedded"}
}

// ValidateBBCode validates the URLs and video tags in a raw BBCode body and
// returns the first failure, or nil when the body is acceptable.
func ValidateBBCode(source string) *ValidationError {
	for _, match := range imgTagPattern.FindAllStringSubmatch(source, -1) {
		if !IsHTTPURL(match[1]) {
			return &ValidationError{Code: CodeInvalidURL, Message: "image links must be full http or https URLs"}
		}
	}
	for _, match := range urlAttrTagPattern.FindAllStringSubmatch(source, -1) {
		if !IsHTTPURL(match[1]) {
			return &ValidationError{Code: CodeInvalidURL, Message: "links must be full http or https URLs"}
		}
	}
	for _, match := range urlBareTagPattern.FindAllStringSubmatch(source, -1) {
		if !IsHTTPURL(match[1]) {
			return &ValidationError{Code: CodeInvalidURL, Message: "links must be full http or https URLs"}
		}
	}

	for _, tc := range []struct {
		kind    VideoKind
		pattern *regexp.Regexp
	}{
		{VideoYouTube, youtubePairPattern},
		{VideoTikTok, tiktokPairPattern},
		{VideoReel, reelPairPattern},
	} {
		matches := tc.pattern.FindAllStringSubmatch(source, -1)
		for _, match := range matches {
			if _, verr := VideoEmbedURL(tc.kind, match[1]); verr != nil {
				return verr
			}
		}
	}

	// Any remaining video opener or closer is malformed: an empty tag, a
	// tag with an attribute, or a missing closing tag.
	remainder := youtubePairPattern.ReplaceAllString(source, " ")
	remainder = tiktokPairPattern.ReplaceAllString(remainder, " ")
	remainder = reelPairPattern.ReplaceAllString(remainder, " ")
	if leftoverVideoPattern.MatchString(remainder) {
		return &ValidationError{Code: CodeInvalidBody, Message: "video tags must be written as [youtube]URL[/youtube], [tiktok]URL[/tiktok], or [reel]URL[/reel]"}
	}

	return nil
}
