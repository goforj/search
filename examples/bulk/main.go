// Command bulk demonstrates bulk mutation visibility.
package main

import (
	"context"
	"fmt"
	"log"

	"goforj.dev/search"
	"goforj.dev/search/driver/blevesearch"
)

// main demonstrates inspect bulk visibility.
// @readme Inspect bulk visibility
// @api search.Index.Bulk search.DeleteMutation search.BulkResult search.BulkOutcome search.ItemResult
func main() {
	if err := run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

// run deletes two catalog items and reports their outcomes.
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
	first, err := search.DeleteMutation("one")
	if err != nil {
		return err
	}
	second, err := search.DeleteMutation("two")
	if err != nil {
		return err
	}
	batch, err := index.Bulk(ctx, []search.Mutation{first, second})
	if err != nil {
		return err
	}
	outcome, err := index.Wait(ctx, batch.Receipt)
	if err != nil {
		return err
	}
	if outcome.State != search.OutcomeSucceeded {
		return outcome.Error
	}
	if outcome.Bulk == nil {
		return fmt.Errorf("missing bulk outcome")
	}
	for _, item := range outcome.Bulk.Items {
		fmt.Println(item.ID, item.Status)
		// one succeeded
		// two succeeded
	}

	// snippet:end
	return nil

	// Output:
	// one succeeded
	// two succeeded
}
