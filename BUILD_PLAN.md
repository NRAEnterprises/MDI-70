# MDI-M70 Build Plan

This file is the source of truth for implementation order and progress on
`feat/mdi-m70-runtime-scaffold`. It tracks executable work without changing
the human-owned design documents.

## Build progression

Work from top to bottom. Do not start a later item until its dependencies are
complete. Mark an item **Done** only after its implementation is committed to
this branch and its stated checks pass. Update this plan as the implementation
progresses; do not infer or amend design requirements here.

Toolchain snapshot for this branch: Go 1.26.11 and Node.js 24.22.3 are
available. Node can run TypeScript using built-in type stripping; `tsc` is not
available, so TypeScript has runtime tests but no static type-check result.
Mojo, Rust/Cargo, Elixir/Mix, Julia, CUDA/NVCC, SWI-Prolog, and Mercury are
unavailable.

### Buildable with the current assigned languages

1. **Done — TypeScript wire contracts and payload validation.** Define and
   validate fusion answers, base audit payloads, fusion failures, and trace
   envelopes against the existing schema. Enforce the required
   `meta_moe_routing_path`, base-2 `internal_routing_divergence`, and a
   populated architecture axis on every fusion-failure event. Preserve the
   schema's `architecture_axis_implicated` name when serializing.
   Implemented in `protocol/`; verified with
   `npm run test:protocol`.

2. **Done — Go routing and lane planning.** Implement the specified fusion
   success-rate bands (`>0.90`, `0.50–0.90`, `<0.50`), base-selection
   heuristics, Fast/Fringe/Deep/Canonical lane order, adaptive early exit, and
   per-request Burn Mode. Do not publish to NATS or Kafka from this package.
   Implemented in `router/`; verified with `go test ./...` and `go vet ./...`.

3. **Done — Go reconfiguration decision gate.** Implement the three
   consecutive-signal hysteresis gate, emit a proposal rather than changing a
   live configuration, focus a supplied architectural-dominance signal on
   `meta_moe_routing`, and emit a rollback decision on a reported regression.
   Use the design's explicit 15% fusion-failure threshold only where that
   input is available. Do not invent a definition or measurement window for
   “architectural failures dominate”; accept it as an already-classified
   signal until the design specifies how dominance is measured. Implemented
   in `router/reconfiguration.go`; verified with `go test ./...` and
   `go vet ./...`.

## Unmade tasks — hand off or wait for required inputs

1. **Python + Mojo reasoning, canonical reasoning, RAG, and tensor kernels.**
   Mojo is unavailable. Do not build these areas in Python alone or adapt
   another language's role into Python.

2. **Elixir + Rust deep-lane supervision, fault isolation, and scoring.**
   Elixir/Mix and Rust/Cargo are unavailable.

3. **Julia + CUDA statistical calibration and GPU acceleration.** Julia and
   CUDA/NVCC are unavailable.

4. **Prolog + Mercury formal logic, constraints, and verification.**
   SWI-Prolog and Mercury are unavailable.

5. **Rust + Tokio distributed coordination and state replication.** Rust/Cargo
   is unavailable; this area must not be replaced with Go or TypeScript.

6. **C++/SIMD, OCaml/Menhir, and Racket/Lisp minds.** These are explicitly
   deferred in the design. Leave them unmade unless the design promotes them
   and their toolchains are verified.

7. **DeepSeek-R1/Mixtral weight fusion and model serving.** No model
   checkpoints, tokenizer/embedding bridge assets, or validated
   layer-splicing/SLERP implementation is present in the repository. Do not
   claim a fused model exists or approximate it with orchestration code.

8. **NATS/Kafka transports and durable reasoning-trace storage.** The design
   assigns distributed coordination to Rust/Tokio and names NATS/Kafka, but
   Rust/Cargo is unavailable and this repository has no bus/storage
   configuration. Leave transport and durable-store implementation to an
   appropriately equipped agent.

9. **MCP server/client behavior.** The design names MCP as part of the
   Go/TypeScript role but does not define tool names, input/output contracts,
   or transport behavior. Do not invent those contracts; leave this unmade
   until the design supplies them.

10. **Third-model audits and live reconfiguration.** The repository does not
    specify a model endpoint, access controls, or deployment behavior. A later
    agent may implement these only after those requirements and the serving
    runtime are supplied.
