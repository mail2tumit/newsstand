package rss

import "testing"

func TestItemImageURLPrefersFeedImageOverDescription(t *testing.T) {
	item := Item{
		Description: `<p><img src="https://example.com/description.jpg" /></p>`,
		Enclosure:   &Enclosure{URL: "https://example.com/enclosure.jpg", Type: "image/jpeg"},
	}

	got := item.ImageURL()
	if got == nil || *got != "https://example.com/enclosure.jpg" {
		t.Fatalf("ImageURL() = %v, want enclosure image", got)
	}
}

func TestItemImageURLIgnoresAudioEnclosureAndUsesDescriptionImage(t *testing.T) {
	item := Item{
		Description: `<p><img width="696" src="https://arseblog.com/wp-content/uploads/2026/12/903.webp" alt="Episode 903" /></p>`,
		Enclosure:   &Enclosure{URL: "https://example.com/episode.mp3", Type: "audio/mpeg"},
	}

	got := item.ImageURL()
	if got == nil || *got != "https://arseblog.com/wp-content/uploads/2026/12/903.webp" {
		t.Fatalf("ImageURL() = %v, want description image", got)
	}
}

func TestItemImageURLDecodesEntitiesInDescriptionImage(t *testing.T) {
	item := Item{
		Description: `<img src="https://example.com/image.jpg?width=696&amp;quality=80">`,
	}

	got := item.ImageURL()
	if got == nil || *got != "https://example.com/image.jpg?width=696&quality=80" {
		t.Fatalf("ImageURL() = %v, want decoded URL", got)
	}
}

func TestItemImageURLAcceptsSingleQuotedAndUnquotedSources(t *testing.T) {
	for name, description := range map[string]string{
		"single quoted": `<img src='https://example.com/single.jpg'>`,
		"unquoted":      `<img src=https://example.com/unquoted.jpg>`,
	} {
		t.Run(name, func(t *testing.T) {
			got := Item{Description: description}.ImageURL()
			if got == nil {
				t.Fatal("ImageURL() = nil, want a URL")
			}
		})
	}
}

func TestItemImageURLRejectsInvalidDescriptionImages(t *testing.T) {
	cases := map[string]string{
		"relative":      `<img src="/images/local.jpg">`,
		"data uri":      `<img src="data:image/png;base64,abc">`,
		"javascript":    `<img src="javascript:alert(1)">`,
		"no src":        `<img alt="missing">`,
		"data-src only": `<img data-src="https://example.com/lazy.jpg">`,
		"no image":      `<p>Just text</p>`,
	}

	for name, description := range cases {
		t.Run(name, func(t *testing.T) {
			if got := (Item{Description: description}).ImageURL(); got != nil {
				t.Fatalf("ImageURL() = %q, want nil", *got)
			}
		})
	}
}

func TestItemImageURLSkipsInvalidImageBeforeValidOne(t *testing.T) {
	item := Item{
		Description: `<img src="/relative.jpg"><img src="https://example.com/valid.jpg">`,
	}

	got := item.ImageURL()
	if got == nil || *got != "https://example.com/valid.jpg" {
		t.Fatalf("ImageURL() = %v, want valid image", got)
	}
}
