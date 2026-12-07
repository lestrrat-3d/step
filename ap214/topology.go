package ap214

import "github.com/lestrrat-3d/step"

// VertexPoint associates a topological vertex with a geometric point.
func VertexPoint(name string, point step.Reference) step.Entity {
	return step.NewEntity("VERTEX_POINT", step.String(name), point)
}

// EdgeCurve associates an edge's endpoints with its geometric curve.
func EdgeCurve(name string, start, end, curve step.Reference, sameSense bool) step.Entity {
	return step.NewEntity("EDGE_CURVE",
		step.String(name), start, end, curve, logical(sameSense),
	)
}

// OrientedEdge uses derived endpoint attributes (*) and a referenced edge.
func OrientedEdge(name string, edge step.Reference, orientation bool) step.Entity {
	return step.NewEntity("ORIENTED_EDGE",
		step.String(name), step.Omitted{}, step.Omitted{}, edge, logical(orientation),
	)
}

// EdgeLoop is an ordered circuit of oriented edges.
func EdgeLoop(name string, edges ...step.Reference) step.Entity {
	return step.NewEntity("EDGE_LOOP",
		step.String(name), refs(edges),
	)
}

// FaceOuterBound marks a face's outer loop.
func FaceOuterBound(name string, loop step.Reference, orientation bool) step.Entity {
	return step.NewEntity("FACE_OUTER_BOUND",
		step.String(name), loop, logical(orientation),
	)
}

// FaceBound marks a face's inner or other loop.
func FaceBound(name string, loop step.Reference, orientation bool) step.Entity {
	return step.NewEntity("FACE_BOUND",
		step.String(name), loop, logical(orientation),
	)
}

// AdvancedFace bounds an analytic surface by face bounds.
func AdvancedFace(name string, surface step.Reference, sameSense bool, bounds ...step.Reference) step.Entity {
	return step.NewEntity("ADVANCED_FACE",
		step.String(name), refs(bounds), surface, logical(sameSense),
	)
}

// ClosedShell collects the faces of a closed shell.
func ClosedShell(name string, faces ...step.Reference) step.Entity {
	return step.NewEntity("CLOSED_SHELL",
		step.String(name), refs(faces),
	)
}

// ManifoldSolidBrep names the outer shell of a solid.
func ManifoldSolidBrep(name string, outer step.Reference) step.Entity {
	return step.NewEntity("MANIFOLD_SOLID_BREP",
		step.String(name), outer,
	)
}

// BrepWithVoids is a solid bounded by an outer shell and void shells.
func BrepWithVoids(name string, outer step.Reference, voids ...step.Reference) step.Entity {
	return step.NewEntity("BREP_WITH_VOIDS",
		step.String(name), outer, refs(voids),
	)
}

// OrientedClosedShell reuses a closed shell with its orientation kept or
// reversed. Its face list is derived (*).
func OrientedClosedShell(name string, shell step.Reference, orientation bool) step.Entity {
	return step.NewEntity("ORIENTED_CLOSED_SHELL",
		step.String(name), step.Omitted{}, shell, logical(orientation),
	)
}
