package search_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"

	"goforj.dev/search"
	"goforj.dev/search/searchfake"
)

// minimalDefinition keeps API tests independent of any backend implementation.
func minimalDefinition() search.Definition {
	return search.Definition{Name: "items", Fields: []search.Field{{Name: "title", Type: search.TextField, Searchable: true}}}
}

// TestIndexReceiptOwnershipAndCancellation rejects forged tokens before backend inspection.
func TestIndexReceiptOwnershipAndCancellation(t *testing.T) {
	backend := searchfake.New()
	first, err := search.NewIndex(backend, minimalDefinition())
	if err != nil {
		t.Fatal(err)
	}
	second, err := search.NewIndex(backend, minimalDefinition())
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	r, err := search.Upsert(ctx, first, "one", struct {
		Title string `json:"title"`
	}{"red"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = second.Wait(ctx, r); !errors.Is(err, search.ErrInvalidReceipt) {
		t.Fatal(err)
	}
	forged, err := search.NewReceipt(r.Token())
	if err != nil {
		t.Fatal(err)
	}
	if _, err = first.Wait(ctx, forged); !errors.Is(err, search.ErrInvalidReceipt) {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for n := 0; n < 20; n++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			o, err := first.Wait(ctx, r)
			if err != nil || o.State != search.OutcomeSucceeded || o.VisibleAt.IsZero() {
				t.Error(o, err)
			}
		}()
	}
	wg.Wait()
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := first.Wait(canceled, r); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if _, err := first.Search(canceled, search.Query{}); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if _, err := first.Delete(canceled, "one"); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if _, err := first.Upsert(canceled, search.Document{}); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if _, err := first.Bulk(canceled, nil); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

// TestIndexValidationNeverCallsBackend proves invalid input cannot trigger side effects.
func TestIndexValidationNeverCallsBackend(t *testing.T) {
	backend := searchfake.New()
	idx, err := search.NewIndex(backend, minimalDefinition())
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err := idx.Search(ctx, search.Query{Limit: 101}); err == nil {
		t.Fatal("invalid query accepted")
	}
	if _, err := idx.Upsert(ctx, search.Document{ID: "one", Body: json.RawMessage(`[]`)}); err == nil {
		t.Fatal("invalid document accepted")
	}
	if _, err := idx.Delete(ctx, ""); err == nil {
		t.Fatal("empty ID accepted")
	}
	d, err := search.Encode("one", map[string]string{"title": "red"})
	if err != nil {
		t.Fatal(err)
	}
	m, err := search.UpsertMutation(d)
	if err != nil {
		t.Fatal(err)
	}
	for _, mutations := range [][]search.Mutation{nil, {m, m}, {{}}} {
		if _, err := idx.Bulk(ctx, mutations); err == nil {
			t.Fatal("invalid batch accepted")
		}
	}
	if len(backend.Calls()) != 0 {
		t.Fatal("validation called backend")
	}
}

// TestIndexOwnsDefinition prevents mutation of caller declarations and returned copies.
func TestIndexOwnsDefinition(t *testing.T) {
	d := minimalDefinition()
	idx, err := search.NewIndex(searchfake.New(), d)
	if err != nil {
		t.Fatal(err)
	}
	d.Fields[0].Name = "changed"
	owned := idx.Definition()
	owned.Fields[0].Name = "also_changed"
	if idx.Definition().Fields[0].Name != "title" {
		t.Fatal("aliased definition")
	}
}

// TestIndexTypedResultsAndErrorRedaction keeps backend errors and malformed typed values out of public responses.
func TestIndexTypedResultsAndErrorRedaction(t *testing.T) {
	backend := searchfake.New()
	idx, err := search.NewIndex(backend, minimalDefinition())
	if err != nil {
		t.Fatal(err)
	}
	backend.QueueSearch(search.Result{}, fmt.Errorf("secret-token query-content: %w", search.ErrUnauthorized))
	if _, err := idx.Search(context.Background(), search.Query{}); err != search.ErrUnauthorized {
		t.Fatal(err)
	}
	backend.QueueSearch(search.Result{Hits: []search.Hit{{Document: search.Document{ID: "one", Body: json.RawMessage(`{"title":"red"}`)}}}, Total: search.Total{Value: 1, Relation: search.TotalExact}}, nil)
	page, err := search.SearchAs[struct {
		Title string `json:"title"`
	}](context.Background(), idx, search.Query{})
	if err != nil || len(page.Hits) != 1 || page.Hits[0].Value.Title != "red" || page.Hits[0].ID != "one" {
		t.Fatal(page, err)
	}
	backend.QueueSearch(search.Result{Hits: []search.Hit{{Document: search.Document{ID: "one", Body: json.RawMessage(`{"title":"red"}`)}}}, Total: search.Total{Value: 1, Relation: search.TotalExact}}, nil)
	_, err = search.SearchAs[struct {
		Title int `json:"title"`
	}](context.Background(), idx, search.Query{})
	var decode *search.DecodeError
	if !errors.As(err, &decode) || decode.ID != "one" || !errors.Is(err, search.ErrInvalidDocument) {
		t.Fatal(err)
	}
	for _, err := range []error{errors.New("password"), fmt.Errorf("password: %w", search.ErrUnavailable)} {
		if strings.Contains(fmt.Sprintf("%+v", search.SafeError(err)), "password") {
			t.Fatal("backend prose leaked")
		}
	}
}

// TestObserverIsolation proves synchronous panics cannot alter accepted mutation outcomes.
func TestObserverIsolation(t *testing.T) {
	var events []search.Event
	observer := search.MultiObserver{
		search.ObserverFunc(func(context.Context, search.Event) { panic("private document") }),
		search.ObserverFunc(func(_ context.Context, event search.Event) { events = append(events, event) }),
	}
	idx, err := search.NewIndex(searchfake.New(), minimalDefinition(), search.WithObserver(observer))
	if err != nil {
		t.Fatal(err)
	}
	r, err := search.Upsert(context.Background(), idx, "one", map[string]string{"title": "private document"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := idx.Wait(context.Background(), r); err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 || events[0].Phase != search.PhaseSubmission || events[1].Phase != search.PhaseTerminal || events[0].ReceiptID != events[1].ReceiptID {
		t.Fatal(events)
	}
	if strings.Contains(fmt.Sprintf("%+v", events), "private document") {
		t.Fatal("content leaked to observer")
	}
}

// TestBulkOutcomeOwnership keeps a caller's changes from corrupting retained evidence.
func TestBulkOutcomeOwnership(t *testing.T) {
	idx, err := search.NewIndex(searchfake.New(), minimalDefinition())
	if err != nil {
		t.Fatal(err)
	}
	m, err := search.DeleteMutation("one")
	if err != nil {
		t.Fatal(err)
	}
	r, err := idx.Bulk(context.Background(), []search.Mutation{m})
	if err != nil {
		t.Fatal(err)
	}
	first, err := idx.Wait(context.Background(), r.Receipt)
	if err != nil {
		t.Fatal(err)
	}
	first.Bulk.Items[0].ID = "changed"
	second, err := idx.Wait(context.Background(), r.Receipt)
	if err != nil || second.Bulk.Items[0].ID != "one" {
		t.Fatal(second, err)
	}
}

// TestEq checks scalar conversion and rejects invalid predicates before backend execution.
func TestEq(t *testing.T) {
	def := minimalDefinition()
	def.Fields = append(def.Fields,
		search.Field{Name: "category", Type: search.KeywordField, Filterable: true},
		search.Field{Name: "price", Type: search.IntegerField, Filterable: true},
		search.Field{Name: "stock", Type: search.BooleanField, Filterable: true})
	backend := searchfake.New()
	idx, err := search.NewIndex(backend, def)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range []search.Filter{search.Eq("category", "\xff"), search.Eq("price", search.MaxInteger+1), search.Eq("price", "10"), search.Eq("title", "mug")} {
		if _, err := idx.Search(context.Background(), search.Query{Filter: f}); !errors.Is(err, search.ErrInvalidQuery) {
			t.Fatal(err)
		}
	}
	if len(backend.Calls()) != 0 {
		t.Fatal("invalid query reached backend")
	}
	for _, f := range []search.Filter{search.Eq("category", "blue"), search.Eq("price", 12), search.Eq("price", int64(42)), search.Eq("stock", true)} {
		backend.QueueSearch(search.Result{Total: search.Total{Relation: search.TotalExact}}, nil)
		if _, err := idx.Search(context.Background(), search.Query{Filter: f}); err != nil {
			t.Fatal(err)
		}
	}
}

// TestTypedIndex checks document identity, query defaults and full query options.
func TestTypedIndex(t *testing.T) {
	type product struct {
		Title    string `json:"title"`
		Category string `json:"category"`
	}
	ctx := context.Background()
	backend := searchfake.New()
	index, err := search.NewIndex(backend, search.Define[product]("products").Text("title").Keyword("category").Definition)
	if err != nil {
		t.Fatal(err)
	}
	products := search.Typed[product](index)
	value := product{"Blue mug", "kitchen"}
	if err := products.UpsertAndWait(ctx, "one", value); err != nil {
		t.Fatal(err)
	}
	doc := backend.Calls()[0].Document
	if doc.ID != "one" {
		t.Fatal(doc)
	}
	for range 3 {
		backend.QueueSearch(search.Result{Hits: []search.Hit{{Document: doc}}, Total: search.Total{Value: 1, Relation: search.TotalExact}}, nil)
	}
	page, err := products.Search(ctx, "mug")
	if err != nil || len(page.Hits) != 1 || page.Hits[0].Value != value || page.Hits[0].ID != "one" {
		t.Fatal(page, err)
	}
	if _, err := products.Search(ctx, "blue", search.Eq("category", "kitchen"), search.Exists("title")); !errors.Is(err, search.ErrInvalidQuery) {
		t.Fatal(err)
	}
	if _, err := products.Search(ctx, "blue", search.Eq("category", "kitchen"), search.Exists("category")); err != nil {
		t.Fatal(err)
	}
	if _, err := products.Query(ctx, search.Query{Text: "mug", Limit: 1, Offset: 2}); err != nil {
		t.Fatal(err)
	}
	calls := backend.Calls()
	if len(calls) != 4 || calls[1].Query.Text != "mug" || calls[2].Query.Filter.View().Kind != search.FilterAnd || len(calls[2].Query.Filter.View().Children) != 2 || calls[3].Query.Limit != 1 || calls[3].Query.Offset != 2 {
		t.Fatal(calls)
	}
	if _, err := products.Search(ctx, "", search.Filter{}); !errors.Is(err, search.ErrInvalidQuery) {
		t.Fatal(err)
	}
	if err := products.UpsertAndWait(ctx, "", value); !errors.Is(err, search.ErrInvalidDocument) {
		t.Fatal(err)
	}
}

// TestTypedSingleFilter keeps a single filter within the same limits as a raw query.
func TestTypedSingleFilter(t *testing.T) {
	backend := searchfake.New()
	index, err := search.NewIndex(backend, search.Define[struct{}]("products").Keyword("category").Definition, search.WithLimits(search.Limits{FilterDepth: 1, FilterNodes: 1}))
	if err != nil {
		t.Fatal(err)
	}
	backend.QueueSearch(search.Result{Total: search.Total{Relation: search.TotalExact}}, nil)
	products := search.Typed[struct{}](index)
	if _, err := products.Search(context.Background(), "", search.Eq("category", "kitchen")); err != nil {
		t.Fatal(err)
	}
}

// TestSchemaOpen verifies that ownership and driver errors stay with the caller.
func TestSchemaOpen(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	schema := search.Define[struct{}]("products").Text("title")
	failure := errors.New("driver failure")
	failed, err := schema.Open(ctx, func(context.Context, search.Definition) (*search.Index, func() error, error) {
		return nil, nil, failure
	})
	if failed != nil || !errors.Is(err, failure) {
		t.Fatal(failed, err)
	}
	products, err := schema.Open(ctx, func(got context.Context, d search.Definition) (*search.Index, func() error, error) {
		if got != ctx || d.Name != "products" || len(d.Fields) != 1 {
			t.Fatal(got, d)
		}
		index, err := search.NewIndex(searchfake.New(), d)
		return index, func() error { return failure }, err
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := products.Close(); !errors.Is(err, failure) {
		t.Fatal(err)
	}
}

// TestQueryChaining checks branching, grouping and validation before backend calls.
func TestQueryChaining(t *testing.T) {
	backend := searchfake.New()
	def := search.Define[struct{}]("products").Text("title").Keyword("category").Integer("price", search.Sortable)
	index, err := search.NewIndex(backend, def.Definition)
	if err != nil {
		t.Fatal(err)
	}
	products := search.Typed[struct{}](index)
	base := products.Where("category", "books")
	low := base.LessThan("price", 1500).Asc("price").Limit(1)
	high := base.GreaterThan("price", 1500).Desc("price")
	for _, query := range []search.Selection[struct{}]{
		base.Limit(^uint64(0)),
		base.Where("category", nil),
		base.Where("category", 1.5),
		base.Where("category", "\xff"),
		base.Where("price", "42"),
		base.LessThan("price", search.MaxInteger+1),
		base.GreaterThan("price", -search.MaxInteger-1),
		base.Asc("category"),
		low.Desc("price"),
	} {
		if _, err := query.Get(context.Background()); !errors.Is(err, search.ErrInvalidQuery) {
			t.Fatal(query, err)
		}
	}
	if len(backend.Calls()) != 0 {
		t.Fatal("invalid predicate reached backend")
	}
	for _, q := range []search.Selection[struct{}]{low, high, base.Where("price", 1200), base} {
		backend.QueueSearch(search.Result{Total: search.Total{Relation: search.TotalExact}}, nil)
		if _, err := q.Get(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	backend.QueueSearch(search.Result{Total: search.Total{Relation: search.TotalExact}}, nil)
	if _, err := base.Search(context.Background(), "blue mug"); err != nil {
		t.Fatal(err)
	}
	calls := backend.Calls()
	if calls[0].Query.Limit != 1 || calls[0].Query.Sort[0].Direction != search.Ascending || calls[1].Query.Sort[0].Direction != search.Descending || len(calls[3].Query.Sort) != 0 || calls[3].Query.Text != "" || calls[4].Query.Text != "blue mug" || calls[4].Query.Filter.View().Kind != search.FilterEqual {
		t.Fatal(calls)
	}
	for i, kind := range []search.FilterKind{search.FilterLessThan, search.FilterGreaterThan} {
		f := backend.Calls()[i].Query.Filter.View()
		if f.Kind != search.FilterAnd || len(f.Children) != 2 || f.Children[0].View().Kind != search.FilterEqual || f.Children[1].View().Kind != kind {
			t.Fatal(f)
		}
	}
}

// TestSelectionFromIndex checks that a query can start with any operation.
func TestSelectionFromIndex(t *testing.T) {
	ctx := context.Background()
	backend := searchfake.New()
	schema := search.Define[struct{}]("products").Text("title").Keyword("category", search.Faceted).Integer("price", search.Sortable)
	index, err := search.NewIndex(backend, schema.Definition)
	if err != nil {
		t.Fatal(err)
	}
	products := search.Typed[struct{}](index)
	for _, invalid := range []search.Selection[struct{}]{
		products.WhereIn("category"),
		products.WhereIn("category", "books", nil),
		products.WhereIn("category", 42),
		products.Offset(^uint64(0)),
		products.Facet("title"),
		products.Facet("category").Facet("category"),
		products.Highlight("category"),
		products.Highlight("title").Highlight("title"),
	} {
		if _, err := invalid.Search(ctx, "blue"); !errors.Is(err, search.ErrInvalidQuery) {
			t.Fatal(invalid, err)
		}
	}
	if len(backend.Calls()) != 0 {
		t.Fatal("invalid selection reached backend")
	}
	for range 3 {
		backend.QueueSearch(search.Result{Total: search.Total{Relation: search.TotalExact}}, nil)
	}
	base := products.Desc("price").Limit(2)
	if _, err := base.Offset(2).WhereIn("category", "kitchen", "books").Search(ctx, "blue", search.Exists("category")); err != nil {
		t.Fatal(err)
	}
	if _, err := base.Get(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := products.Get(ctx); err != nil {
		t.Fatal(err)
	}
	calls := backend.Calls()
	page := calls[0].Query
	f := page.Filter.View()
	if page.Offset != 2 || page.Limit != 2 || f.Kind != search.FilterAnd || len(f.Children) != 2 || f.Children[0].View().Kind != search.FilterIn || len(f.Children[0].View().Values) != 2 || f.Children[1].View().Kind != search.FilterExists {
		t.Fatal(page)
	}
	if q := calls[1].Query; q.Offset != 0 || q.Text != "" || q.Filter.View().Kind != "" || q.Sort[0].Direction != search.Descending {
		t.Fatal(q)
	}
	if q := calls[2].Query; len(q.Sort) != 0 {
		t.Fatal(q)
	}
}

// TestSelectionFilterBudget keeps the driver's query limits independent of call style.
func TestSelectionFilterBudget(t *testing.T) {
	backend := searchfake.New()
	schema := search.Define[struct{}]("products").Keyword("category").Integer("price")
	index, err := search.NewIndex(backend, schema.Definition, search.WithLimits(search.Limits{FilterDepth: 2, FilterNodes: 4}))
	if err != nil {
		t.Fatal(err)
	}
	products := search.Typed[struct{}](index)
	base := products.Where("category", "books").GreaterThan("price", 100)
	for _, q := range []search.Selection[struct{}]{base.LessThan("price", 200), base.LessThan("price", 300)} {
		backend.QueueSearch(search.Result{Total: search.Total{Relation: search.TotalExact}}, nil)
		if _, err := q.Get(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	for n, call := range backend.Calls() {
		f := call.Query.Filter.View()
		if f.Kind != search.FilterAnd || len(f.Children) != 3 {
			t.Fatal(f)
		}
		if got, ok := f.Children[2].View().Values[0].Integer(); !ok || got != int64(200+n*100) {
			t.Fatal(got, ok)
		}
	}
	if _, err := base.Search(context.Background(), "", search.Exists("category"), search.Exists("price")); !errors.Is(err, search.ErrInvalidQuery) {
		t.Fatal(err)
	}
}
