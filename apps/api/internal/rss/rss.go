// Package rss parses the subset of RSS 2.0 that the configured outlets publish.
package rss

import (
	"encoding/xml"
	"fmt"
	"html"
	"net/url"
	"regexp"
	"strings"
)

// mediaNamespace is the Yahoo Media RSS namespace used by most football feeds
// for their article artwork.
const mediaNamespace = "http://search.yahoo.com/mrss/"

var (
	imgTagPattern     = regexp.MustCompile(`(?is)<img\b[^>]*>`)
	imgSrcAttrPattern = regexp.MustCompile(`(?is)(?:^|\s)src\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s"'=<>]+))`)
)

// Feed is a parsed RSS document.
type Feed struct {
	Channel Channel `xml:"channel"`
}

// Channel is the feed's channel, of which only Title and Items are used.
type Channel struct {
	Title string `xml:"title"`
	Items []Item `xml:"item"`
}

// Item is one story in the feed.
type Item struct {
	Title       string     `xml:"title"`
	Link        string     `xml:"link"`
	GUID        string     `xml:"guid"`
	Description string     `xml:"description"`
	PubDate     string     `xml:"pubDate"`
	Enclosure   *Enclosure `xml:"enclosure"`
	Media       []Media    `xml:"http://search.yahoo.com/mrss/ content"`
	Thumbnail   []Media    `xml:"http://search.yahoo.com/mrss/ thumbnail"`
}

// Enclosure is an attached file, sometimes the article image.
type Enclosure struct {
	URL  string `xml:"url,attr"`
	Type string `xml:"type,attr"`
}

// Media is an image reference from the Media RSS namespace.
type Media struct {
	URL    string `xml:"url,attr"`
	Medium string `xml:"medium,attr"`
	Type   string `xml:"type,attr"`
}

// Parse reads an RSS 2.0 document. Malformed XML is reported, so the caller can
// skip the outlet rather than ingest half a feed.
func Parse(data []byte) (Feed, error) {
	var feed Feed
	if err := xml.Unmarshal(data, &feed); err != nil {
		return Feed{}, fmt.Errorf("parse rss: %w", err)
	}
	if feed.Channel.Title == "" && len(feed.Channel.Items) == 0 {
		return Feed{}, fmt.Errorf("parse rss: document has no channel")
	}
	return feed, nil
}

// ImageURL returns the best artwork reference for an item, or nil when the feed
// supplies none.
func (i Item) ImageURL() *string {
	if i.Enclosure != nil && i.Enclosure.URL != "" && isImageType(i.Enclosure.Type) {
		url := i.Enclosure.URL
		return &url
	}
	for _, media := range i.Media {
		if media.URL == "" {
			continue
		}
		if media.Medium == "image" || media.Type == "" || isImageType(media.Type) {
			url := media.URL
			return &url
		}
	}
	for _, thumb := range i.Thumbnail {
		if thumb.URL != "" {
			url := thumb.URL
			return &url
		}
	}
	return imageFromHTML(i.Description)
}

// imageFromHTML returns the first valid http(s) image referenced by an <img>
// tag in the description. Some outlets, such as Arseblog, embed their artwork
// in HTML instead of an enclosure or Media RSS element.
func imageFromHTML(raw string) *string {
	for _, tag := range imgTagPattern.FindAllString(raw, -1) {
		match := imgSrcAttrPattern.FindStringSubmatch(tag)
		if match == nil {
			continue
		}
		src := match[1]
		if src == "" {
			src = match[2]
		}
		if src == "" {
			src = match[3]
		}
		src = strings.TrimSpace(html.UnescapeString(src))
		if src == "" {
			continue
		}
		parsed, err := url.Parse(src)
		if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
			continue
		}
		return &src
	}
	return nil
}

func isImageType(contentType string) bool {
	if contentType == "" {
		return false
	}
	const prefix = "image/"
	return len(contentType) > len(prefix) && contentType[:len(prefix)] == prefix
}
