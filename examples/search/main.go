// Command search demonstrates typed document search.
package main

import (
	"context"
	"fmt"
	"log"

	"goforj.dev/search"
	"goforj.dev/search/examples/internal/catalog"
)

// main demonstrates search typed documents.
// @readme Search an existing index
// @api search.Typed search.Selection.Search search.Page search.HitOf
func main() {
	if err := run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

// run decodes matching documents into Go values.
func run(ctx context.Context) error {
	index, closeIndex, err := catalog.Open(ctx)
	if err != nil {
		return err
	}
	defer closeIndex()

	// snippet:start
	products := search.Typed[catalog.Product](index)
	page, err := products.Search(ctx, "blue mug")
	if err != nil {
		return err
	}
	for _, hit := range page.Hits {
		fmt.Println(hit.Value.Title)
		// Blue mug
	}
	fmt.Println(page.Total.Value)
	// 1

	// snippet:end
	return nil

	// Output:
	// Blue mug
	// 1
}
