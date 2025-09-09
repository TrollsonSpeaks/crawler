package main

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"sync"
	"time"
)

func main() {
	// Get command line arguments (excluding the program name)
	args := os.Args[1:]
	
	// Check if we have exactly 3 arguments
	if len(args) < 3 {
		fmt.Println("not enough arguments provided")
		fmt.Println("usage: crawler <URL> <maxConcurrency> <maxPages>")
		os.Exit(1)
	}
	
	if len(args) > 3 {
		fmt.Println("too many arguments provided")
		fmt.Println("usage: crawler <URL> <maxConcurrency> <maxPages>")
		os.Exit(1)
	}
	
	// Parse arguments
	rawBaseURL := args[0]
	
	maxConcurrency, err := strconv.Atoi(args[1])
	if err != nil {
		fmt.Printf("Error parsing maxConcurrency: %v\n", err)
		fmt.Println("maxConcurrency must be a positive integer")
		os.Exit(1)
	}
	
	maxPages, err := strconv.Atoi(args[2])
	if err != nil {
		fmt.Printf("Error parsing maxPages: %v\n", err)
		fmt.Println("maxPages must be a positive integer")
		os.Exit(1)
	}
	
	// Validate arguments
	if maxConcurrency < 1 {
		fmt.Println("maxConcurrency must be at least 1")
		os.Exit(1)
	}
	
	if maxPages < 1 {
		fmt.Println("maxPages must be at least 1")
		os.Exit(1)
	}
	
	// Parse the base URL
	baseURL, err := url.Parse(rawBaseURL)
	if err != nil {
		fmt.Printf("Error parsing base URL: %v\n", err)
		os.Exit(1)
	}
	
	// Print the starting message
	fmt.Printf("starting crawl of: %s\n", rawBaseURL)
	fmt.Printf("max concurrency: %d\n", maxConcurrency)
	fmt.Printf("max pages: %d\n", maxPages)
	
	// Create the config struct
	cfg := &config{
		pages:              make(map[string]PageData),
		baseURL:            baseURL,
		mu:                 &sync.Mutex{},
		concurrencyControl: make(chan struct{}, maxConcurrency),
		wg:                 &sync.WaitGroup{},
		maxPages:           maxPages,
	}
	
	// Start timing
	start := time.Now()
	
	// Start crawling!
	cfg.wg.Add(1)
	go cfg.crawlPage(rawBaseURL)
	
	// Wait for all goroutines to complete
	cfg.wg.Wait()
	
	// Calculate duration
	duration := time.Since(start)
	
	// Print crawl summary
	fmt.Printf("\nCrawl completed in %v\n", duration)
	fmt.Printf("Found %d unique pages\n", len(cfg.pages))
	
	// Export to CSV
	fmt.Println("Writing CSV report...")
	err = writeCSVReport(cfg.pages, "report.csv")
	if err != nil {
		fmt.Printf("Error writing CSV report: %v\n", err)
		os.Exit(1)
	}
	
	fmt.Println("CSV report saved to report.csv")
	
	// Print summary of what was crawled (one line per page as required)
	fmt.Println("\nPages crawled:")
	for normalizedURL := range cfg.pages {
		fmt.Printf("- %s\n", normalizedURL)
	}
}
