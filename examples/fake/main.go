// Command fake demonstrates testing application search.
package main

import (
	"context"
	"fmt"
	"log"

	"goforj.dev/search"
	"goforj.dev/search/searchfake"
)

// main demonstrates application testing with an explicitly scripted backend.
// @readme Test an application service
// @api search.Query search.Index.Search search.Definition search.NewIndex searchfake.New searchfake.Backend.QueueSearch searchfake.Backend.Calls search.Result search.Total search.TotalExact
func main() {
	if err := run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

// run queries a scripted backend and prints the recorded call.
func run(ctx context.Context) error {
	// snippet:start
	backend := searchfake.New()
	backend.QueueSearch(search.Result{Total: search.Total{Value: 3, Relation: search.TotalExact}}, nil)
	index, err := search.NewIndex(backend, search.Definition{
		Name:   "products",
		Fields: []search.Field{{Name: "title", Type: search.TextField, Searchable: true}},
	})
	if err != nil {
		return err
	}
	result, err := index.Search(ctx, search.Query{Text: "mug"})
	if err != nil {
		return err
	}
	for _, call := range backend.Calls() {
		fmt.Println(result.Total.Value, call.Kind)
		// 3 search
	}

	// snippet:end
	return nil

	// Output:
	// 3 search
}
