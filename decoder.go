package step

import "io"

// Decoder reads one Part 21 exchange structure: the three standard header
// records and one unnamed DATA section. Set its fields before calling Decode.
type Decoder struct {
	// Limits bounds input bytes, DATA entities and values. Zero fields use the
	// defaults.
	Limits ReadLimits
	// AllowUnresolvedReferences accepts references to instances absent from
	// the input. Document.Entity reports false for them, and Document.Write
	// writes them unchanged. The zero value rejects them with a *ParseError.
	// Duplicate IDs and syntax errors are errors either way.
	AllowUnresolvedReferences bool

	r io.Reader
}

// NewDecoder returns a Decoder that reads from r.
func NewDecoder(r io.Reader) *Decoder {
	return &Decoder{r: r}
}

// Decode reads r to EOF within Limits.MaxBytes and returns the validated
// document, or a zero Document and an error. Decode does not modify the
// Decoder.
func (d *Decoder) Decode() (Document, error) {
	p, err := newReader(d.r, d.Limits)
	if err != nil {
		return Document{}, err
	}
	p.allowUnresolved = d.AllowUnresolvedReferences
	return p.document()
}
