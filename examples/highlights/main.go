// Command highlights demonstrates structured highlights.
package main

import (
	"context"
	"fmt"
	"html"
	"log"

	"goforj.dev/search"
	"goforj.dev/search/examples/internal/catalog"
)

// main demonstrates escape structured highlights.
// @readme Escape structured highlights
// @api search.Selection.Highlight search.Fragment search.Segment
func main() {
	if err := run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

// run prints escaped HTML for matching title fragments.
func run(ctx context.Context) error {
	index, closeIndex, err := catalog.Open(ctx)
	if err != nil {
		return err
	}
	defer closeIndex()

	products := search.Typed[catalog.Product](index)
	// snippet:start
	result, err := products.Highlight("title").Search(ctx, "blue")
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
