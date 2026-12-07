package ap214

import "github.com/lestrrat-3d/step"

// ShapeRepresentation associates geometric items with a context. An
// assembly's shape representation lists the placement axes of its occurrences.
func ShapeRepresentation(name string, context step.Reference, items ...step.Reference) step.Entity {
	return step.NewEntity("SHAPE_REPRESENTATION",
		step.String(name), refs(items), context,
	)
}

// NextAssemblyUsageOccurrence records one use of the related product
// definition inside the relating one. Its reference designator is null.
func NextAssemblyUsageOccurrence(
	identifier, name, description string, relating, related step.Reference,
) step.Entity {
	return step.NewEntity("NEXT_ASSEMBLY_USAGE_OCCURRENCE",
		step.String(identifier), step.String(name), step.String(description), relating, related, step.Null{},
	)
}

// ItemDefinedTransformation maps the axis placement item1 onto item2. The
// first item lies in the child representation and the second in the parent.
func ItemDefinedTransformation(name, description string, item1, item2 step.Reference) step.Entity {
	return step.NewEntity("ITEM_DEFINED_TRANSFORMATION",
		step.String(name), step.String(description), item1, item2,
	)
}

// ShapeRepresentationRelationshipWithTransformation relates rep1 (the child)
// to rep2 (the parent) through a transformation such as
// ItemDefinedTransformation. It is the complex instance of
// REPRESENTATION_RELATIONSHIP, REPRESENTATION_RELATIONSHIP_WITH_TRANSFORMATION,
// and SHAPE_REPRESENTATION_RELATIONSHIP, with components in alphabetical order.
func ShapeRepresentationRelationshipWithTransformation(
	name, description string, rep1, rep2, transformation step.Reference,
) step.Entity {
	return step.NewComplexEntity(
		step.NewRecord("REPRESENTATION_RELATIONSHIP",
			step.String(name), step.String(description), rep1, rep2,
		),
		step.NewRecord("REPRESENTATION_RELATIONSHIP_WITH_TRANSFORMATION", transformation),
		step.NewRecord("SHAPE_REPRESENTATION_RELATIONSHIP"),
	)
}

// ContextDependentShapeRepresentation attaches a representation relationship
// to the product definition shape of an assembly usage occurrence.
func ContextDependentShapeRepresentation(relationship, definitionShape step.Reference) step.Entity {
	return step.NewEntity("CONTEXT_DEPENDENT_SHAPE_REPRESENTATION",
		relationship, definitionShape,
	)
}
