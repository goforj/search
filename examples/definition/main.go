// Command definition validates a product schema without opening a driver.
package main

import (
	"fmt"
	"log"

	"goforj.dev/search"
)

// main checks the schema before provisioning an index.
// @readme Declare a category facet and a required price for sorting
// @api search.Faceted search.Sortable search.Schema.Integer search.Definition.Validate
func main() {
	// snippet:start
	products := search.Define[map[string]any]("products").
		Text("title").
		Keyword("category", search.Faceted).
		Integer("price", search.Sortable)
	if err := products.Validate(); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Product schema is valid")
	// Product schema is valid
	// snippet:end

	// Output:
	// Product schema is valid
}
