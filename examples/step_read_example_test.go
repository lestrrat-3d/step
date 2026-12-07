package examples_test

import (
	"bytes"
	"fmt"
	"time"

	"github.com/lestrrat-3d/step"
	"github.com/lestrrat-3d/step/ap214"
)

func Example_step_read() {
	b := ap214.NewBuilder(step.Header{
		Description:   []string{"Read a point"},
		Name:          "point.step",
		Timestamp:     time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		Authors:       []string{"Example"},
		Organizations: []string{"Example"},
	})
	ref := b.Add(ap214.CartesianPoint("origin", [3]step.Real{0, 0, 0}))
	doc, err := b.Build()
	if err != nil {
		fmt.Printf("failed to build STEP: %s\n", err)
		return
	}
	data, err := doc.Marshal()
	if err != nil {
		fmt.Printf("failed to write STEP: %s\n", err)
		return
	}
	parsed, err := step.NewDecoder(bytes.NewReader(data)).Decode()
	if err != nil {
		fmt.Printf("failed to read STEP: %s\n", err)
		return
	}
	point, ok := parsed.Entity(ref)
	if !ok {
		fmt.Printf("no entity #%d\n", ref)
		return
	}
	xyz := point.Parameters().At(1).(step.List)
	fmt.Println(parsed.Header().Schemas[0])
	fmt.Println(point.ID(), point.Name(), xyz.At(0), xyz.At(1), xyz.At(2))
	// Output:
	// AUTOMOTIVE_DESIGN
	// 1 CARTESIAN_POINT 0 0 0
}
