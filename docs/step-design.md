# STEP file package

`github.com/lestrrat-3d/step` reads and writes the common, single-data-section
ISO 10303-21 clear-text exchange file. The root package imports only the Go
standard library and does not depend on a CAD engine.

## Model

The package models the mandatory `FILE_DESCRIPTION`, `FILE_NAME`, and
`FILE_SCHEMA` header records and simple or complex entity instances in one
unnamed `DATA` section. Values cover strings, integers, reals, enumerations,
binary literals, references, aggregates (`List`), typed parameters, omitted
parameters, and nulls. The unnamed section requires exactly one schema, with
an optional numeric object identifier. The caller supplies the timestamp;
writing never reads the clock.

`Document`, `Entity`, `Record`, and `List` have no exported fields. Their
accessors return copies of every slice, so a caller cannot change a
`Document` after `Decode` or `Build` returns it. Copies of a `Document` share
storage, and one `Document` can be read from several goroutines at once.
`Document.All` yields entities in file order for a decoded document and in
ID order for a built one. `Document.Entity` looks an entity up by ID.

## Decoding

`Decoder.Decode` reads the complete exchange structure. It accepts
implementation levels `1;1` and `2;1`, the three mandatory header records in
order, and one unnamed DATA section. It interprets timestamps without a zone
as UTC. It ignores physical line delimiters, including within tokens. It
decodes doubled quotes and backslashes and the `\X\`, `\X2\`, and `\X4\`
escapes, and raw UTF-8 bytes. The legacy `\P\` and `\S\` directives return a
parse error. Each encoded string can occupy up to 32,769 bytes including its
quotes.

Unknown entity names use the same `Entity` representation as known names.
`Decode` accepts any schema identifier that matches the Part 21 syntax and
returns it unchanged in `Header.Schemas`. It does not check entity names or
attribute types against a schema.

References may point forward or form cycles. Duplicate IDs return a
`*ParseError`. By default, a reference to an ID absent from the file returns a
`*ParseError` at the first such reference. With
`Decoder.AllowUnresolvedReferences`, `Decode` keeps those references,
`Document.Entity` reports false for them, and `Document.Write` writes them
unchanged. `Decoder.Limits` bounds the input bytes, DATA entities, and parsed
values. Any error returns a zero `Document`.

## Building

`Builder.Add` assigns IDs 1, 2, … in call order and ignores the ID of its
input entity. `Builder.Reserve` takes the next ID for an entity that
`Builder.Define` supplies later. `Add`, `Reserve`, and `Define` return no
error. `Define` on a reference that is not an open reservation records an
error, and `Build` returns the first such error. `Build` also returns an error
for a reservation never defined, for an invalid header, and for an invalid
entity: an invalid record name, a complex instance without components, a
reference outside 1 to `Len()`, a non-finite real, or a string, enumeration,
or binary literal that cannot be written. `Build` copies the entities, so
later `Add` calls do not change a `Document` it returned.

## Writing

`Document.Write` writes the header, then each entity in `All` order. It writes
`Header.ImplementationLevel`, or `2;1` when that field is empty. It writes
timestamps in RFC 3339 UTC. It writes a string of printable ASCII literally.
For any other string it writes the shortest spelling that uses the `\X\`,
`\X2\`, and `\X4\` escapes, and uses raw UTF-8 only when no escaped spelling
fits in 32,769 bytes.

Decoding the output of `Write` gives the same header, entity order, IDs,
record names, and values as the written `Document`, including Integer versus
Real, typed values, and nesting. Comments, whitespace, timestamp offsets, and
string escape spellings may change.

## Legacy DATA grammar

`DecodeLegacyData` uses Decad's historical DATA grammar. It starts at
the first literal `DATA;` and stops at an uppercase `ENDSEC` prefix.
It keeps physical line breaks in quoted strings, passes strings with
escape directives undecoded, accepts zero instance IDs and references,
and reads typed arguments as lists. It accepts signed leading decimals
such as `-.5` and returns integer literals outside signed 64-bit range
as `Real` when they round to finite float64 values. The caller supplies value
constructors and an insertion function that reports duplicate IDs.
Constructor and insertion inputs can outlive the call. Keep the source
bytes unchanged during parsing and discard the result if parsing fails.

## ap214

`ap214` owns the `AUTOMOTIVE_DESIGN` schema identity and pure constructors
for a focused set of AP214 records: product linkage, assembly structure with
placement transformations, 3D analytic geometry, advanced B-rep topology, the
geometric representation context, and surface colour presentation. It depends
only on `step`, and `step` does not import it. Its constructors fix record names,
field order, and Part 21 encodings; they do not certify EXPRESS WHERE rules,
topological validity, or full AP214 schema conformance. `ap214.NewBuilder`
returns a `step.Builder` whose header names the AP214 schema. The caller adds
the records, passes the returned references to later constructors, and calls
`Build`.
