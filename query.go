package search

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Query specifies literal all-terms text, typed filtering, and bounded pagination.
type Query struct {
	Text      string
	Fields    []FieldName
	Filter    Filter
	Sort      []Sort
	Facets    []TermFacet
	Highlight []Highlight
	Offset    uint64
	Limit     uint64
}

// Selection holds a query that can be refined and reused across searches.
type Selection[T any] struct {
	index      *Index
	query      Query
	predicates []Filter
}

// Where requires an exact match for a string, bool, int or int64.
// Unsupported values cause ErrInvalidQuery when the query runs.
// @group Queries
func (q Selection[T]) Where(field FieldName, value any) Selection[T] {
	return q.require(Equal(field, scalarValue(value)))
}

// WhereIn matches any listed scalar. Empty lists and invalid values fail at execution.
// @group Queries
func (q Selection[T]) WhereIn(field FieldName, values ...any) Selection[T] {
	scalars := make([]Value, len(values))
	for i, value := range values {
		scalars[i] = scalarValue(value)
	}
	return q.require(In(field, scalars...))
}

// LessThan requires an integer field below the exclusive upper bound.
// @group Queries
func (q Selection[T]) LessThan(field FieldName, maximum int64) Selection[T] {
	return q.require(LessThan(field, scalarValue(maximum)))
}

// GreaterThan requires an integer field above the exclusive lower bound.
// @group Queries
func (q Selection[T]) GreaterThan(field FieldName, minimum int64) Selection[T] {
	return q.require(GreaterThan(field, scalarValue(minimum)))
}

// require keeps sibling selections independent until the query runs.
func (q Selection[T]) require(filters ...Filter) Selection[T] {
	q.predicates = append(slices.Clip(q.predicates), filters...)
	return q
}

// Asc adds an ascending sort key after any existing keys.
// @group Queries
func (q Selection[T]) Asc(field FieldName) Selection[T] {
	q.query.Sort = append(slices.Clip(q.query.Sort), Sort{Field: field, Direction: Ascending})
	return q
}

// Desc adds a descending sort key after any existing keys.
// @group Queries
func (q Selection[T]) Desc(field FieldName) Selection[T] {
	q.query.Sort = append(slices.Clip(q.query.Sort), Sort{Field: field, Direction: Descending})
	return q
}

// Limit bounds the page size. Zero uses the index default.
// @group Queries
func (q Selection[T]) Limit(limit uint64) Selection[T] {
	q.query.Limit = limit
	return q
}

// Offset skips matching hits before applying the page limit.
// @group Queries
func (q Selection[T]) Offset(offset uint64) Selection[T] {
	q.query.Offset = offset
	return q
}

// Facet counts terms before pagination and uses the field name as the facet name.
// @group Queries
func (q Selection[T]) Facet(field FieldName) Selection[T] {
	q.query.Facets = append(slices.Clip(q.query.Facets), TermFacet{Name: string(field), Field: field})
	return q
}

// Highlight requests untrusted text fragments for a searchable field.
// @group Queries
func (q Selection[T]) Highlight(field FieldName) Selection[T] {
	q.query.Highlight = append(slices.Clip(q.query.Highlight), Highlight{Field: field})
	return q
}

// Search matches all text terms and requires every supplied filter to match.
// @group Queries
func (q Selection[T]) Search(ctx context.Context, text string, filters ...Filter) (Page[T], error) {
	q.query.Text = text
	return q.require(filters...).Get(ctx)
}

// Get returns the selected documents without a text constraint.
// @group Queries
func (q Selection[T]) Get(ctx context.Context) (Page[T], error) {
	// A flat conjunction uses the same depth and node budget as the equivalent raw query.
	if len(q.predicates) == 1 && q.predicates[0].node != nil {
		q.query.Filter = q.predicates[0]
	} else if len(q.predicates) > 0 {
		// An explicit zero filter must stay inside And so validation rejects it.
		q.query.Filter = And(q.predicates...)
	}
	return SearchAs[T](ctx, q.index, q.query)
}

// Highlight requests untrusted text segments for one searchable field.
type Highlight struct {
	Field FieldName
}

// TermFacet counts distinct per-document terms before hit pagination.
type TermFacet struct {
	Name  string
	Field FieldName
	Limit uint64
}

// normalizeQuery resolves defaults and validates every operation against the declared schema.
// Input collections are bounded before cloning, then defaults are bounded after resolution.
func normalizeQuery(q Query, d Definition, l Limits) (Query, error) {
	if !utf8.ValidString(q.Text) || len(q.Text) > l.QueryBytes ||
		len(strings.FieldsFunc(q.Text, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })) > l.QueryTerms ||
		len(q.Fields) > l.QueryFields || len(q.Sort) > 2 ||
		len(q.Facets) > l.Facets || len(q.Highlight) > l.HighlightFields {
		return Query{}, ErrInvalidQuery
	}
	fields := map[FieldName]Field{}
	for _, f := range d.Fields {
		fields[f.Name] = f
	}
	q.Fields = slices.Clone(q.Fields)
	q.Sort = slices.Clone(q.Sort)
	q.Facets = slices.Clone(q.Facets)
	q.Highlight = slices.Clone(q.Highlight)
	if len(q.Fields) == 0 {
		q.Fields = slices.Clone(d.DefaultSearchable)
	}
	if len(q.Fields) > l.QueryFields || q.Text != "" && len(q.Fields) == 0 {
		return Query{}, ErrInvalidQuery
	}
	seen := map[FieldName]bool{}
	for _, name := range q.Fields {
		f, ok := fields[name]
		if !ok || !f.Searchable || seen[name] {
			return Query{}, ErrInvalidQuery
		}
		seen[name] = true
	}
	if len(q.Sort) == 0 && q.Text == "" {
		q.Sort = slices.Clone(d.DefaultSort)
	}
	if !validSort(q.Sort, fields) {
		return Query{}, ErrInvalidQuery
	}
	if q.Limit == 0 {
		q.Limit = min(20, l.ResultLimit)
	}
	if q.Limit > l.ResultLimit || q.Offset > l.ResultWindow || q.Limit > l.ResultWindow-q.Offset {
		return Query{}, ErrInvalidQuery
	}
	names := map[string]bool{}
	for i, f := range q.Facets {
		field, ok := fields[f.Field]
		if !ok || !field.Facetable || !validName(f.Name, l.FacetNameBytes) || names[f.Name] {
			return Query{}, ErrInvalidQuery
		}
		names[f.Name] = true
		if f.Limit == 0 {
			f.Limit = l.ResultLimit
		}
		if f.Limit > l.ResultLimit {
			return Query{}, ErrInvalidQuery
		}
		q.Facets[i] = f
	}
	seen = map[FieldName]bool{}
	for _, h := range q.Highlight {
		f, ok := fields[h.Field]
		if !ok || !f.Searchable || seen[h.Field] {
			return Query{}, ErrInvalidQuery
		}
		seen[h.Field] = true
	}
	nodes, budget := 0, 0
	if q.Filter.node != nil {
		if !validateFilter(q.Filter, fields, l, 1, &nodes, &budget) {
			return Query{}, ErrInvalidQuery
		}
	}
	b, _ := json.Marshal(q)
	if len(b)+budget > l.QueryBytes {
		return Query{}, ErrInvalidQuery
	}
	return q, nil
}

// validateFilter bounds the complete immutable tree and enforces two-valued typed leaves.
func validateFilter(f Filter, fields map[FieldName]Field, l Limits, depth int, nodes, budget *int) bool {
	*nodes += 1
	if f.node == nil || depth > l.FilterDepth || *nodes > l.FilterNodes {
		return false
	}
	n := f.node
	*budget += len(n.kind) + len(n.field) + 16
	if *budget > l.QueryBytes {
		return false
	}
	switch n.kind {
	case FilterAnd, FilterOr:
		for _, child := range n.children {
			if !validateFilter(child, fields, l, depth+1, nodes, budget) {
				return false
			}
		}
		return true
	case FilterNot:
		return len(n.children) == 1 && validateFilter(n.children[0], fields, l, depth+1, nodes, budget)
	}
	field, ok := fields[n.field]
	if !ok || !field.Filterable {
		return false
	}
	if n.kind == FilterExists {
		return true
	}
	if len(n.values) == 0 || len(n.values) > l.FilterValues {
		return false
	}
	array := n.kind == FilterContainsAny || n.kind == FilterContainsAll
	if array != (field.Type == KeywordsField) {
		return false
	}
	switch n.kind {
	case FilterEqual:
		if len(n.values) != 1 {
			return false
		}
	case FilterIn, FilterContainsAny, FilterContainsAll:
	case FilterBetween:
		if field.Type != IntegerField || len(n.values) != 2 || n.values[0].number > n.values[1].number {
			return false
		}
	case FilterLessThan, FilterLessThanOrEqual, FilterGreaterThan, FilterGreaterThanOrEqual:
		if field.Type != IntegerField || len(n.values) != 1 {
			return false
		}
	default:
		return false
	}
	bytes := 0
	for _, v := range n.values {
		bytes += len(v.text) + 16
		switch field.Type {
		case KeywordField, KeywordsField:
			if v.kind != KeywordValue {
				return false
			}
		case BooleanField:
			if v.kind != BooleanValue {
				return false
			}
		case IntegerField:
			if v.kind != IntegerValue {
				return false
			}
		default:
			return false
		}
	}
	*budget += bytes
	return bytes <= l.FilterValueBytes && *budget <= l.QueryBytes
}
