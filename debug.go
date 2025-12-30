package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/chromedp/chromedp"
)

func main() {
	// Create context with visible browser
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", false),
	)

	allocCtx, cancel := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancel()

	ctx, cancel := chromedp.NewContext(allocCtx)
	defer cancel()

	ctx, cancel = context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	var html string

	err := chromedp.Run(ctx,
		chromedp.Navigate("https://www.slidesdownloader.co/"),
		chromedp.Sleep(3*time.Second),
		chromedp.OuterHTML("body", &html),
	)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("=== PAGE HTML ===")
	fmt.Println(html)

	// Keep browser open for manual inspection
	fmt.Println("\nBrowser is open. Check the page manually, then press Ctrl+C")
	time.Sleep(60 * time.Second)
}
