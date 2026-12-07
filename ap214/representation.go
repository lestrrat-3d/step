package ap214

import "github.com/lestrrat-3d/step"

// Millimetre defines the SI length unit used by the context's coordinates.
func Millimetre() step.Entity {
	return step.NewComplexEntity(
		step.NewRecord("LENGTH_UNIT"),
		step.NewRecord("NAMED_UNIT", step.Omitted{}),
		step.NewRecord("SI_UNIT", step.Enumeration("MILLI"), step.Enumeration("METRE")),
	)
}

// Radian defines the SI plane-angle unit.
func Radian() step.Entity {
	return step.NewComplexEntity(
		step.NewRecord("NAMED_UNIT", step.Omitted{}),
		step.NewRecord("PLANE_ANGLE_UNIT"),
		step.NewRecord("SI_UNIT", step.Null{}, step.Enumeration("RADIAN")),
	)
}

// Steradian defines the SI solid-angle unit.
func Steradian() step.Entity {
	return step.NewComplexEntity(
		step.NewRecord("NAMED_UNIT", step.Omitted{}),
		step.NewRecord("SI_UNIT", step.Null{}, step.Enumeration("STERADIAN")),
		step.NewRecord("SOLID_ANGLE_UNIT"),
	)
}

// GeometricRepresentationContext defines a 3D context with assigned units.
// The unit references normally include one length, one plane-angle, and one
// solid-angle unit, such as Millimetre, Radian, and Steradian.
func GeometricRepresentationContext(identifier, contextType string, units ...step.Reference) step.Entity {
	return step.NewComplexEntity(
		step.NewRecord("GEOMETRIC_REPRESENTATION_CONTEXT", step.Integer(3)),
		step.NewRecord("GLOBAL_UNIT_ASSIGNED_CONTEXT", refs(units)),
		step.NewRecord("REPRESENTATION_CONTEXT", step.String(identifier), step.String(contextType)),
	)
}

// AdvancedBrepShapeRepresentation associates B-rep solids with a context.
func AdvancedBrepShapeRepresentation(name string, context step.Reference, items ...step.Reference) step.Entity {
	return step.NewEntity("ADVANCED_BREP_SHAPE_REPRESENTATION",
		step.String(name), refs(items), context,
	)
}

// ShapeDefinitionRepresentation attaches a representation to a product shape.
func ShapeDefinitionRepresentation(definition, representation step.Reference) step.Entity {
	return step.NewEntity("SHAPE_DEFINITION_REPRESENTATION",
		definition, representation,
	)
}
