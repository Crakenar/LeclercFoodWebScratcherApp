package main

import (
	"LeclercFoodWebScratcherApp/scraper"
	"LeclercFoodWebScratcherApp/utils"
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx      context.Context
	maxPages int
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{
		maxPages: 100,
	}
}

func (a *App) GetMaxPages() int {
	return a.maxPages
}

// SetMaxPages allows updating the max pages value
func (a *App) SetMaxPages(pages int) {
	a.maxPages = pages
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
}

func (a *App) ScapsLeclercData() {
	concurrency := 10

	progressCallback := func() {
		// Emit progress event to frontend
		runtime.EventsEmit(a.ctx, "scraping:progress")
	}

	allProducts, err := scraper.ScrapeAllPagesConcurrent(a.maxPages, concurrency, progressCallback)
	if err != nil {
		// log.Fatalf("Error scraping: %v\n", err)
	}
	if err != nil {
		// log.Fatalf("Error scraping: %v\n", err)
	}

	// Print summary
	// totalPages := 0
	// if len(allProducts) > 0 {
	// 	totalPages = allProducts[len(allProducts)-1].Page
	// }
	// utils.PrintSummary(allProducts, totalPages)

	utils.SaveToCSV(allProducts, "test.csv")
}

func (a *App) DownloadCSV() string {
	// Return the absolute path to the CSV file
	absPath, _ := filepath.Abs("test.csv")

	// Open save dialog
	savePath, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		DefaultFilename: "leclerc-prices.csv",
		Title:           "Save Price Data",
	})

	if err != nil || savePath == "" {
		return ""
	}

	// Copy file to selected location
	input, _ := os.ReadFile(absPath)
	os.WriteFile(savePath, input, 0644)

	return savePath
}
