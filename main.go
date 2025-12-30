package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
)

const (
	downloaderURL = "https://www.slidesdownloader.co/"
	waitTimeout   = 60 * time.Second
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go <links-file>")
		fmt.Println("Example: go run main.go links.txt")
		os.Exit(1)
	}

	linksFile := os.Args[1]
	links, err := readLinks(linksFile)
	if err != nil {
		log.Fatalf("Error reading links file: %v", err)
	}

	if len(links) == 0 {
		log.Fatal("No links found in file")
	}

	fmt.Printf("Found %d links to download\n", len(links))

	// Get current directory for downloads
	currentDir, err := os.Getwd()
	if err != nil {
		log.Fatalf("Error getting current directory: %v", err)
	}

	for i, link := range links {
		fmt.Printf("\n[%d/%d] Processing: %s\n", i+1, len(links), link)
		if err := downloadSlide(link, currentDir); err != nil {
			log.Printf("Error downloading %s: %v", link, err)
			continue
		}
		fmt.Printf("✓ Successfully downloaded\n")
		// Small delay between downloads
		time.Sleep(2 * time.Second)
	}

	fmt.Println("\n✓ All downloads completed!")
}

func readLinks(filename string) ([]string, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	lines := strings.Split(string(data), "\n")
	var links []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "#") {
			links = append(links, line)
		}
	}
	return links, nil
}

func downloadSlide(url string, downloadPath string) error {
	// Setup chrome options with ad blocking
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.DisableGPU,
		chromedp.NoSandbox,
		chromedp.Flag("headless", false), // Visible browser for debugging
		chromedp.Flag("disable-web-security", true),
		// Block ads
		chromedp.Flag("disable-popup-blocking", false),
		chromedp.UserDataDir(filepath.Join(downloadPath, ".chrome-data")),
	)

	allocCtx, cancel := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancel()

	ctx, cancel := chromedp.NewContext(allocCtx)
	defer cancel()

	ctx, cancel = context.WithTimeout(ctx, 120*time.Second)
	defer cancel()

	err := chromedp.Run(ctx,
		chromedp.Navigate(downloaderURL),
		chromedp.Sleep(4*time.Second),
	)

	if err != nil {
		return fmt.Errorf("failed to navigate: %w", err)
	}

	fmt.Printf("Entering URL: %s\n", url)

	// Use the correct selector: id="link"
	var inputValue string
	err = chromedp.Run(ctx,
		// Wait for the specific input field with id="link"
		chromedp.WaitVisible(`#link`, chromedp.ByQuery),
		chromedp.Sleep(500*time.Millisecond),

		// Click to focus
		chromedp.Click(`#link`, chromedp.ByQuery),

		// Clear and enter URL
		chromedp.Clear(`#link`, chromedp.ByQuery),
		chromedp.SendKeys(`#link`, url, chromedp.ByQuery),
		chromedp.Sleep(500*time.Millisecond),

		// Verify the value
		chromedp.Value(`#link`, &inputValue, chromedp.ByQuery),
	)

	if err != nil {
		return fmt.Errorf("failed to enter URL: %w", err)
	}

	fmt.Printf("✓ Input field value: %s\n", inputValue)

	fmt.Println("Clicking download button...")

	// Try specific selectors for the main download button (not in ads)
	// Using JavaScript click to avoid ad interference
	err = chromedp.Run(ctx,
		chromedp.Evaluate(`
			// Find the main form's submit button
			const form = document.querySelector('form');
			const button = form ? form.querySelector('button[type="submit"]') : null;
			if (button) {
				button.click();
				true;
			} else {
				// Fallback: find button with "Download" text that's not in an iframe
				const buttons = Array.from(document.querySelectorAll('button'));
				const downloadBtn = buttons.find(b => 
					b.textContent.toLowerCase().includes('download') && 
					!b.closest('iframe')
				);
				if (downloadBtn) {
					downloadBtn.click();
					true;
				} else {
					false;
				}
			}
		`, nil),
		chromedp.Sleep(5*time.Second),
	)

	if err != nil {
		return fmt.Errorf("failed to click download button: %w", err)
	}

	fmt.Println("Download button clicked, waiting for processing...")

	// Wait for modal/next page, then click final download button
	chromedp.Run(ctx,
		chromedp.Sleep(3*time.Second),
		// Click download button on the results page (not in ad)
		chromedp.Evaluate(`
			const buttons = Array.from(document.querySelectorAll('button'));
			const downloadBtn = buttons.find(b => 
				b.textContent.toLowerCase().includes('download') && 
				!b.closest('iframe')
			);
			if (downloadBtn) downloadBtn.click();
		`, nil),
		chromedp.Sleep(10*time.Second),
	)

	fmt.Println("Processing complete!")

	return nil
}
