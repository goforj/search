// Command receipts demonstrates waiting separately for an accepted write.
package main

import (
	"context"
	"fmt"
	"log"

	"goforj.dev/search"
	"goforj.dev/search/driver/blevesearch"
)

// main runs the example with an isolated in-memory index.
// @readme Wait for a previously submitted document to become searchable
// @api search.Collection.Index search.Upsert search.Index.Wait search.Outcome search.OutcomeSucceeded
func main() {
	if err := run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

// run keeps the receipt so the caller can choose when to wait for visibility.
func run(ctx context.Context) error {
	products, err := search.Define[map[string]string]("products").Text("title").Open(ctx, blevesearch.NewMemory)
	if err != nil {
		return err
	}
	defer products.Close()

	// snippet:start
	index := products.Index()
	receipt, err := search.Upsert(ctx, index, "mug-1", map[string]string{"title": "Blue mug"})
	if err != nil {
		return err
	}
	outcome, err := index.Wait(ctx, receipt)
	if err != nil {
		return err
	}
	if outcome.State != search.OutcomeSucceeded {
		return outcome.Error
	}
	fmt.Println("Blue mug is searchable")
	// Blue mug is searchable
	// snippet:end
	return nil

	// Output:
	// Blue mug is searchable
}
