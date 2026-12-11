// Command services demonstrates service driver construction.
package main

import (
	"fmt"
	"log"

	"goforj.dev/search/driver/elasticsearch"
	"goforj.dev/search/driver/meilisearch"
	"goforj.dev/search/driver/opensearch"
	"goforj.dev/search/driver/redissearch"
	"goforj.dev/search/driver/typesensesearch"
)

// main demonstrates lazy client construction without opening a connection.
// @readme Construct service drivers
// @api meilisearch.Driver meilisearch.Driver.Close typesensesearch.Driver typesensesearch.Driver.Close opensearch.Driver opensearch.Driver.Close elasticsearch.Driver elasticsearch.Driver.Close redissearch.Driver redissearch.Driver.Close meilisearch.New meilisearch.Config typesensesearch.New typesensesearch.Config opensearch.New opensearch.Config elasticsearch.New elasticsearch.Config redissearch.New redissearch.Config
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

// run constructs service clients without contacting a server.
func run() error {
	// snippet:start
	meili, err := meilisearch.New(meilisearch.Config{URL: "http://127.0.0.1:7700"})
	if err != nil {
		return err
	}
	defer meili.Close()
	typesense, err := typesensesearch.New(typesensesearch.Config{URL: "http://127.0.0.1:8108"})
	if err != nil {
		return err
	}
	defer typesense.Close()
	openSearch, err := opensearch.New(opensearch.Config{URL: "http://127.0.0.1:9200"})
	if err != nil {
		return err
	}
	defer openSearch.Close()
	elastic, err := elasticsearch.New(elasticsearch.Config{URL: "http://127.0.0.1:9200"})
	if err != nil {
		return err
	}
	defer elastic.Close()
	redis, err := redissearch.New(redissearch.Config{Addr: "127.0.0.1:6379"})
	if err != nil {
		return err
	}
	defer redis.Close()
	fmt.Println("Clients constructed without backend I/O")
	// Clients constructed without backend I/O

	// snippet:end
	return nil

	// Output:
	// Clients constructed without backend I/O
}
