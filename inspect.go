package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/chromedp/chromedp"
)

func main() {
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", false),
	)

	allocCtx, cancel := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancel()

	ctx, cancel := chromedp.NewContext(allocCtx)
	defer cancel()

	ctx, cancel = context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	var result string

	err := chromedp.Run(ctx,
		chromedp.Navigate("https://www.slidesdownloader.co/"),
		chromedp.Sleep(4*time.Second),

		// Get info about all inputs
		chromedp.Evaluate(`
			const inputs = Array.from(document.querySelectorAll('input'));
			JSON.stringify(inputs.map((inp, i) => ({
				index: i,
				type: inp.type,
				name: inp.name,
				id: inp.id,
				placeholder: inp.placeholder,
				className: inp.className,
				visible: inp.offsetParent !== null
			})));
		`, &result),
	)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("\n=== INPUT FIELDS ===")
	fmt.Println(result)

	fmt.Println("\n\nBrowser is open. Manually check:")
	fmt.Println("1. Where is the main input field?")
	fmt.Println("2. What placeholder text does it have?")
	fmt.Println("3. Try pasting a URL manually")
	fmt.Println("\nPress Ctrl+C when done inspecting...")
	time.Sleep(60 * time.Second)
}
