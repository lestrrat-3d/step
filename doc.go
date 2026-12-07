// Package step reads and writes single-section ISO 10303-21 STEP files.
//
// It models the Part 21 exchange syntax, not an application protocol or CAD
// geometry. A Decoder reads a file into a read-only Document of generic
// entity records. A Builder constructs a Document and assigns its entity IDs.
// Document.Write writes either kind. The package has no dependencies outside
// the Go standard library and does not import a CAD engine.
package step
