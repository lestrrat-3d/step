package ap214

import "github.com/lestrrat-3d/step"

// ColourRGB defines a colour by red, green, and blue channels in [0, 1].
func ColourRGB(name string, r, g, b step.Real) step.Entity {
	return step.NewEntity("COLOUR_RGB", step.String(name), r, g, b)
}

// FillAreaStyleColour fills an area with a colour.
func FillAreaStyleColour(name string, colour step.Reference) step.Entity {
	return step.NewEntity("FILL_AREA_STYLE_COLOUR", step.String(name), colour)
}

// FillAreaStyle groups fill styles such as FillAreaStyleColour.
func FillAreaStyle(name string, styles ...step.Reference) step.Entity {
	return step.NewEntity("FILL_AREA_STYLE", step.String(name), refs(styles))
}

// SurfaceStyleFillArea applies a fill area style to a surface.
func SurfaceStyleFillArea(fillArea step.Reference) step.Entity {
	return step.NewEntity("SURFACE_STYLE_FILL_AREA", fillArea)
}

// SurfaceSideStyle groups surface style elements such as SurfaceStyleFillArea.
func SurfaceSideStyle(name string, styles ...step.Reference) step.Entity {
	return step.NewEntity("SURFACE_SIDE_STYLE", step.String(name), refs(styles))
}

// SurfaceStyleUsage applies a side style to the given side of a surface. The
// side is an enumeration literal without dots: "POSITIVE", "NEGATIVE", or
// "BOTH".
func SurfaceStyleUsage(side string, style step.Reference) step.Entity {
	return step.NewEntity("SURFACE_STYLE_USAGE", step.Enumeration(side), style)
}

// PresentationStyleAssignment collects styles such as SurfaceStyleUsage.
func PresentationStyleAssignment(styles ...step.Reference) step.Entity {
	return step.NewEntity("PRESENTATION_STYLE_ASSIGNMENT", refs(styles))
}

// StyledItem assigns presentation styles to a geometric item such as a solid.
func StyledItem(name string, styles []step.Reference, item step.Reference) step.Entity {
	return step.NewEntity("STYLED_ITEM", step.String(name), refs(styles), item)
}

// MechanicalDesignGeometricPresentationRepresentation collects styled items
// in a context.
func MechanicalDesignGeometricPresentationRepresentation(
	name string, context step.Reference, items ...step.Reference,
) step.Entity {
	return step.NewEntity("MECHANICAL_DESIGN_GEOMETRIC_PRESENTATION_REPRESENTATION",
		step.String(name), refs(items), context,
	)
}
