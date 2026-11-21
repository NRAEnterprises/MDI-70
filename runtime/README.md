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

The design repository contains no model checkpoints or serving
infrastructure. This code will implement only the executable routing and
protocol contracts supported by the available, assigned languages.