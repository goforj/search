// Command readme generates the README API index and tested examples from authoritative Go source.
package main

import (
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"strings"

	"goforj.dev/search/docs/gen"
)

// main reports a failed projection instead of leaving apparently successful stale documentation.
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run computes every replacement before writing the completed README.
func run() error {
	root, err := gen.Root()
	if err != nil {
		return err
	}
	symbols, err := gen.Symbols(root)
	if err != nil {
		return err
	}
	examples, err := gen.Examples(root)
	if err != nil {
		return err
	}
	api, err := apiMarkdown(symbols, examples)
	if err != nil {
		return err
	}
	var usage strings.Builder
	usage.WriteString("## Runnable examples\n\n")
	usage.WriteString("Run the quick start from the repository root with Go 1.25 or later.\n\n")
	usage.WriteString("```sh\ngo -C examples/quickstart run .\n```\n\n")
	usage.WriteString("Use `Get(ctx)` to return a page of filtered results or `Search(ctx, text)` to match text as well. You can reuse a selection across pages with `Offset` and `Limit`. For nested filters or custom facet names, pass a `search.Query` to `products.Query(ctx, query)`.\n\n")
	usage.WriteString("Replace `quickstart` with another example directory. The filtering, facet, highlight, typed search and bulk examples share a [three-product catalog](examples/internal/catalog/catalog.go). [Tests](examples/example_test.go) verify each program's output.\n\n")
	for _, example := range examples {
		fmt.Fprintf(&usage, "- [%s](examples/%s/main.go) (`%s`)\n", example.Title, example.Name, example.Name)
	}

	quickstart, err := quickStartMarkdown(examples)
	if err != nil {
		return err
	}
	path := filepath.Join(root, "README.md")
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	result, err := gen.Replace(string(data), "api", api)
	if err != nil {
		return err
	}
	result, err = gen.Replace(result, "examples", usage.String())
	if err != nil {
		return err
	}
	result, err = gen.Replace(result, "quickstart", quickstart)
	if err != nil {
		return err
	}
	drivers, err := gen.EvidenceMarkdown(root)
	if err != nil {
		return err
	}
	result, err = gen.Replace(result, "drivers", drivers)
	if err != nil {
		return err
	}
	badges, err := gen.TestBadges(root)
	if err != nil {
		return err
	}
	result, err = gen.Replace(result, "test-count", badges)
	if err != nil {
		return err
	}
	return os.WriteFile(path, []byte(result), 0644)
}

// quickStartMarkdown keeps the opening workflow identical to its executable standalone program.
func quickStartMarkdown(examples []gen.Example) (string, error) {
	for _, example := range examples {
		if example.Name == "quickstart" {
			var lines []string
			output := false
			for _, line := range strings.Split(string(example.Program), "\n") {
				trimmed := strings.TrimSpace(line)
				if trimmed == "// Output:" {
					for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
						lines = lines[:len(lines)-1]
					}
					output = true
				}
				if strings.HasPrefix(trimmed, "// @") || strings.HasPrefix(trimmed, "// snippet:") || (output && (strings.HasPrefix(trimmed, "//") || trimmed == "")) {
					continue
				}
				lines = append(lines, line)
			}
			formatted, err := format.Source([]byte(strings.Join(lines, "\n")))
			if err != nil {
				return "", fmt.Errorf("format quickstart: %w", err)
			}
			program := string(formatted)
			return "## Quick Start\n\nThis example opens an in-memory Bleve index. Use the returned collection to write and search products, then call `Close` to release the index.\n\n```go\n" + program + "```\n\nIf your application already manages an index, use [`search.Typed[Product](index)`](examples/search/main.go). The application still owns the index and closes it.\n", nil
		}
	}
	return "", fmt.Errorf("missing executable quickstart example")
}

// apiEntry groups application operations without exposing the full exported-symbol inventory.
type apiEntry struct {
	Group    string
	APIs     []string
	Examples []string
}

// applicationAPI keeps the README centered on the operations application services call.
var applicationAPI = []apiEntry{
	{"Construction", []string{"blevesearch.NewMemory", "search.Define", "search.Schema.Text", "search.Schema.Keyword", "search.Schema.Open", "search.Collection.Close", "search.Definition", "search.NewIndex"}, []string{"quickstart", "fake"}},
	{"Fields", []string{"search.Schema.Integer", "search.Faceted", "search.Sortable", "search.Definition.Validate"}, []string{"definition"}},
	{"Facets", []string{"search.Selection.Facet"}, []string{"facets"}},
	{"Filters", []string{"search.Selection.Where", "search.Selection.WhereIn", "search.Selection.LessThan", "search.Selection.Limit", "search.Selection.Get"}, []string{"filters", "quickstart", "expressions"}},
	{"Highlights", []string{"search.Selection.Highlight"}, []string{"highlights"}},
	{"Mutations", []string{"search.DeleteMutation", "search.Index.Bulk", "search.TypedIndex.UpsertAndWait"}, []string{"bulk", "quickstart"}},
	{"Queries", []string{"search.Typed", "search.Selection.Search", "search.Index.Search", "search.Query"}, []string{"quickstart", "search", "fake"}},
	{"Sorting", []string{"search.Selection.Asc"}, []string{"filters", "expressions"}},
	{"Testing", []string{"searchfake.Backend.Calls", "searchfake.Backend.QueueSearch", "searchfake.New"}, []string{"fake"}},
	{"Visibility", []string{"search.Collection.Index", "search.Upsert", "search.Index.Wait", "search.Outcome"}, []string{"receipts"}},
}

// apiMarkdown projects the curated application categories while retaining tested example navigation.
func apiMarkdown(symbols []gen.Symbol, examples []gen.Example) (string, error) {
	return apiMarkdownFor(symbols, examples, applicationAPI)
}

// apiMarkdownFor resolves curated entries against actual declarations and executable examples.
func apiMarkdownFor(symbols []gen.Symbol, examples []gen.Example, entries []apiEntry) (string, error) {
	known := map[string]gen.Symbol{}
	for _, symbol := range symbols {
		known[symbol.Name] = symbol
	}
	byExample := map[string]gen.Example{}
	for _, example := range examples {
		byExample[example.Name] = example
		for _, name := range example.APIs {
			if _, ok := known[name]; !ok {
				return "", fmt.Errorf("example %s references unknown API %s", example.Name, name)
			}
		}
	}
	var out, usage strings.Builder
	anchored := map[string]bool{}
	out.WriteString("## API Index\n\n| Group | Functions |\n| ---: | --- |\n")
	for _, entry := range entries {
		apis := []string{}
		byUsage := map[string][]string{}
		if len(entry.Examples) == 0 {
			return "", fmt.Errorf("API index group %s has no example", entry.Group)
		}
		for _, name := range entry.Examples {
			example, ok := byExample[name]
			if !ok {
				return "", fmt.Errorf("API index references missing example %s", name)
			}
			if example.Snippet == "" {
				return "", fmt.Errorf("API index references example %s without an inline snippet", name)
			}
		}
		for _, name := range entry.APIs {
			symbol, ok := known[name]
			if !ok {
				return "", fmt.Errorf("API index references unknown API %s", name)
			}
			target := ""
			for _, exampleName := range entry.Examples {
				for _, api := range byExample[exampleName].APIs {
					if api == name {
						target = exampleName
						break
					}
				}
				if target != "" {
					break
				}
			}
			if target == "" {
				return "", fmt.Errorf("API index references API %s without a matching example", name)
			}
			label := strings.TrimPrefix(symbol.Name, "search.")
			anchor := "api-" + strings.ToLower(strings.ReplaceAll(label, ".", "-"))
			apis = append(apis, fmt.Sprintf("[%s](#%s)", label, anchor))
			byUsage[target] = append(byUsage[target], fmt.Sprintf(`<a id="%s"></a>%s`, anchor, label))
		}
		fmt.Fprintf(&out, "| **%s** | %s |\n", entry.Group, strings.Join(apis, " · "))
		fmt.Fprintf(&usage, "\n## %s\n", entry.Group)
		for _, exampleName := range entry.Examples {
			headings := byUsage[exampleName]
			if len(headings) == 0 {
				continue
			}
			example := byExample[exampleName]
			if anchored[exampleName] {
				fmt.Fprintf(&usage, "\n### %s\n\nSee [%s](#example-%s).\n", strings.Join(headings, " · "), example.Title, exampleName)
				continue
			}
			fmt.Fprintf(&usage, "\n<a id=\"example-%s\"></a>\n", exampleName)
			anchored[exampleName] = true
			fmt.Fprintf(&usage, "\n### %s\n\n%s.\n\n```go\n%s```\n", strings.Join(headings, " · "), example.Title, example.Snippet)
		}
	}
	out.WriteString("\nFind complete programs and setup in [Runnable examples](#runnable-examples).\n")
	out.WriteString(usage.String())
	return out.String(), nil
}
