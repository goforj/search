// Command expressions combines alternatives with an integer bound.
package main

import (
	"context"
	"fmt"
	"log"

	"goforj.dev/search"
	"goforj.dev/search/examples/internal/catalog"
)

// main runs the compound filter against the sample catalog.
// @readme Combine alternative categories with a price ceiling
// @api search.Selection.WhereIn search.Selection.LessThan search.Selection.Asc search.Selection.Limit search.Selection.Get
func main() {
	if err := run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

// run finds the cheapest product in either category below the price limit.
func run(ctx context.Context) error {
	index, closeIndex, err := catalog.Open(ctx)
	if err != nil {
		return err
	}
	defer closeIndex()

	products := search.Typed[catalog.Product](index)
	// snippet:start
	result, err := products.WhereIn("category", "kitchen", "books").
		LessThan("price", 3000).
		Asc("price").
		Limit(1).
		Get(ctx)
	if err != nil {
		return err
	}
	for _, hit := range result.Hits {
		fmt.Println(hit.ID)
		// two
	}
	fmt.Println(result.Total.Value)
	// 3

	// snippet:end
	return nil

	// Output:
	// two
	// 3
}
