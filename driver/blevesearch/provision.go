package blevesearch

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/blevesearch/bleve/v2"
	"github.com/blevesearch/bleve/v2/mapping"
	"goforj.dev/search"
	"goforj.dev/search/internal/driverutil"
)

// NewMemory creates an isolated, empty index and returns its close function.
// Call the close function after the last search or write to release the index.
// @group Construction
func NewMemory(ctx context.Context, def search.Definition) (*search.Index, func() error, error) {
	d := &Driver{cfg: Config{Memory: true}}
	index, err := d.createIndex(ctx, def)
	if err != nil {
		return nil, nil, err
	}
	return index, d.Close, nil
}

// CreateIndex creates only an absent index; existing schema must match exactly.
// @group Definitions
func (d *Driver) CreateIndex(ctx context.Context, def search.Definition) error {
	_, err := d.createIndex(ctx, def)
	return err
}

// createIndex reuses the validated handle when provisioning an in-memory index.
func (d *Driver) createIndex(ctx context.Context, def search.Definition) (*search.Index, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := d.check(ctx); err != nil {
		return nil, err
	}
	i, err := search.NewIndex(d, def)
	if err != nil {
		return nil, err
	}
	def = i.Definition()
	if d.index != nil {
		return i, d.validate(def)
	}
	m := indexMapping(def)
	if d.cfg.Memory {
		d.index, err = bleve.NewMemOnly(m)
	} else {
		d.index, err = bleve.New(d.cfg.Path, m)
	}
	if err != nil {
		return nil, search.ErrUnavailable
	}
	fp, _ := def.Fingerprint()
	return i, d.initialize(fp)
}

// initialize closes a newly created index if its ownership metadata cannot be committed.
func (d *Driver) initialize(fp string) error {
	if err := d.index.SetInternal([]byte("_forj_schema"), []byte(fp)); err != nil {
		_ = d.index.Close()
		d.index = nil
		return search.ErrUnavailable
	}
	d.fingerprint = fp
	return nil
}

// ValidateIndex compares both portable metadata and the actual materialized mapping.
// @group Definitions
func (d *Driver) ValidateIndex(ctx context.Context, def search.Definition) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := d.check(ctx); err != nil {
		return err
	}
	return d.validate(def)
}

// validate fails closed when either stored fingerprint or actual mapping has drifted.
func (d *Driver) validate(def search.Definition) error {
	if d.index == nil {
		return search.ErrIndexNotFound
	}
	i, err := search.NewIndex(d, def)
	if err != nil {
		return err
	}
	def = i.Definition()
	fp, _ := def.Fingerprint()
	stored, err := d.index.GetInternal([]byte("_forj_schema"))
	if err != nil {
		return search.ErrUnavailable
	}
	want, _ := json.Marshal(indexMapping(def))
	actual, _ := json.Marshal(d.index.Mapping())
	if string(stored) != fp || !bytes.Equal(want, actual) {
		return search.ErrSchemaDrift
	}
	d.fingerprint = fp
	return nil
}

// indexMapping explicitly disables inference, storing only the original body and identity.
func indexMapping(def search.Definition) *mapping.IndexMappingImpl {
	m := bleve.NewIndexMapping()
	m.IndexDynamic = false
	m.StoreDynamic = false
	m.DocValuesDynamic = false
	doc := bleve.NewDocumentMapping()
	doc.Dynamic = false
	for _, name := range []string{"_forjbody", "_forjoriginal"} {
		f := bleve.NewTextFieldMapping()
		f.Index = false
		f.Store = true
		f.IncludeInAll = false
		doc.AddFieldMappingsAt(name, f)
	}
	id := bleve.NewKeywordFieldMapping()
	id.Store = false
	id.IncludeInAll = false
	doc.AddFieldMappingsAt("_forjid", id)
	for _, field := range def.Fields {
		k := driverutil.FieldKey(field.Name)
		f := bleve.NewKeywordFieldMapping()
		if field.Type == search.TextField {
			f = bleve.NewTextFieldMapping()
			f.Analyzer = "standard"
		}
		f.Store = false
		f.IncludeInAll = false
		f.DocValues = true
		doc.AddFieldMappingsAt(k, f)
		exists := bleve.NewKeywordFieldMapping()
		exists.Store = false
		exists.IncludeInAll = false
		doc.AddFieldMappingsAt(k+"_exists", exists)
	}
	m.DefaultMapping = doc
	return m
}
