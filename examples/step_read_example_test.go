package examples_test

import (
	"bytes"
	"fmt"
	"time"

	"github.com/lestrrat-3d/step"
	"github.com/lestrrat-3d/step/ap214"
)

func Example_step_read() {
	f := ap214.NewFile(step.Header{
		Description:   []string{"Read a point"},
		Name:          "point.step",
		Timestamp:     time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		Authors:       []string{"Example"},
		Organizations: []string{"Example"},
	}, ap214.CartesianPoint(1, "origin", [3]step.Real{0, 0, 0}))
	data, err := f.Marshal()
	if err != nil {
		fmt.Printf("failed to write STEP: %s\n", err)
		return
	}
	parsed, err := step.Read(bytes.NewReader(data))
	if err != nil {
		fmt.Printf("failed to read STEP: %s\n", err)
		return
	}
	point := parsed.EntitiesByID()[1]
	xyz := point.Parameters[1].(step.List)
	fmt.Println(parsed.Header.Schemas[0])
	fmt.Println(point.ID, point.Name, xyz.At(0), xyz.At(1), xyz.At(2))
	// Output:
	// AUTOMOTIVE_DESIGN
	// 1 CARTESIAN_POINT 0 0 0
}
