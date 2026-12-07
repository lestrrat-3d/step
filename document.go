package step

import (
	"iter"
	"slices"
)

// Entity is one instance of a DATA section. A simple instance has a name and
// parameters. A complex instance has components instead. Entity values are
// immutable: accessors return copies of every slice.
type Entity struct {
	id         uint64
	name       string
	params     List
	components []Record
}

// NewEntity returns a simple instance with a copy of params and ID 0.
func NewEntity(name string, params ...Value) Entity {
	if len(params) == 0 {
		return Entity{name: name}
	}
	return Entity{name: name, params: List{items: slices.Clone(params)}}
}

// NewComplexEntity returns a complex instance with a copy of components and
// ID 0. Builder.Build rejects a complex instance without components.
func NewComplexEntity(components ...Record) Entity {
	if len(components) == 0 {
		return Entity{}
	}
	return Entity{components: slices.Clone(components)}
}

// ID returns the instance ID. It is 0 for an entity not taken from a Document.
func (e Entity) ID() uint64 { return e.id }

// Name returns the record name of a simple instance, or "" for a complex one.
func (e Entity) Name() string { return e.name }

// Parameters returns the parameters of a simple instance. It is empty for a
// complex instance.
func (e Entity) Parameters() List { return e.params }

// Components returns a new slice holding the components of a complex
// instance, or nil for a simple instance.
func (e Entity) Components() []Record { return slices.Clone(e.components) }

// Record is one named component of a complex entity instance.
type Record struct {
	name   string
	params List
}

// NewRecord returns a complex-instance component with a copy of params.
func NewRecord(name string, params ...Value) Record {
	return Record{name: name, params: NewList(params...)}
}

// Name returns the component's record name.
func (r Record) Name() string { return r.name }

// Parameters returns the component's parameters.
func (r Record) Parameters() List { return r.params }

// Document is a read-only Part 21 exchange structure returned by
// Decoder.Decode and Builder.Build. Copies of a Document share the same
// immutable storage, so a Document is safe for concurrent use. The zero
// Document is empty, and Write and Marshal return an error for it.
type Document struct{ d *document }

type document struct {
	header   Header
	entities []Entity
	index    map[uint64]int // nil: IDs are 1..len(entities) in order (built documents)
}

// Header returns a copy of the document's header. Every slice field is a new
// slice.
func (d Document) Header() Header {
	if d.d == nil {
		return Header{}
	}
	return cloneHeader(d.d.header)
}

// Len returns the number of entities.
func (d Document) Len() int {
	if d.d == nil {
		return 0
	}
	return len(d.d.entities)
}

// All yields each position and entity. Decoded documents use file order and
// built documents use ID order.
func (d Document) All() iter.Seq2[int, Entity] {
	return func(yield func(int, Entity) bool) {
		if d.d == nil {
			return
		}
		for i, e := range d.d.entities {
			if !yield(i, e) {
				return
			}
		}
	}
}

// Entity returns the entity with ID ref. It reports false when no entity has
// that ID, including unresolved references of a permissively decoded document.
func (d Document) Entity(ref Reference) (Entity, bool) {
	if d.d == nil {
		return Entity{}, false
	}
	if d.d.index == nil {
		if ref == 0 || uint64(ref) > uint64(len(d.d.entities)) {
			return Entity{}, false
		}
		return d.d.entities[ref-1], true
	}
	i, ok := d.d.index[uint64(ref)]
	if !ok {
		return Entity{}, false
	}
	return d.d.entities[i], true
}

func cloneHeader(h Header) Header {
	h.Description = slices.Clone(h.Description)
	h.Authors = slices.Clone(h.Authors)
	h.Organizations = slices.Clone(h.Organizations)
	h.Schemas = slices.Clone(h.Schemas)
	return h
}
