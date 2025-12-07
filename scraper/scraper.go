package scraper

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/chromedp/chromedp"
)

// ScrapePage scrapes a single page and returns products
func ScrapePage(ctx context.Context, pageNum int) ([]Product, error) {
	var html string
	var products []Product

	url := fmt.Sprintf("https://www.e.leclerc/cat/nos-produits-marque-repere?page=%d&code=NAVIGATION_nos-produits-marque-repere", pageNum)
	err := chromedp.Run(ctx,
		chromedp.Navigate(url),
		chromedp.WaitVisible("div.product", chromedp.ByQuery),
		chromedp.OuterHTML("body", &html),
	)
	if err != nil {
		return products, fmt.Errorf("error on page %d: %v", pageNum, err)
	}

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return products, fmt.Errorf("parse error on page %d: %v", pageNum, err)
	}

	doc.Find("div.product").Each(func(i int, s *goquery.Selection) {
		productName := strings.TrimSpace(s.Find("a.product-label").Text())
		priceUnit := strings.TrimSpace(s.Find("div.price-unit").Text())
		priceCents := strings.TrimSpace(s.Find("span.price-cents").Text())
		productLink, _ := s.Find("a.product-top").Attr("href")

		fullPrice := priceUnit + priceCents + " €"

		product := Product{
			Name:       productName,
			Price:      fullPrice,
			PriceUnit:  priceUnit,
			PriceCents: priceCents,
			Link:       productLink,
			Page:       pageNum,
		}

		products = append(products, product)
	})

	fmt.Printf("Found %d products on page %d\n", len(products), pageNum)
	return products, nil
}

// ScrapeAllPages scrapes all pages until no products are found
func ScrapeAllPages(ctx context.Context, maxPages int) ([]Product, error) {
	var allProducts []Product
	page := 1

	for {
		products, err := ScrapePage(ctx, page)
		if err != nil {
			return allProducts, fmt.Errorf("error scraping page %d: %v", page, err)
		}

		if len(products) == 0 {
			fmt.Printf("\nNo products found on page %d. Finished scraping.\n", page)
			break
		}

		allProducts = append(allProducts, products...)

		page++

		if page > maxPages {
			fmt.Printf("\nReached maximum page limit of %d\n", maxPages)
			break
		}

		time.Sleep(1 * time.Second)
	}

	return allProducts, nil
}

// ScrapeAllPagesConcurrent scrapes all pages with concurrency limit
func ScrapeAllPagesConcurrent(maxPages int, concurrency int, progressCallback func()) ([]Product, error) {
	// First, determine the actual number of pages
	// For now, we'll try scraping until we get empty results

	// Channel to limit concurrent requests
	semaphore := make(chan struct{}, concurrency)

	// Channel to collect results
	results := make(chan PageResult, maxPages)

	// WaitGroup to wait for all goroutines
	var wg sync.WaitGroup

	// Start scraping pages
	for page := 1; page <= maxPages; page++ {
		wg.Add(1)

		go func(pageNum int) {
			defer wg.Done()

			// Acquire semaphore (blocks if 5 goroutines are already running)
			semaphore <- struct{}{}
			defer func() { <-semaphore }() // Release semaphore

			// Create a new context for each page
			ctx, cancel := chromedp.NewContext(context.Background())
			defer cancel()

			ctx, cancel = context.WithTimeout(ctx, 2*time.Minute)
			defer cancel()

			products, err := ScrapePage(ctx, pageNum)

			results <- PageResult{
				Products: products,
				Page:     pageNum,
				Error:    err,
			}
			if progressCallback != nil {
				progressCallback()
			}
		}(page)
	}

	// Close results channel after all goroutines complete
	go func() {
		wg.Wait()
		close(results)
	}()

	// Collect all results
	pageResults := make(map[int][]Product)
	var errors []error

	for result := range results {
		if result.Error != nil {
			errors = append(errors, fmt.Errorf("page %d: %v", result.Page, result.Error))
			continue
		}

		// Stop if no products found
		if len(result.Products) == 0 {
			fmt.Printf("No products on page %d, stopping\n", result.Page)
			break
		}

		pageResults[result.Page] = result.Products
	}

	// Sort results by page number and combine
	var allProducts []Product
	for page := 1; page <= maxPages; page++ {
		if products, exists := pageResults[page]; exists {
			allProducts = append(allProducts, products...)
		} else {
			// If a page is missing, stop (we've reached the end)
			break
		}
	}

	if len(errors) > 0 {
		fmt.Printf("\nEncountered %d errors during scraping\n", len(errors))
		for _, err := range errors {
			fmt.Println(err)
		}
	}

	return allProducts, nil
}
