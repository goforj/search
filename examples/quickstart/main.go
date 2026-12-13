// Command quickstart demonstrates embedded indexing and search.
package main

import (
	"context"
	"fmt"
	"log"

	"goforj.dev/search"
	"goforj.dev/search/driver/blevesearch"
)

// Product stores catalog fields separately from the document ID.
type Product struct {
	Title    string `json:"title"`
	Category string `json:"category"`
}

// main demonstrates the complete embedded indexing and typed-query lifecycle.
// @readme Index and search a document
// @api blevesearch.NewMemory search.Define search.Schema.Text search.Schema.Keyword search.Schema.Open search.Collection.Close search.TypedIndex.UpsertAndWait search.Selection.Where search.Selection.Search
func main() {
	if err := run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

// run indexes a product and prints matching search results.
func run(ctx context.Context) error {
	// snippet:start
	products, err := search.Define[Product]("products").
		Text("title").
		Keyword("category").
		Open(ctx, blevesearch.NewMemory)
	if err != nil {
		return err
	}
	defer products.Close()

	product := Product{Title: "Blue mug", Category: "kitchen"}
	if err := products.UpsertAndWait(ctx, "mug-1", product); err != nil {
		return err
	}

	page, err := products.Where("category", "kitchen").Search(ctx, "blue mug")
	if err != nil {
		return err
	}
	for _, hit := range page.Hits {
		fmt.Println(hit.ID, hit.Value.Title)
		// mug-1 Blue mug
	}

	// snippet:end
	return nil

	// Output:
	// mug-1 Blue mug
}
