// Command filters demonstrates filtering and sorting.
package main

import (
	"context"
	"fmt"
	"log"

	"goforj.dev/search"
	"goforj.dev/search/driver/blevesearch"
)

// main demonstrates filter and sort results.
// @readme Filter and sort results
// @api search.Index.Search search.Query search.Keyword search.Integer search.And search.Equal search.LessThan search.Sort search.Ascending
func main() {
	if err := run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

// run finds the cheapest kitchen product below the price limit.
func run(ctx context.Context) error {
	driver, err := blevesearch.Open(ctx, blevesearch.Config{Memory: true})
	if err != nil {
		return err
	}
	defer driver.Close()
	definition := search.Definition{
		Name: "products",
		Fields: []search.Field{
			{Name: "title", Type: search.TextField, Searchable: true},
			{Name: "category", Type: search.KeywordField, Filterable: true, Facetable: true},
			{Name: "price", Type: search.IntegerField, Required: true, Sortable: true, Filterable: true},
		},
	}
	if err := driver.CreateIndex(ctx, definition); err != nil {
		return err
	}
	index, err := search.NewIndex(driver, definition)
	if err != nil {
		return err
	}
	for _, product := range []struct {
		ID, Title, Category string
		Price               int
	}{
		{"one", "Blue mug", "kitchen", 1200},
		{"two", "Red mug", "kitchen", 900},
		{"three", "Go guide", "books", 2500},
	} {
		value := struct {
			Title    string `json:"title"`
			Category string `json:"category"`
			Price    int    `json:"price"`
		}{product.Title, product.Category, product.Price}
		receipt, err := search.Upsert(ctx, index, search.DocumentID(product.ID), value)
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
	}

	// snippet:start
	category, err := search.Keyword("kitchen")
	if err != nil {
		return err
	}
	maximum, err := search.Integer(1500)
	if err != nil {
		return err
	}
	result, err := index.Search(ctx, search.Query{
		Filter: search.And(search.Equal("category", category), search.LessThan("price", maximum)),
		Sort:   []search.Sort{{Field: "price", Direction: search.Ascending}},
		Limit:  1,
	})
	if err != nil {
		return err
	}
	for _, hit := range result.Hits {
		fmt.Println(hit.Document.ID)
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
