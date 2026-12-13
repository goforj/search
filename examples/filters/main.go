// Command filters demonstrates filtering and sorting.
package main

import (
	"context"
	"fmt"
	"log"

	"goforj.dev/search"
	"goforj.dev/search/examples/internal/catalog"
)

// main demonstrates filter and sort results.
// @readme Filter and sort results
// @api search.Selection.Where search.Selection.LessThan search.Selection.Asc search.Selection.Limit search.Selection.Get
func main() {
	if err := run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

// run finds the cheapest kitchen product below the price limit.
func run(ctx context.Context) error {
	index, closeIndex, err := catalog.Open(ctx)
	if err != nil {
		return err
	}
	defer closeIndex()

	products := search.Typed[catalog.Product](index)
	// snippet:start
	result, err := products.Where("category", "kitchen").
		LessThan("price", 1500).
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
	// 2

	// snippet:end
	return nil

	// Output:
	// two
	// 2
}
