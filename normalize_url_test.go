package main

import (
	"testing"
	"reflect"
)

func TestNormalizeURL(t *testing.T) {
	tests := []struct {
		name          string
		inputURL      string
		expected      string
	}{
		{
			name:     "remove https scheme",
			inputURL: "https://blog.boot.dev/path",
			expected: "blog.boot.dev/path",
		},
		{
			name:     "remove http scheme",
			inputURL: "http://blog.boot.dev/path",
			expected: "blog.boot.dev/path",
		},
		{
			name:     "remove trailing slash",
			inputURL: "https://blog.boot.dev/path/",
			expected: "blog.boot.dev/path",
		},
		{
			name:     "handle root path",
			inputURL: "https://blog.boot.dev/",
			expected: "blog.boot.dev",
		},
		{
			name:     "handle root path without slash",
			inputURL: "https://blog.boot.dev",
			expected: "blog.boot.dev",
		},
		{
			name:     "handle multiple slashes",
			inputURL: "https://blog.boot.dev//path//to//page/",
			expected: "blog.boot.dev/path/to/page",
		},
		{
			name:     "convert to lowercase",
			inputURL: "https://BLOG.BOOT.DEV/PATH",
			expected: "blog.boot.dev/path",
		},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual, err := normalizeURL(tc.inputURL)
			if err != nil {
				t.Errorf("Test %v - '%s' FAIL: unexpected error: %v", i, tc.name, err)
				return
			}
			if actual != tc.expected {
				t.Errorf("Test %v - %s FAIL: expected URL: %v, actual: %v", i, tc.name, tc.expected, actual)
			}
		})
	}
}

func TestGetURLsFromHTML(t *testing.T) {
	tests := []struct {
		name        string
		inputBody   string
		inputURL    string
		expected    []string
	}{
		{
			name:      "absolute and relative URLS",
			inputURL:  "https://blog.boot.dev",
			inputBody: `<html><body><a href="/path/one"><span>Boot.dev</span></a><a href="https://other.com/path/one"><span>Boot.dev</span></a></body></html>`,
			expected: []string{"https://blog.boot.dev/path/one", "https://other.com/path/one"},
		},
		{
			name:       "relative URLs only",
			inputURL:   "https://example.com",
			inputBody: `<html><body><a href="/about">About</a><a href="/contact">Contact</a><a href="/blog">Blog</a></body></html>`,
			expected: []string{"https://example.com/about", "https://example.com/contact", "https://example.com/blog"},
		},
		{
			name:       "absolute URLs only",
			inputURL:   "https://example.com",
			inputBody: `<html><body><a href="https://google.com">Google</a><a href="https://github.com">GitHub</a></body></html>`,
			expected: []string{"https://google.com", "https://github.com"},
		},
		{
			name:       "no links",
			inputURL:   "https://example.com",
			inputBody: `<html><body><p>This is just text with no links</p><div>More content</div></body></html>`,
			expected: []string{},
		},
		{
			name:        "mixed valid links",
			inputURL:    "https://blog.example.com",
			inputBody: `<html><body><a href="/posts/first">First Post</a><a href="https://external.com/page">External</a><a href="/posts/second">Second Post</a></body></html>`,
			expected: []string{"https://blog.example.com/posts/first", "https://external.com/page", "https://blog.example.com/posts/second"},
		},
		{
			name:       "empty HTML",
			inputURL:   "https://example.com",
			inputBody: "",
			expected: []string{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual, err := getURLsFromHTML(tc.inputBody, tc.inputURL)
			if err != nil {
				t.Errorf("getURLsFromHTML() error = %v", err)
				return
			}
			if !reflect.DeepEqual(actual, tc.expected) {
				t.Errorf("getURLsFromHTML() = %v, expected %v", actual, tc.expected)		
			}
		})
	}
}

func TestGetH1FromHTML(t *testing.T) {
	tests := []struct {
		name       string
		inputHTML  string
		expected   string
	}{
		{
			name:        "basic h1 tag",
			inputHTML:   "<html><body><h1>Test Title</h1></body></html>",
			expected:    "Test Title",
		},
		{
			name:        "h1 with nested elements",
			inputHTML:   "<html><body><h1>Welcome to <span>Boot.dev</span></h1></body></html>",
			expected:    "Welcome to Boot.dev",
		},
		{
			name:        "no h1 tag",
			inputHTML:   "<html><body><h2>Not an h1</h2><p>Just a paragraph</p></body></html>",
			expected:    "",
		},
		{
			name:        "multiple h1 tags",
			inputHTML:   "<html><body><h1>First Title</h1><h1>Second Title</h1></body></html>",
			expected:    "First Title",
		},
		{
			name:        "empty h1 tag",
			inputHTML:   "<html><body><h1></h1></body></html>",
			expected:    "",
		},
		{
			name:        "empty HTML",
			inputHTML:   "",
			expected:    "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := getH1FromHTML(tc.inputHTML)
			if actual != tc.expected {
				t.Errorf("expected %q, got %q", tc.expected, actual)
			}
		})
	}
}

func TestGetFirstParagraphFromHTML(t *testing.T) {
	tests := []struct {
		name      string
		inputHTML string
		expected  string
	}{
		{
			name:        "main tag priority",
			inputHTML:   "<html><body><p>Outside paragraph.</p><main><p>Main paragraph.</p></main></body></html>",
			expected:    "Main paragraph.",
		},
		{
			name:        "no main tag - use first p",
			inputHTML:   "<html><body><p>First paragraph.</p><p>Second paragraph.</p></body></html>",
			expected:    "First paragraph.",
		},
		{
			name:        "no paragraphs",
			inputHTML:   "<html><body><h1>Just a title</h1><div>Some content</div></body></html>",
			expected:    "",
		},
		{
			name:        "empty main tag",
			inputHTML:   "<html><body><p>Outside paragraph.<p><main></main></body></html>",
			expected:    "Outside paragraph.",
		},
		{
			name:        "paragraph with nested elements",
			inputHTML:   "<html><body><main><p>Learn to code by <strong>building</strong> real projects.</p></main></body></html>",
			expected:    "Learn to code by building real projects.",
		},
		{
			name:        "empty HTML",
			inputHTML:   "",
			expected:    "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := getFirstParagraphFromHTML(tc.inputHTML)
			if actual != tc.expected {
				t.Errorf("expected %q, got %q", tc.expected, actual)
			}
		})
	}
}

func TestExtractPageData(t *testing.T) {
	tests := []struct {
		name      string
		inputHTML string
		inputURL  string
		expected  PageData
	}{
		{
			name:     "basic page data extraction",
			inputURL: "https://blog.boot.dev",
			inputHTML: `<html><body>
				<h1>Test Title</h1>
				<p>This is the first paragraph.</p>
				<a href="/link1">Link 1</a>
				<img src="/image1.jpg" alt="Image 1">
			</body></html>`,
			expected: PageData{
				URL:            "https://blog.boot.dev",
				H1:             "Test Title",
				FirstParagraph: "This is the first paragraph.",
				OutgoingLinks:  []string{"https://blog.boot.dev/link1"},
				ImageURLs:      []string{"https://blog.boot.dev/image1.jpg"},
			},
		},
		{
			name:     "complex page with main tag",
			inputURL: "https://example.com",
			inputHTML: `<html><body>
				<h1>Welcome to Example</h1>
				<p>Outside paragraph.</p>
				<main>
					<p>Main content paragraph.</p>
					<a href="/about">About</a>
					<a href="https://external.com">External</a>
				</main>
				<img src="/logo.png" alt="Logo">
				<img src="https://cdn.example.com/banner.jpg" alt="Banner">
			</body></html>`,
			expected: PageData{
				URL:            "https://example.com",
				H1:             "Welcome to Example",
				FirstParagraph: "Main content paragraph.",
				OutgoingLinks:  []string{"https://example.com/about", "https://external.com"},
				ImageURLs:      []string{"https://example.com/logo.png", "https://cdn.example.com/banner.jpg"},
			},
		},
		{
			name:     "page with no content",
			inputURL: "https://empty.com",
			inputHTML: `<html><body></body></html>`,
			expected: PageData{
				URL:            "https://empty.com",
				H1:             "",
				FirstParagraph: "",
				OutgoingLinks:  []string{},
				ImageURLs:      []string{},
			},
		},
		{
			name:     "page with multiple elements",
			inputURL: "https://blog.example.com",
			inputHTML: `<html><body>
				<h1>Blog Post Title</h1>
				<main>
					<p>This is the main content of the blog post.</p>
					<p>This is the second paragraph.</p>
				</main>
				<a href="/post1">Post 1</a>
				<a href="/post2">Post 2</a>
				<a href="https://other-blog.com">Other Blog</a>
				<img src="/thumbnail.jpg" alt="Thumbnail">
			</body></html>`,
			expected: PageData{
				URL:            "https://blog.example.com",
				H1:             "Blog Post Title",
				FirstParagraph: "This is the main content of the blog post.",
				OutgoingLinks:  []string{"https://blog.example.com/post1", "https://blog.example.com/post2", "https://other-blog.com"},
				ImageURLs:      []string{"https://blog.example.com/thumbnail.jpg"},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := extractPageData(tc.inputHTML, tc.inputURL)
			if !reflect.DeepEqual(actual, tc.expected) {
				t.Errorf("extractPageData() = %+v, expected %+v", actual, tc.expected)
			}
		})
	}
}
