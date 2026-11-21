# MDI-M70 runtime implementation

Implementation follows the language-to-role assignments in the design. The
router and external payload-protocol slice will use Go and TypeScript,
respectively. No Python replacement is used for areas assigned to other
language pairs.

The local environment has Go and Node.js with native TypeScript type
stripping. It does not have `tsc`, Mojo, Rust, Elixir, Julia/CUDA, Prolog, or
Mercury. The unavailable language areas remain unimplemented; no substitute
implementation will be added. TypeScript runtime tests do not replace static
type checking.

The current implementation contains the Go routing rules and a TypeScript
validator for fusion answers, base-2 audit signals, fusion failures, and trace
envelopes. The design repository contains no model checkpoints or serving
infrastructure, so these components do not load or merge models or connect to
NATS/Kafka.

Run the available tests from the repository root with `go test ./...` and
`npm run test:protocol`.
