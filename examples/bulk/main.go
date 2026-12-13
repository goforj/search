// Command bulk demonstrates bulk mutation visibility.
package main

import (
	"context"
	"fmt"
	"log"

	"goforj.dev/search"
	"goforj.dev/search/examples/internal/catalog"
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
	index, closeIndex, err := catalog.Open(ctx)
	if err != nil {
		return err
	}
	defer closeIndex()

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
