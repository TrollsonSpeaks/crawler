package main

import (
	"fmt"
	"sync"
	"net/http"
	"io"
	"github.com/PuerkitoBio/goquery"
	"golang.org/x/net/html"
	"net/url"
	"strings"
	"regexp"
)

type PageData struct {
	URL              string     `json:"url"`
	H1               string     `json:"h1"`
	FirstParagraph   string     `json:"first_paragraph"`
	OutgoingLinks    []string   `json:"outgoing_links"`
	ImageURLs        []string   `json:"image_urls"`
}

type config struct {
	pages                map[string]PageData
	baseURL              *url.URL
	mu                   *sync.Mutex
	concurrencyControl   chan struct{}
	wg                   *sync.WaitGroup
	maxPages             int
}

func (cfg *config) addPageVisit(normalizedURL string) (isFirst bool) {
	cfg.mu.Lock()
	defer cfg.mu.Unlock()

	if pageData, exists := cfg.pages[normalizedURL]; exists {
		_ = pageData

		return false
	}

	cfg.pages[normalizedURL] = PageData{
		URL: normalizedURL,
	}
	return true
}

func normalizeURL(inputURL string) (string, error) {
	parsedURL, err := url.Parse(inputURL)
	if err != nil {
		return "", err
	}

	host := strings.ToLower(parsedURL.Host)

	path := strings.ToLower(parsedURL.Path)

	re := regexp.MustCompile(`/+`)
	path = re.ReplaceAllString(path, "/")

	if len(path) > 1 && strings.HasSuffix(path, "/") {
		path = strings.TrimSuffix(path, "/")
	}

	if path == "/" {
		path = ""
	}

	normalized := host + path

	return normalized, nil
}

func getURLsFromHTML(htmlBody, rawBaseURL string) ([]string, error) {
	baseURL, err := url.Parse(rawBaseURL)
	if err != nil {
		return nil, err
	}

	htmlReader := strings.NewReader(htmlBody)

	doc, err := html.Parse(htmlReader)
	if err != nil {
		return nil, err
	}

	urls := []string{}

	urls = findLinks(doc, baseURL, urls)

	return urls, nil
}

func findLinks(n *html.Node, baseURL *url.URL, urls []string) []string {
	if n.Type == html.ElementNode && n.Data == "a" {
		for _, attr := range n.Attr {
			if attr.Key == "href" {
				parsedURL, err := url.Parse(attr.Val)
				if err != nil {
					continue
				}

				resolvedURL := baseURL.ResolveReference(parsedURL)

				urls = append(urls, resolvedURL.String())
				break
			}
		}
	}

	for child := n.FirstChild; child != nil; child = child.NextSibling {
		urls = findLinks(child, baseURL, urls)
	}

	return urls
}

func getH1FromHTML(html string) string {
	reader := strings.NewReader(html)

	doc, err := goquery.NewDocumentFromReader(reader)
	if err != nil {
		return ""
	}

	h1Text := doc.Find("h1").First().Text()

	return strings.TrimSpace(h1Text)
}

func getFirstParagraphFromHTML(html string) string {
	reader := strings.NewReader(html)

	doc, err := goquery.NewDocumentFromReader(reader)
	if err != nil {
		return ""
	}

	mainP := doc.Find("main p").First().Text()
	if strings.TrimSpace(mainP) != "" {
		return strings.TrimSpace(mainP)
	}

	firstP := doc.Find("p").First().Text()
	return strings.TrimSpace(firstP)
}
// Helper function to extract image URLs
func getImageURLsFromHTML(htmlBody, rawBaseURL string) ([]string, error) {
	baseURL, err := url.Parse(rawBaseURL)
	if err != nil {
		return nil, err
	}
	
	reader := strings.NewReader(htmlBody)
	doc, err := goquery.NewDocumentFromReader(reader)
	if err != nil {
		return nil, err
	}
	
	var imageURLs []string
	
	// Find all img tags and extract src attributes
	doc.Find("img").Each(func(i int, s *goquery.Selection) {
		src, exists := s.Attr("src")
		if exists {
			parsedURL, err := url.Parse(src)
			if err != nil {
				return // Skip invalid URLs
			}
			
			resolvedURL := baseURL.ResolveReference(parsedURL)
			imageURLs = append(imageURLs, resolvedURL.String())
		}
	})
	
	if imageURLs == nil {
		return []string{}, nil
	}
	
	return imageURLs, nil
}

// Main function that combines everything
func extractPageData(html, pageURL string) PageData {
	// Extract H1
	h1 := getH1FromHTML(html)
	
	// Extract first paragraph
	firstParagraph := getFirstParagraphFromHTML(html)
	
	// Extract outgoing links
	outgoingLinks, err := getURLsFromHTML(html, pageURL)
	if err != nil {
		outgoingLinks = []string{}
	}
	
	// Extract image URLs
	imageURLs, err := getImageURLsFromHTML(html, pageURL)
	if err != nil {
		imageURLs = []string{}
	}
	
	return PageData{
		URL:            pageURL,
		H1:             h1,
		FirstParagraph: firstParagraph,
		OutgoingLinks:  outgoingLinks,
		ImageURLs:      imageURLs,
	}
}

func getHTML(rawURL string) (string, error) {
	// Create a new HTTP request
	req, err := http.NewRequest("GET", rawURL, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}
	
	// Set a User-Agent header to identify our crawler
	req.Header.Set("User-Agent", "BootCrawler/1.0")
	
	// Create an HTTP client and make the request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close() // Always close the response body
	
	// Check if the status code indicates an error (400+)
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("HTTP error: %d %s", resp.StatusCode, resp.Status)
	}
	
	// Check if the content type is HTML
	contentType := resp.Header.Get("Content-Type")
	if !strings.Contains(strings.ToLower(contentType), "text/html") {
		return "", fmt.Errorf("content type is not HTML: %s", contentType)
	}
	
	// Read the response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}
	
	return string(body), nil
}

func (cfg *config) crawlPage(rawCurrentURL string) {
	// Ensure we signal completion and free up concurrency slot when done
	defer cfg.wg.Done()
	defer func() { <-cfg.concurrencyControl }()
	
	// Take a concurrency slot (this will block if channel is full)
	cfg.concurrencyControl <- struct{}{}
	
	// Check if we've reached the maximum number of pages
	cfg.mu.Lock()
	if len(cfg.pages) >= cfg.maxPages {
		cfg.mu.Unlock()
		return
	}
	cfg.mu.Unlock()
	
	// Parse the current URL
	currentURL, err := url.Parse(rawCurrentURL)
	if err != nil {
		fmt.Printf("Error parsing current URL %s: %v\n", rawCurrentURL, err)
		return
	}
	
	// Check if current URL is on the same domain as base URL
	if cfg.baseURL.Host != currentURL.Host {
		return // Skip external URLs silently for cleaner output
	}
	
	// Normalize the current URL
	normalizedURL, err := normalizeURL(rawCurrentURL)
	if err != nil {
		fmt.Printf("Error normalizing URL %s: %v\n", rawCurrentURL, err)
		return
	}
	
	// Check if this is the first time we've seen this page
	isFirst := cfg.addPageVisit(normalizedURL)
	if !isFirst {
		return // We've already crawled this page
	}
	
	// Print that we're crawling this page (required by assignment)
	fmt.Printf("Crawling: %s\n", rawCurrentURL)
	
	// Get the HTML from the current URL
	html, err := getHTML(rawCurrentURL)
	if err != nil {
		fmt.Printf("Error fetching HTML from %s: %v\n", rawCurrentURL, err)
		return
	}
	
	// Extract all page data
	pageData := extractPageData(html, rawCurrentURL)
	
	// Update the page data in our map
	cfg.mu.Lock()
	cfg.pages[normalizedURL] = pageData
	cfg.mu.Unlock()
	
	fmt.Printf("Successfully crawled %s - found %d links\n", normalizedURL, len(pageData.OutgoingLinks))
	
	// Recursively crawl each URL we found
	for _, foundURL := range pageData.OutgoingLinks {
		cfg.wg.Add(1) // Add to wait group before spawning goroutine
		go cfg.crawlPage(foundURL) // Launch new goroutine
	}
}
