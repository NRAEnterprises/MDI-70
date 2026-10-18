# Multi-Dimensional Intelligence Architecture — Master Blueprint

## MDI-M70: Reasoning-Generation Fusion Model (Mistral Variant)

> Human-facing reference. Machine-readable versions live alongside this file.
> Update this file first when the design changes, then propagate.

---

## 1. Core Concept

One mind, experienced by the user as a single entity, backed by multiple
concurrent reasoning lanes at different depth/cost tradeoffs, merged by an
arbitration layer into one coherent answer.

Depth is not simultaneous cognition inside one model call. It is parallel
branches that do not block each other, arriving and merging as they finish.

MDI-M70 realizes this through **two architecturally distinct base models
fused into a single fusion mind**. The reasoning base is dense. The generation
base is a Mixture-of-Experts with sliding window attention. The fusion is a
meta-MoE: a mixture of experts inside a mixture of experts.

---

## 2. Thought Lanes

| Lane      | Purpose                                    | Bus                       | Persistence         | Typical Trigger                      |
| --------- | ------------------------------------------ | ------------------------- | ------------------- | ------------------------------------ |
| Fast      | Cache hit / cheap model / heuristic scorer | NATS                      | Ephemeral           | Default first pass                   |
| Fringe    | Speculative branches, mostly discarded     | NATS (JetStream optional) | Ephemeral           | Routing classifier flags ambiguity   |
| Deep      | Full multi-pass reasoning chain            | Kafka                     | Durable, replayable | Fast lane confidence below threshold |
| Canonical | Arbitration / merge / final answer         | Consumer of both buses    | N/A                 | Always runs last                     |

**Fusion Mind placement:** The canonical layer is served by MDI-M70-Fusion.
The two base models audit its output in parallel after the answer is produced.

**Adaptive threshold:** The score required to early-exit scales with query
difficulty as assessed by the routing classifier.

**Cooperative cancellation:** When canonical decides a result is sufficient,
it publishes `cancel.{trace_id}` to the bus. Lanes finish their current write
before stopping.

**Burn Mode:** Per-request flag that disables early-exit entirely and lifts
the compute ceiling for that request only.

---

## 3. Language Assignment

Six fused minds, each pairing a full mind with a specific accelerator.

| Fused Mind       | Cognitive Role                                       | Why Fused                                              |
| ---------------- | ---------------------------------------------------- | ------------------------------------------------------ |
| Elixir + Rust    | Deep-lane supervision, fault isolation, scoring math | Supervision needs fault tolerance; scoring needs speed |
| Python + Mojo    | Deep/canonical reasoning, RAG, tensor kernels        | Reasoning needs orchestration; attention needs speed   |
| Go + TypeScript  | Internal routing, external protocol, MCP             | Transport needs throughput; protocol needs flexibility |
| Julia + C++/CUDA | Statistical calibration, GPU acceleration            | Stats need correctness; calibration needs GPU          |
| Prolog + Mercury | Formal logic, constraint solving, verification       | Logic needs unification; proofs need type safety       |
| Rust + Tokio     | Distributed coordination, state replication          | Coordination needs safety; async needs runtime         |

**Deferred:** C++ + SIMD (signal processing), OCaml + Menhir (grammar reasoning),
Racket + Lisp (meta-reflection).

**Ratio rule:** "Fused mind" means a mind with an independent cognitive role.
Promotion of an adapter to a full mind requires demonstrating independent
reasoning about content, not just speed.

---

## 3.5 Model Composition

Two base models, one fusion mind, three-axis decorrelation.

| Component   | Model                         | Architecture          | Cognitive Identity | Failure Mode                                  |
| ----------- | ----------------------------- | --------------------- | ------------------ | --------------------------------------------- |
| Base 1      | DeepSeek-R1-Distill-Llama-70B | Dense, full attention | The Mathematician  | Over-formalization, missing practical context |
| Base 2      | Mixtral 8x22B                 | MoE + sliding window  | The Coordinator    | Routing gaps, local-context tunnel vision     |
| Fusion Mind | MDI-M70-Fusion                | Meta-MoE              | Emergent hybrid    | Produces answers neither base would alone     |

**Merge technique:** Layer splicing + SLERP merging with an architecture-aware
bridge that handles MoE-to-dense splicing and sliding-window-to-full-attention
alignment.

**Decorrelation guarantee:** The two bases differ in:

1. **Training data** — DeepSeek reasoning dataset vs. Mistral's multilingual corpus
2. **Training objective** — chain-of-thought distillation vs. instruction tuning
3. **Architecture** — dense full attention vs. MoE sliding window attention

That third axis is what MDI-70 cannot match. Qwen is dense. Mixtral is MoE.
Their errors are decorrelated _by construction_, not just by training.

**The meta-MoE property:** Mixtral is internally a mixture of 8 experts.
Fusing it with a dense reasoning base creates a mixture inside a mixture. The
fusion mind's routing layer must decide, at the token level, whether to engage
Mixtral's expert routing, the dense reasoning path, or both. This is a genuine
architectural novelty that MDI-70 cannot replicate.

---

## 4. Audit Panel (Inverted Judge System)

The panel's role is not adjudication. It is **validation of whether the fusion
is working**.

**Structure:** Two-base audit + optional third-base audit.

1. **Base 1 audit** — Reasoning-oriented validation.
2. **Base 2 audit** — Pattern-oriented validation. For Mixtral, this audit is
   _internally routed_ through its expert layer, meaning it examines the fusion
   mind's output from multiple expert perspectives simultaneously.
3. **Third audit** — Triggered only when the first two are correlated, or when
   escalation signals fire. Candidates: Llama-3.3-70B-Instruct or Mistral-Large.

**Flow:** Fusion mind produces answer. Bases audit in parallel. Answer returned
with annotations. If audits disagree, escalation is triggered.

**Escalation triggers (diagnostic, not adjudicative):**

- Low confidence from the fusion mind
- Branch disagreement between the bases
- Retrieval contradiction with the event store
- Historical weak spots for this query type
- **New for MDI-M70:** Architectural disagreement — when Mixtral's internal
  expert routing produces a different verdict than its surface-level output

---

## 4.5 Fusion Failure Detection

The panel detects **fusion failure** — cases where the fusion mind produces
something neither base would have produced alone.

| Failure Type        | Signature                                             | Meaning                                      |
| ------------------- | ----------------------------------------------------- | -------------------------------------------- |
| Reasoning           | Base 1 flags, Base 2 doesn't                          | Fusion lost reasoning rigor                  |
| Generation          | Base 2 flags, Base 1 doesn't                          | Fusion lost generative breadth               |
| Double              | Both flag                                             | Fusion produced something neither base would |
| Correlated          | Both flag for different reasons                       | Strongest signal of specific failure mode    |
| Architectural (new) | Mixtral's expert routing diverges from surface output | Meta-MoE routing failure                     |

The **architectural failure** type is unique to MDI-M70. It detects cases where
the fusion mind's answer looks coherent at the surface but the internal expert
routing disagreed. This is a silent failure mode that MDI-70 cannot have
because Qwen has no internal routing to diverge.

Every detected failure is logged with: query type, fusion mind's answer, base
1 verdict, base 2 verdict, divergence type, and resolution.

---

## 5. Routing Classifier

Sits in front of the whole system. Decides which lanes and which model
configuration a query needs.

**Routing hierarchy (empirical, from the event store):**

1. If query type has >90% fusion success rate → route to fusion mind directly.
2. If query type has 50–90% fusion success rate → route to fusion mind with
   base audit enabled.
3. If query type has <50% fusion success rate → route to individual base,
   selection empirical from the event store.

**New for MDI-M70:** When routing to an individual base, the classifier also
records whether the query features favor Mixtral's MoE routing (multi-domain
queries, code+reasoning mixes) or DeepSeek's dense path (single-domain deep
reasoning). This feeds the router calibration store.

---

## 6. Toolkit Deployment & Pooling

**Default:** Shared resource pool. Pool size is set empirically from measured
concurrent demand via the reasoning-trace store.

**Ceiling case:** Full duplication (documented, not default). Requires an
explicit trigger. Degrades back to shared-pool mode automatically.

---

## 7. Shift Rotation & Marathon Mode

- Teams rotate in staggered shifts, offset 20–30 minutes, with overlap.
- Shared experience is an append-only log.
- All-idle threshold: ≥5 minutes of full-system idle.
- **Marathon Mode:** Suspends shift rotation. Mid-cycle triggers apply at the
  next natural rotation point.

---

## 8. Reasoning-Trace Event Store

Every pass, every branch's intermediate output, every audit verdict, every
fusion failure is a queryable event with lineage.

**Fields:** `trace_id`, `parent_event_id`, `model_identity`, `branch`,
`pass_number`, `confidence`, `content_pointer`, **`architecture_axis`** (new).

**Partition by:** `[project_id, model_identity]`.

**New for MDI-M70:** The `architecture_axis` field records which of the three
decorrelation axes triggered the event (training_data, training_objective,
architecture). This lets the router learn which axis is most predictive for
which query type.

**Feeds:** Classifier calibration, judge drift detection, eval harness,
toolkit pool sizing, feedback reweighting, fusion failure analysis, router
calibration.

---

## 9. Governance / Vault Boundary

- **Vault** is operational ground truth: policy, metrics, live state.
- **Blueprint documents** are the human-controlled input channel, one-directional.
- **Question batching:** Ambiguity escalates as one aggregated block.
- **Stage gates:** Named pass/fail criteria per stage.

---

## 10. Growth / Self-Refinement Loop

1. Event store accumulates outcome data per branch, per fused mind, per audit
   verdict, per architecture axis.
2. Feedback-driven reweighting adjusts canonical's trust per query-type.
3. **Input Evaluation Command** halts, re-evaluates, resets, resumes.
   Requires hysteresis and rollback.

**Fusion failure threshold:** If fusion failure rate exceeds 15% for a query
type, reconfiguration is considered.

**New for MDI-M70:** If architectural failures dominate (rather than reasoning
or generation failures), the meta-MoE routing layer is the problem, and the
reconfiguration focuses there instead of on the whole fusion.
