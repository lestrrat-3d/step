package step_test

import (
	"testing"

	"github.com/lestrrat-3d/step"
	"github.com/stretchr/testify/require"
)

func TestNewEntityCopies(t *testing.T) {
	t.Parallel()
	params := []step.Value{step.Integer(1), step.String("a")}
	e := step.NewEntity("X", params...)
	params[0] = step.Integer(9)
	require.Equal(t, []step.Value{step.Integer(1), step.String("a")}, listItems(e.Parameters()))

	records := []step.Record{step.NewRecord("A", params...)}
	params[1] = step.Null{}
	ce := step.NewComplexEntity(records...)
	records[0] = step.NewRecord("B")
	require.Equal(t, "A", ce.Components()[0].Name())
	require.Equal(t, []step.Value{step.Integer(9), step.String("a")}, listItems(ce.Components()[0].Parameters()))
}

func TestComponentsCopy(t *testing.T) {
	t.Parallel()
	e := step.NewComplexEntity(step.NewRecord("A"), step.NewRecord("B"))
	components := e.Components()
	components[0] = step.NewRecord("Z")
	require.Equal(t, "A", e.Components()[0].Name())
	require.Nil(t, step.NewEntity("X").Components())
	require.Empty(t, e.Name())
	require.Zero(t, e.Parameters().Len())
}

func TestHeaderCopy(t *testing.T) {
	t.Parallel()
	doc := sampleDocument(t)
	h := doc.Header()
	h.Description[0] = "changed"
	h.Authors[0] = "changed"
	h.Organizations[0] = "changed"
	h.Schemas[0] = "CHANGED"
	require.Equal(t, sampleHeader(), doc.Header())
}

func TestDocumentEntity(t *testing.T) {
	t.Parallel()
	doc := sampleDocument(t)
	point, ok := doc.Entity(1)
	require.True(t, ok)
	require.Equal(t, uint64(1), point.ID())
	require.Equal(t, "POINT", point.Name())
	pair, ok := doc.Entity(2)
	require.True(t, ok)
	require.Equal(t, "PAIR", pair.Name())
	for _, ref := range []step.Reference{0, 3, step.Reference(^uint64(0))} {
		_, ok := doc.Entity(ref)
		require.False(t, ok, "reference #%d", ref)
	}
	var names []string
	for i, e := range doc.All() {
		require.Equal(t, uint64(i+1), e.ID())
		names = append(names, e.Name())
	}
	require.Equal(t, []string{"POINT", "PAIR"}, names)
}
