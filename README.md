# step

`github.com/lestrrat-3d/step` reads and writes ISO 10303-21 clear-text STEP
files with one unnamed DATA section. The `ap214` subpackage supplies
constructors for `AUTOMOTIVE_DESIGN` records.

- `step.Read` and `step.ReadWithLimits` validate the complete exchange
  envelope and return a `step.File` with its header and ordered records.
  `File.EntitiesByID` indexes the records by instance ID. Each encoded
  string can occupy up to 32,769 bytes including its quotes.
- `step.ReadDataWithLimits` extracts the first unnamed DATA section.
  It accepts incomplete or missing headers, leaves reference resolution
  to the caller, and returns undecoded strings as `RawString`. Raw strings
  count against the whole-input byte limit. Integer literals outside signed
  64-bit range are returned as `Real` if they round to finite float64 values.
- `step.BuildDataWithLimits` builds the caller's values directly from the
  DATA section using Decad's historical grammar.

The readers default to 64 MiB, 1 million DATA entities, and 4 million
parameter values. Nested values can go 256 levels deep. Syntax errors report
a line and byte column.

See the [reader example](examples/step_read_example_test.go) for writing and
reading a Cartesian point, the other executable examples in `examples/`, and
the supported Part 21 syntax in `docs/step-design.md`.
