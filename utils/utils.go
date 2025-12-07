package utils

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"

	"LeclercFoodWebScratcherApp/scraper"
)

// SaveToJSON saves products to a JSON file
func SaveToJSON(products []scraper.Product, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(products)
}

// SaveToCSV saves products to a CSV file
func SaveToCSV(products []scraper.Product, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header
	writer.Write([]string{"Name", "Price", "Link", "Page"})

	// Write data
	for _, product := range products {
		writer.Write([]string{
			product.Name,
			product.Price,
		})
	}

	return nil
}

// PrintSummary prints a summary of scraped products
func PrintSummary(products []scraper.Product, totalPages int) {
	fmt.Printf("\n=== SCRAPING COMPLETE ===\n")
	fmt.Printf("Total products scraped: %d\n", len(products))
	fmt.Printf("Total pages scraped: %d\n", totalPages)

	fmt.Println("\n=== First 5 Products ===")
	for i, product := range products {
		if i >= 5 {
			break
		}
		fmt.Printf("%d. %s - %s \n", i+1, product.Name, product.Price)
	}
}
