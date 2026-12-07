package ap214_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/lestrrat-3d/step"
	"github.com/lestrrat-3d/step/ap214"
	"github.com/stretchr/testify/require"
)

func testHeader() step.Header {
	return step.Header{
		Description:   []string{"assembly"},
		Name:          "assembly.step",
		Timestamp:     time.Date(2026, 11, 6, 0, 0, 0, 0, time.UTC),
		Authors:       []string{"Example"},
		Organizations: []string{"Example"},
	}
}

func build(t *testing.T, b *step.Builder) step.Document {
	t.Helper()
	doc, err := b.Build()
	require.NoError(t, err)
	return doc
}

func requireLines(t *testing.T, doc step.Document, lines []string) {
	t.Helper()
	encoded, err := doc.Marshal()
	require.NoError(t, err)
	for _, line := range lines {
		require.Truef(t, bytes.Contains(encoded, []byte(line+"\n")), "missing record %s", line)
	}
}

func TestAssemblyRecords(t *testing.T) {
	t.Parallel()
	b := ap214.NewBuilder(testHeader())
	mm := b.Add(ap214.Millimetre())
	rad := b.Add(ap214.Radian())
	sr := b.Add(ap214.Steradian())
	context := b.Add(ap214.GeometricRepresentationContext("3D", "model", mm, rad, sr))
	origin := b.Add(ap214.CartesianPoint("", [3]step.Real{0, 0, 0}))
	z := b.Add(ap214.Direction("", [3]step.Real{0, 0, 1}))
	x := b.Add(ap214.Direction("", [3]step.Real{1, 0, 0}))
	child := b.Add(ap214.Axis2Placement3D("", origin, z, x))
	parent := b.Add(ap214.Axis2Placement3D("", origin, z, x))
	app := b.Add(ap214.ApplicationContext("automotive design"))
	defContext := b.Add(ap214.ProductDefinitionContext("part definition", app, "design"))
	product := b.Add(ap214.Product("p", "p", ""))
	formation := b.Add(ap214.ProductDefinitionFormation("1", "", product))
	relating := b.Add(ap214.ProductDefinition("design", "", formation, defContext))
	related := b.Add(ap214.ProductDefinition("design", "", formation, defContext))
	childRep := b.Add(ap214.AdvancedBrepShapeRepresentation("child", context, child))
	assemblyRep := b.Add(ap214.ShapeRepresentation("assembly", context, child, parent))
	nauo := b.Add(ap214.NextAssemblyUsageOccurrence("NAUO1", "left", "", relating, related))
	shape := b.Add(ap214.ProductDefinitionShape("placement", "", nauo))
	transform := b.Add(ap214.ItemDefinedTransformation("", "", child, parent))
	relationship := b.Add(ap214.ShapeRepresentationRelationshipWithTransformation("", "", childRep, assemblyRep, transform))
	b.Add(ap214.ContextDependentShapeRepresentation(relationship, shape))
	requireLines(t, build(t, b), []string{
		"#17=SHAPE_REPRESENTATION('assembly',(#8,#9),#4);",
		"#18=NEXT_ASSEMBLY_USAGE_OCCURRENCE('NAUO1','left','',#14,#15,$);",
		"#20=ITEM_DEFINED_TRANSFORMATION('','',#8,#9);",
		"#21=(REPRESENTATION_RELATIONSHIP('','',#16,#17)" +
			"REPRESENTATION_RELATIONSHIP_WITH_TRANSFORMATION(#20)SHAPE_REPRESENTATION_RELATIONSHIP());",
		"#22=CONTEXT_DEPENDENT_SHAPE_REPRESENTATION(#21,#19);",
	})
}

func TestAssemblyReferenceIntegrity(t *testing.T) {
	t.Parallel()
	b := ap214.NewBuilder(testHeader())
	transform := b.Add(ap214.ItemDefinedTransformation("", "", 8, 9))
	b.Add(ap214.ShapeRepresentationRelationshipWithTransformation("", "", 3, 4, transform))
	doc, err := b.Build()
	require.Error(t, err)
	require.Zero(t, doc.Len())
}

func TestPresentationRecords(t *testing.T) {
	t.Parallel()
	b := ap214.NewBuilder(testHeader())
	colour := b.Add(ap214.ColourRGB("", 1, 0.5, 0))
	fillColour := b.Add(ap214.FillAreaStyleColour("", colour))
	fill := b.Add(ap214.FillAreaStyle("", fillColour))
	fillArea := b.Add(ap214.SurfaceStyleFillArea(fill))
	side := b.Add(ap214.SurfaceSideStyle("", fillArea))
	usage := b.Add(ap214.SurfaceStyleUsage("BOTH", side))
	assignment := b.Add(ap214.PresentationStyleAssignment(usage))
	point := b.Add(ap214.CartesianPoint("", [3]step.Real{0, 0, 0}))
	styled := b.Add(ap214.StyledItem("color", []step.Reference{assignment}, point))
	mm := b.Add(ap214.Millimetre())
	context := b.Add(ap214.GeometricRepresentationContext("3D", "model", mm))
	b.Add(ap214.MechanicalDesignGeometricPresentationRepresentation("", context, styled))
	shell := b.Add(ap214.ClosedShell("shell"))
	void := b.Add(ap214.ClosedShell("void"))
	b.Add(ap214.BrepWithVoids("solid", shell, void))
	b.Add(ap214.OrientedClosedShell("", void, false))
	requireLines(t, build(t, b), []string{
		"#1=COLOUR_RGB('',1.,0.5,0.);",
		"#2=FILL_AREA_STYLE_COLOUR('',#1);",
		"#3=FILL_AREA_STYLE('',(#2));",
		"#4=SURFACE_STYLE_FILL_AREA(#3);",
		"#5=SURFACE_SIDE_STYLE('',(#4));",
		"#6=SURFACE_STYLE_USAGE(.BOTH.,#5);",
		"#7=PRESENTATION_STYLE_ASSIGNMENT((#6));",
		"#9=STYLED_ITEM('color',(#7),#8);",
		"#12=MECHANICAL_DESIGN_GEOMETRIC_PRESENTATION_REPRESENTATION('',(#9),#11);",
		"#15=BREP_WITH_VOIDS('solid',#13,(#14));",
		"#16=ORIENTED_CLOSED_SHELL('',*,#14,.F.);",
	})
}
