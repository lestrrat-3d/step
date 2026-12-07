package examples_test

import (
	"fmt"
	"time"

	"github.com/lestrrat-3d/step"
)

func Example_step_build() {
	b := step.NewBuilder(step.Header{
		Description:   []string{"vertex on a point"},
		Name:          "vertex.step",
		Timestamp:     time.Date(2026, 9, 25, 0, 0, 0, 0, time.UTC),
		Authors:       []string{"Example"},
		Organizations: []string{"Example"},
		Schemas:       []string{"EXAMPLE_SCHEMA"},
	})
	// Reserve takes ID 1 for the point before it exists, so the vertex can
	// refer to it. Add assigns the vertex ID 2.
	point := b.Reserve()
	b.Add(step.NewEntity("VERTEX_POINT", step.String("corner"), point))
	b.Define(point, step.NewEntity("CARTESIAN_POINT",
		step.String("origin"), step.NewList(step.Real(0), step.Real(0), step.Real(0))))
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
	fmt.Print(string(data))
	// Output:
	// ISO-10303-21;
	// HEADER;
	// FILE_DESCRIPTION(('vertex on a point'),'2;1');
	// FILE_NAME('vertex.step','2026-09-25T00:00:00Z',('Example'),('Example'),'','','');
	// FILE_SCHEMA(('EXAMPLE_SCHEMA'));
	// ENDSEC;
	// DATA;
	// #1=CARTESIAN_POINT('origin',(0.,0.,0.));
	// #2=VERTEX_POINT('corner',#1);
	// ENDSEC;
	// END-ISO-10303-21;
}
