import assert from "node:assert/strict";
import test from "node:test";
import {
  toSchemaPayload,
  validateBase1Audit,
  validateBase2Audit,
  validateFusionFailureEvent,
  validateFusionMindAnswer,
  validateTraceEvent,
} from "./validate.ts";

const validAnswer = {
  trace_id: "trace-1",
  model_identity: "mdi-m70-fusion",
  content_pointer: "memory://trace-1/answer",
  confidence: 0.92,
  meta_moe_routing_path: ["dense_reasoning", "mixtral.expert_4"],
  timestamp: "2026-11-21T12:00:00Z",
};

test("fusion answer requires a recorded meta-MoE route", () => {
  assert.equal(validateFusionMindAnswer(validAnswer).trace_id, "trace-1");
  assert.throws(
    () =>
      validateFusionMindAnswer({
        ...validAnswer,
        meta_moe_routing_path: [],
      }),
    /meta_moe_routing_path/,
  );
  assert.throws(
    () =>
      validateTraceEvent({
        event_type: "fusion_mind_answer",
        lane_or_actor: "canonical",
        ...validAnswer,
        meta_moe_routing_path: [],
      }),
    /meta_moe_routing_path/,
  );
});

test("base-2 audit requires the internal routing divergence signal", () => {
  const base2Audit = {
    trace_id: "trace-1",
    base_identity: "base_2",
    verdict: "accept",
    reasoning_pointer: "memory://trace-1/base-2",
    specific_concern: null,
    internal_routing_divergence: false,
    timestamp: "2026-11-21T12:00:00Z",
  };
  assert.equal(
    validateBase2Audit(base2Audit).internal_routing_divergence,
    false,
  );
  const { internal_routing_divergence: _omitted, ...missingSignal } = base2Audit;
  assert.throws(() => validateBase2Audit(missingSignal), /internal_routing_divergence/);
});

test("base-1 audit validates its reasoning verdict payload", () => {
  const base1Audit = {
    trace_id: "trace-1",
    base_identity: "base_1",
    verdict: "reject",
    reasoning_pointer: "memory://trace-1/base-1",
    specific_concern: "missing supporting evidence",
    timestamp: "2026-11-21T12:00:00Z",
  };
  assert.equal(validateBase1Audit(base1Audit).verdict, "reject");
  assert.throws(
    () => validateBase1Audit({ ...base1Audit, verdict: "approve" }),
    /verdict/,
  );
});

test("fusion failure requires architecture axis and serializes to schema field", () => {
  const failure = {
    trace_id: "trace-1",
    failure_type: "architectural",
    base_1_verdict: "accept",
    base_2_verdict: "accept",
    architecture_axis: "architecture",
    resolution: "pending",
    timestamp: "2026-11-21T12:00:00Z",
  };
  assert.equal(
    toSchemaPayload(validateFusionFailureEvent(failure))
      .architecture_axis_implicated,
    "architecture",
  );
  assert.throws(
    () => validateFusionFailureEvent({ ...failure, architecture_axis: null }),
    /architecture_axis/,
  );
  assert.throws(
    () =>
      validateFusionFailureEvent({
        ...failure,
        architecture_axis: "training_data",
      }),
    /architectural failure/,
  );
});

test("failure trace events cannot omit architecture axis", () => {
  assert.throws(
    () =>
      validateTraceEvent({
        event_type: "fusion_failure_detected",
        trace_id: "trace-1",
        lane_or_actor: "audit_panel",
        timestamp: "2026-11-21T12:00:00Z",
      }),
    /architecture_axis/,
  );
});

test("base-2 trace event validates the routing signal on its event envelope", () => {
  const event = {
    event_type: "base_2_audit",
    trace_id: "trace-1",
    lane_or_actor: "audit_panel",
    timestamp: "2026-11-21T12:00:00Z",
    internal_routing_divergence: true,
  };
  assert.doesNotThrow(() => validateTraceEvent(event));
  assert.throws(
    () =>
      validateTraceEvent({
        ...event,
        internal_routing_divergence: undefined,
      }),
    /internal_routing_divergence/,
  );
});

test("trace event requires its common envelope fields", () => {
  assert.throws(
    () => validateTraceEvent({ event_type: "lane_pass_started" }),
    /trace_id/,
  );
});
