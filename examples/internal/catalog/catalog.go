// Package catalog provides an isolated product index for the runnable examples.
package catalog

import (
	"context"

	"goforj.dev/search"
	"goforj.dev/search/driver/blevesearch"
)

// Product keeps document identity separate from searchable fields.
type Product struct {
	Title    string `json:"title"`
	Category string `json:"category"`
	Price    int    `json:"price"`
}

// Open creates a fresh catalog so each example can modify its own products.
func Open(ctx context.Context) (*search.Index, func() error, error) {
	schema := search.Define[Product]("products").
		Text("title").
		Keyword("category", search.Faceted).
		Integer("price", search.Sortable)
	index, closeIndex, err := blevesearch.NewMemory(ctx, schema.Definition)
	if err != nil {
		return nil, nil, err
	}
	products := search.Typed[Product](index)
	for _, item := range []struct {
		id      search.DocumentID
		product Product
	}{
		{"one", Product{"Blue mug", "kitchen", 1200}},
		{"two", Product{"Red mug", "kitchen", 900}},
		{"three", Product{"Go guide", "books", 2500}},
	} {
		if err := products.UpsertAndWait(ctx, item.id, item.product); err != nil {
			_ = closeIndex()
			return nil, nil, err
		}
	}
	return index, closeIndex, nil
}
