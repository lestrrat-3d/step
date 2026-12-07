package ap214_test

import (
	"math"
	"testing"
	"time"

	"github.com/lestrrat-3d/step"
	"github.com/lestrrat-3d/step/ap214"
)

func TestCurvedGeometryRecords(t *testing.T) {
	t.Parallel()
	b := ap214.NewBuilder(step.Header{
		Description:   []string{"curved geometry"},
		Name:          "curved.step",
		Timestamp:     time.Date(2026, 10, 9, 0, 0, 0, 0, time.UTC),
		Authors:       []string{"Example"},
		Organizations: []string{"Example"},
	})
	origin := b.Add(ap214.CartesianPoint("origin", [3]step.Real{0, 0, 0}))
	z := b.Add(ap214.Direction("z", [3]step.Real{0, 0, 1}))
	x := b.Add(ap214.Direction("x", [3]step.Real{1, 0, 0}))
	frame := b.Add(ap214.Axis2Placement3D("frame", origin, z, x))
	b.Add(ap214.ToroidalSurface("torus", frame, 4, 1))
	b.Add(ap214.SphericalSurface("sphere", frame, 2.5))
	b.Add(ap214.Ellipse("ellipse", frame, step.Real(2*math.Sqrt2), 2))
	requireLines(t, build(t, b), []string{
		"#5=TOROIDAL_SURFACE('torus',#4,4.,1.);",
		"#6=SPHERICAL_SURFACE('sphere',#4,2.5);",
		"#7=ELLIPSE('ellipse',#4,2.8284271247461903,2.);",
	})
}
