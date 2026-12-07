# step

`github.com/lestrrat-3d/step` reads and writes ISO 10303-21 clear-text STEP
files with one unnamed DATA section. The `ap214` subpackage supplies
constructors for `AUTOMOTIVE_DESIGN` records.

- `step.NewDecoder(r).Decode()` reads a complete exchange structure and
  returns a read-only `step.Document`. Set `Decoder.Limits` to change the
  input limits. Set `Decoder.AllowUnresolvedReferences` to accept
  references to instances missing from the file.
- `step.NewBuilder(header)` constructs a `Document`. `Add` assigns IDs
  1, 2, … and returns a reference to each entity. `Reserve` and `Define`
  create forward and cyclic references. `Build` validates the result.
- `Document.Write` and `Document.Marshal` write either kind of `Document`.
- `step.DecodeLegacyData` builds the caller's values directly from the
  DATA section using Decad's historical grammar. Other applications use
  `Decoder`.

The decoder defaults to 64 MiB, 1 million DATA entities, and 4 million
parameter values. Nested values can go 256 levels deep. Syntax errors report
a line and byte column.

See the [build example](examples/step_build_example_test.go) for a forward
reference, the [reader example](examples/step_read_example_test.go) for
writing and reading a Cartesian point, the other executable examples in
`examples/`, and the supported Part 21 syntax in `docs/step-design.md`.
