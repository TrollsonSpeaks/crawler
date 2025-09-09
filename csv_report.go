package main

import (
	"encoding/csv"
	"os"
	"strings"
)

func writeCSVReport(pages map[string]PageData, filename string) error {
	// Create the CSV file
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()
	
	// Create a CSV writer
	writer := csv.NewWriter(file)
	defer writer.Flush()
	
	// Write the header row
	header := []string{"page_url", "h1", "first_paragraph", "outgoing_link_urls", "image_urls"}
	if err := writer.Write(header); err != nil {
		return err
	}
	
	// Write data rows
	for _, pageData := range pages {
		// Join slices with semicolons
		outgoingLinks := strings.Join(pageData.OutgoingLinks, ";")
		imageURLs := strings.Join(pageData.ImageURLs, ";")
		
		// Create the row
		row := []string{
			pageData.URL,           // Use the full URL from PageData
			pageData.H1,
			pageData.FirstParagraph,
			outgoingLinks,
			imageURLs,
		}
		
		// Write the row
		if err := writer.Write(row); err != nil {
			return err
		}
	}
	
	return nil
}
