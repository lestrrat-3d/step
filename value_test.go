package step_test

import (
	"testing"

	"github.com/lestrrat-3d/step"
	"github.com/stretchr/testify/require"
)

func TestNewListCopies(t *testing.T) {
	t.Parallel()
	src := []step.Value{step.Integer(1), step.String("a")}
	list := step.NewList(src...)
	src[0] = step.Integer(9)
	src[1] = step.Null{}
	require.Equal(t, 2, list.Len())
	require.Equal(t, step.Integer(1), list.At(0))
	require.Equal(t, step.String("a"), list.At(1))
}

func TestListZero(t *testing.T) {
	t.Parallel()
	var list step.List
	require.Equal(t, 0, list.Len())
	for range list.All() {
		t.Fatal("the zero List yielded an item")
	}
	require.Equal(t, list, step.NewList[step.Value]())
}

func TestListAll(t *testing.T) {
	t.Parallel()
	list := step.NewList(step.Reference(3), step.Reference(4), step.Reference(5))
	var indexes []int
	var values []step.Value
	for i, v := range list.All() {
		indexes = append(indexes, i)
		values = append(values, v)
	}
	require.Equal(t, []int{0, 1, 2}, indexes)
	require.Equal(t, []step.Value{step.Reference(3), step.Reference(4), step.Reference(5)}, values)

	var seen []step.Value
	for _, v := range list.All() {
		seen = append(seen, v)
		if len(seen) == 2 {
			break
		}
	}
	require.Equal(t, []step.Value{step.Reference(3), step.Reference(4)}, seen)
}
