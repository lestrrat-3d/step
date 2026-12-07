package ap214

import "github.com/lestrrat-3d/step"

// CartesianPoint describes a point in the representation context's length
// unit. AP214 allows other coordinate dimensions; this constructor is 3D.
func CartesianPoint(name string, xyz [3]step.Real) step.Entity {
	return step.NewEntity("CARTESIAN_POINT",
		step.String(name), step.NewList(xyz[0], xyz[1], xyz[2]),
	)
}

// Direction describes direction ratios. The ratios must not all be zero.
func Direction(name string, ratios [3]step.Real) step.Entity {
	return step.NewEntity("DIRECTION",
		step.String(name), step.NewList(ratios[0], ratios[1], ratios[2]),
	)
}

// Axis2Placement3D places an origin and two directions. AP214 permits absent
// directions, but this constructor uses explicit axis and reference direction.
func Axis2Placement3D(name string, location, axis, refDirection step.Reference) step.Entity {
	return step.NewEntity("AXIS2_PLACEMENT_3D",
		step.String(name), location, axis, refDirection,
	)
}

// Plane defines an infinite plane from a 3D placement.
func Plane(name string, placement step.Reference) step.Entity {
	return step.NewEntity("PLANE", step.String(name), placement)
}

// CylindricalSurface defines a cylinder; radius uses the context's length unit.
func CylindricalSurface(name string, placement step.Reference, radius step.Real) step.Entity {
	return step.NewEntity("CYLINDRICAL_SURFACE",
		step.String(name), placement, radius,
	)
}

// Circle defines a circle; radius uses the context's length unit.
func Circle(name string, placement step.Reference, radius step.Real) step.Entity {
	return step.NewEntity("CIRCLE",
		step.String(name), placement, radius,
	)
}

// ToroidalSurface defines a torus around the placement's axis. majorRadius is the distance from the axis to the
// tube's centre circle and minorRadius is the tube radius; both use the context's length unit.
func ToroidalSurface(
	name string, placement step.Reference, majorRadius, minorRadius step.Real,
) step.Entity {
	return step.NewEntity("TOROIDAL_SURFACE",
		step.String(name), placement, majorRadius, minorRadius,
	)
}

// SphericalSurface defines a sphere centred on the placement's origin; radius uses the context's length unit.
func SphericalSurface(name string, placement step.Reference, radius step.Real) step.Entity {
	return step.NewEntity("SPHERICAL_SURFACE",
		step.String(name), placement, radius,
	)
}

// Ellipse defines an ellipse in the placement's plane. semiAxis1 lies along the placement's reference direction and
// semiAxis2 along the perpendicular in that plane; both use the context's length unit.
func Ellipse(name string, placement step.Reference, semiAxis1, semiAxis2 step.Real) step.Entity {
	return step.NewEntity("ELLIPSE",
		step.String(name), placement, semiAxis1, semiAxis2,
	)
}

// Vector combines a direction with a magnitude in the context's length unit.
func Vector(name string, orientation step.Reference, magnitude step.Real) step.Entity {
	return step.NewEntity("VECTOR",
		step.String(name), orientation, magnitude,
	)
}

// Line defines a line from a point and a vector.
func Line(name string, point, direction step.Reference) step.Entity {
	return step.NewEntity("LINE",
		step.String(name), point, direction,
	)
}
