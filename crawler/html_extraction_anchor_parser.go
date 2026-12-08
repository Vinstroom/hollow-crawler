package crawler

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// AnchorParser extracts anchor tags from HTML content
type AnchorParser struct{}

// ParseAnchors extracts anchor tags from HTML content using goquery library
func (a *AnchorParser) Parse(html string) ([]string, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return nil, err
	}

	var anchors []string
	doc.Find("a").Each(func(_ int, s *goquery.Selection) {
		href, ok := s.Attr("href")
		if !ok {
			return
		}
		anchors = append(anchors, href)
	})

	return anchors, nil
}
