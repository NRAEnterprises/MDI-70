# AGENTS.md

Read automatically by AI coding harnesses at the start of a session in this
directory. Tells an agent what to load and in what order before touching
anything in this design.

## Load order

1. `ARCHITECTURE.md` — full intent and rationale. Read first, always.
2. `policy.toml` — design constraints. Treat every number as a constraint.
3. `intelligence-config.yaml` — operational config matching the architecture.
4. `schemas.json` — validate any payload against this before emitting it.
5. `agent-manifest.xml` — strict model/role/lane declarations.
6. `mind-map.md` and `tree-map.md` — visual and structural references.

## Non-negotiable constraints (MDI-M70 specific)

- The audit panel is not a judge panel. It validates fusion output; it does
  not adjudicate between candidates.
- The `architecture_axis` field must be populated on every fusion failure
  event. Silent architectural failures defeat the purpose of the three-axis
  decorrelation.
- The meta-MoE routing path must be recorded on every fusion mind answer.
  Without it, architectural failure detection cannot function.
- Base 2's internal expert routing divergence is a first-class signal, not a
  diagnostic detail. Log it, surface it, feed it to the router.
- Blueprint documents are human-only input. Never write to or infer
  amendments into them.
- Ambiguity gets batched into one aggregated question drop.
- Reconfiguration requires hysteresis. No exceptions.
- When architectural failures dominate over reasoning or generation failures,
  the reconfiguration focuses on the meta-MoE routing layer specifically,
  not on the whole fusion.

## When something looks wrong or underspecified

Do not silently work around it. Add it to the batched question block per
`ARCHITECTURE.md` §9.
