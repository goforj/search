// Command facets demonstrates term facet counts.
package main

import (
	"context"
	"fmt"
	"log"

	"goforj.dev/search"
	"goforj.dev/search/examples/internal/catalog"
)

// main demonstrates count facets before pagination.
// @readme Count facets before pagination
// @api search.Selection.Facet search.FacetResult search.Bucket search.Value.Keyword
func main() {
	if err := run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

// run counts products in each category before applying the page limit.
func run(ctx context.Context) error {
	index, closeIndex, err := catalog.Open(ctx)
	if err != nil {
		return err
	}
	defer closeIndex()

	products := search.Typed[catalog.Product](index)
	// snippet:start
	result, err := products.Facet("category").Limit(1).Get(ctx)
	if err != nil {
		return err
	}
	for _, facet := range result.Facets {
		for _, bucket := range facet.Buckets {
			value, _ := bucket.Value.Keyword()
			fmt.Println(value, bucket.Count)
			// kitchen 2
			// books 1
		}
	}

	// snippet:end
	return nil

	// Output:
	// kitchen 2
	// books 1
}
