package ap214

import "github.com/lestrrat-3d/step"

// Schema is the AP214 EXPRESS schema name in FILE_SCHEMA.
const Schema = "AUTOMOTIVE_DESIGN"

// NewBuilder returns a step.Builder for an AP214 file. It sets
// header.Schemas to Schema; the caller's header is not modified.
func NewBuilder(header step.Header) *step.Builder {
	header.Schemas = []string{Schema}
	return step.NewBuilder(header)
}

func refs(ids []step.Reference) step.List { return step.NewList(ids...) }

func logical(value bool) step.Enumeration {
	if value {
		return step.Enumeration("T")
	}
	return step.Enumeration("F")
}
