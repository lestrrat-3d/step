package step

import (
	"fmt"
	"math"
	"slices"
	"unsafe"
)

// Builder constructs a Document. It assigns entity IDs 1, 2, … in Add and
// Reserve call order, so entity order equals ID order. Misuse of Define is
// recorded and returned by Build. A Builder is not safe for concurrent use.
//
// Use the *Builder that NewBuilder returns for the whole construction, and do
// not copy the Builder value. A copy shares the original's open reservations
// but not its entities, so Define on the copy can panic with an index out of
// range.
type Builder struct {
	header   Header
	entities []Entity
	reserved map[uint64]struct{} // undefined reservations; allocated on first Reserve
	err      error               // first misuse error, returned by Build
}

// NewBuilder returns a Builder that writes header. It copies header's slices.
func NewBuilder(header Header) *Builder {
	return &Builder{header: cloneHeader(header)}
}

// Add appends e with the next ID and returns a reference to it. The ID of e
// is ignored.
func (b *Builder) Add(e Entity) Reference {
	e.id = uint64(len(b.entities)) + 1
	b.entities = append(b.entities, e)
	return Reference(e.id)
}

// Reserve takes the next ID for an entity that Define supplies later. Use it
// for forward and cyclic references.
func (b *Builder) Reserve() Reference {
	id := uint64(len(b.entities)) + 1
	b.entities = append(b.entities, Entity{id: id})
	if b.reserved == nil {
		b.reserved = make(map[uint64]struct{})
	}
	b.reserved[id] = struct{}{}
	return Reference(id)
}

// Define supplies the entity for a reference returned by Reserve. The ID of e
// is ignored. Defining any other reference, including one already defined,
// makes Build return an error.
func (b *Builder) Define(ref Reference, e Entity) {
	id := uint64(ref)
	if _, ok := b.reserved[id]; !ok {
		if b.err == nil {
			b.err = fmt.Errorf("step: define #%d: no open reservation", id)
		}
		return
	}
	delete(b.reserved, id)
	e.id = id
	b.entities[id-1] = e
}

// maxGrow bounds the entity count Grow will allocate for, so that the byte
// size of the entity slice stays within the int range.
const maxGrow = math.MaxInt / int(unsafe.Sizeof(Entity{}))

// Grow makes room for n more entities without reallocating. It does nothing
// when n <= 0 or when the total would exceed the int range in bytes.
func (b *Builder) Grow(n int) {
	if n <= 0 || n > maxGrow-len(b.entities) {
		return
	}
	b.entities = slices.Grow(b.entities, n)
}

// Len returns the number of IDs assigned so far.
func (b *Builder) Len() int { return len(b.entities) }

// Build validates the header and entities and returns a Document holding a
// copy of them. It returns a zero Document and an error for the first Define
// misuse, the lowest reservation never defined, an invalid header, or an
// invalid entity. The Builder stays usable, and each Build returns an
// independent Document.
func (b *Builder) Build() (Document, error) {
	if b.err != nil {
		return Document{}, b.err
	}
	if len(b.reserved) > 0 {
		lowest := uint64(math.MaxUint64)
		for id := range b.reserved {
			lowest = min(lowest, id)
		}
		return Document{}, fmt.Errorf("step: reference #%d was reserved but not defined", lowest)
	}
	if err := validateHeader(b.header); err != nil {
		return Document{}, fmt.Errorf("step: %w", err)
	}
	if err := validateEntities(b.entities); err != nil {
		return Document{}, fmt.Errorf("step: %w", err)
	}
	return Document{&document{header: b.header, entities: slices.Clone(b.entities)}}, nil
}
