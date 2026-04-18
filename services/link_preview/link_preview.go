package link_preview

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"golang.org/x/net/html"
)

type LinkPreview struct {
	Url         string `json:"url"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Image       string `json:"image"`
	SiteName    string `json:"site_name"`
}

func ExtractURLs(text string) []string {
	urlRegex := regexp.MustCompile(`(https?://[^\s]+)`)
	matches := urlRegex.FindAllString(text, -1)
	
	uniqueURLs := make(map[string]bool)
	for _, match := range matches {
		uniqueURLs[match] = true
	}
	
	var urls []string
	for u := range uniqueURLs {
		urls = append(urls, u)
	}
	
	return urls
}

func GetLinkPreview(urlStr string) (*LinkPreview, error) {
	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	
	resp, err := client.Get(urlStr)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch URL: %w", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}
	
	doc, err := html.Parse(strings.NewReader(string(body)))
	if err != nil {
		return nil, fmt.Errorf("failed to parse HTML: %w", err)
	}
	
	preview := &LinkPreview{
		Url: urlStr,
	}
	
	extractMetaTags(doc, preview)
	
	if preview.Title == "" {
		preview.Title = extractTitle(doc)
	}
	
	if preview.Image != "" {
		preview.Image = resolveRelativeURL(urlStr, preview.Image)
	}
	
	return preview, nil
}

func extractMetaTags(n *html.Node, preview *LinkPreview) {
	if n.Type == html.ElementNode && n.Data == "meta" {
		var property, content string
		for _, attr := range n.Attr {
			if attr.Key == "property" || attr.Key == "name" {
				property = attr.Val
			}
			if attr.Key == "content" {
				content = attr.Val
			}
		}
		
		switch property {
		case "og:title", "twitter:title":
			if preview.Title == "" {
				preview.Title = content
			}
		case "og:description", "twitter:description", "description":
			if preview.Description == "" {
				preview.Description = content
			}
		case "og:image", "twitter:image":
			if preview.Image == "" {
				preview.Image = content
			}
		case "og:site_name":
			preview.SiteName = content
		}
	}
	
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		extractMetaTags(c, preview)
	}
}

func extractTitle(n *html.Node) string {
	if n.Type == html.ElementNode && n.Data == "title" {
		if n.FirstChild != nil {
			return n.FirstChild.Data
		}
	}
	
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		title := extractTitle(c)
		if title != "" {
			return title
		}
	}
	
	return ""
}

func resolveRelativeURL(baseURL string, relativeURL string) string {
	base, err := url.Parse(baseURL)
	if err != nil {
		return relativeURL
	}
	
	rel, err := url.Parse(relativeURL)
	if err != nil {
		return relativeURL
	}
	
	return base.ResolveReference(rel).String()
}
