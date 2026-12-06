# step

`github.com/lestrrat-3d/step` reads and writes ISO 10303-21 clear-text STEP
files with one unnamed DATA section. `step.Read` returns a `step.File` with
the header and ordered entity records, including entity names from unknown
schemas. `File.EntitiesByID` indexes those records by instance ID. The
`ap214` subpackage supplies constructors for `AUTOMOTIVE_DESIGN` records.

The reader defaults to 64 MiB, 1 million DATA entities, and 4 million parameter
values. `step.ReadWithLimits` sets those limits. Nested values can go 256
levels deep, and each encoded string can occupy up to 32,769 bytes including its
quotes. Syntax errors report a line and byte column.

See the executable examples in `examples/` and the supported Part 21 syntax
in `docs/step-design.md`.
