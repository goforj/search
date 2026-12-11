// Command highlights demonstrates structured highlights.
package main

import (
	"context"
	"fmt"
	"html"
	"log"

	"goforj.dev/search"
	"goforj.dev/search/driver/blevesearch"
)

// main demonstrates escape structured highlights.
// @readme Escape structured highlights
// @api search.Highlight search.Fragment search.Segment
func main() {
	if err := run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

// run prints escaped HTML for matching title fragments.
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
	result, err := index.Search(ctx, search.Query{Text: "blue", Highlight: []search.Highlight{{Field: "title"}}})
	if err != nil {
		return err
	}
	for _, hit := range result.Hits {
		for _, fragment := range hit.Highlights["title"] {
			for _, segment := range fragment.Segments {
				text := html.EscapeString(segment.Text)
				if segment.Matched {
					fmt.Print("<mark>" + text + "</mark>")
				} else {
					fmt.Print(text)
				}
			}
			fmt.Println()
			// <mark>Blue</mark> mug
		}
	}

	// snippet:end
	return nil

	// Output:
	// <mark>Blue</mark> mug
}
