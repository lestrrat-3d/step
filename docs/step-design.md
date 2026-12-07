# STEP file package

`github.com/lestrrat-3d/step` reads and writes the common, single-data-section
ISO 10303-21 clear-text exchange file. The root package imports only the Go
standard library and does not depend on a CAD engine.

The package models the mandatory `FILE_DESCRIPTION`, `FILE_NAME`, and
`FILE_SCHEMA` header records and simple or complex entity instances in one unnamed
`DATA` section. Values cover strings, integers, reals, enumerations, binary literals,
references, aggregates, typed parameters, omitted parameters, and nulls. It writes
implementation level `2;1`, using ASCII string control directives for non-ASCII
characters. The unnamed section requires exactly one schema, with an optional
numeric object identifier. The caller supplies the timestamp; writing never
reads the clock.

`File.Write` validates the entire model before touching the writer. It rejects
invalid tokens, non-finite reals, duplicate entity IDs, and references to IDs
absent from the file. It checks Part 21 syntax and the header's basic EXPRESS
shape, but does not claim that entity names, attribute types, or relationships
conform to a particular application protocol schema.

`Read` consumes the complete exchange file and returns a `File`. It accepts
implementation levels `1;1` and `2;1`, the three mandatory header records in
order, and one unnamed DATA section. It interprets timestamps without a zone
as UTC. It ignores physical line delimiters, including within tokens.
It decodes doubled quotes and backslashes and the `\X\`, `\X2\`, and
`\X4\` escapes. The legacy `\P\` and `\S\` directives return a parse error.
Unknown entity names use the same `Entity` representation as known names.
References may point forward or form cycles. Duplicate IDs and references
to missing instances return a parse error.

The reader preserves entity order, and `File.EntitiesByID` builds a lookup map.
Reading a file emitted by `File.Write` within the reader's limits preserves
its values. Rewriting a file normalizes its formatting, timestamps, and
implementation level. See `ReadLimits` for the configurable input limits.

`ReadDataWithLimits` reads the first unnamed DATA section and accepts an
omitted or incomplete exchange envelope. It returns undecoded strings as
`RawString` and leaves reference resolution to the caller. The input byte
limit covers the entire input, including raw strings. Entity and value limits
apply to the selected section, and duplicate IDs and invalid record syntax
remain errors.

`BuildDataWithLimits` uses Decad's historical DATA grammar. It starts at
the first literal `DATA;` and stops at an uppercase `ENDSEC` prefix.
It keeps physical line breaks in quoted strings, accepts zero instance
IDs and references, and reads typed arguments as lists. It accepts
signed leading decimals such as `-.5`. The caller supplies value
constructors and an insertion function that reports duplicate IDs.
Constructor and insertion inputs can outlive the call. Keep the source
bytes unchanged during parsing and discard the result if parsing fails.

`ap214` owns the `AUTOMOTIVE_DESIGN` schema identity and pure constructors
for a focused set of AP214 records: product linkage, assembly structure with
placement transformations, 3D analytic geometry, advanced B-rep topology, the
geometric representation context, and surface colour presentation. It depends
only on `step`, and `step` does not import it. Its constructors fix record names,
field order, and Part 21 encodings; they do not certify EXPRESS WHERE rules,
topological validity, or full AP214 schema conformance. A caller supplies the
records and their references, and uses `step.File.Write` to serialize them.
