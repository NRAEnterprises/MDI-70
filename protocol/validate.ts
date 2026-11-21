import {
  architectureAxes,
  type ArchitectureAxis,
  type AuditVerdict,
  type Base1Audit,
  type Base2Audit,
  type FailureType,
  type FusionFailureEvent,
  type FusionFailurePayload,
  type FusionMindAnswer,
  type Resolution,
} from "./types.ts";

const auditVerdicts: readonly string[] = ["accept", "reject", "uncertain"];
const failureTypes: readonly string[] = [
  "reasoning",
  "generation",
  "double",
  "correlated",
  "architectural",
];
const resolutions: readonly string[] = [
  "accepted",
  "rejected",
  "escalated",
  "pending",
];
const traceEventTypes: readonly string[] = [
  "lane_pass_started",
  "lane_pass_completed",
  "lane_cancelled",
  "fusion_mind_answer",
  "base_1_audit",
  "base_2_audit",
  "third_audit",
  "fusion_failure_detected",
  "fusion_failure_resolution",
  "architectural_divergence_detected",
  "toolkit_checkout",
  "toolkit_return",
  "reconfig_triggered",
  "reconfig_rolled_back",
];

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function requireNonEmptyString(value: unknown, field: string): string {
  if (typeof value !== "string" || value.trim() === "") {
    throw new TypeError(`${field} must be a non-empty string`);
  }
  return value;
}

function requireTimestamp(value: unknown): string {
  const timestamp = requireNonEmptyString(value, "timestamp");
  if (!Number.isFinite(Date.parse(timestamp))) {
    throw new TypeError("timestamp must be a valid date-time");
  }
  return timestamp;
}

function requireVerdict(value: unknown, field: string): AuditVerdict {
  if (typeof value !== "string" || !auditVerdicts.includes(value)) {
    throw new TypeError(`${field} must be accept, reject, or uncertain`);
  }
  return value as AuditVerdict;
}

function requireAxis(value: unknown): ArchitectureAxis {
  if (
    typeof value !== "string" ||
    !architectureAxes.includes(value as ArchitectureAxis)
  ) {
    throw new TypeError("architecture_axis must name a decorrelation axis");
  }
  return value as ArchitectureAxis;
}

export function validateFusionMindAnswer(value: unknown): FusionMindAnswer {
  if (!isRecord(value)) {
    throw new TypeError("fusion answer must be an object");
  }
  requireNonEmptyString(value.trace_id, "trace_id");
  requireNonEmptyString(value.content_pointer, "content_pointer");
  if (value.model_identity !== "mdi-m70-fusion") {
    throw new TypeError("model_identity must be mdi-m70-fusion");
  }
  if (
    typeof value.confidence !== "number" ||
    !Number.isFinite(value.confidence) ||
    value.confidence < 0 ||
    value.confidence > 1
  ) {
    throw new TypeError("confidence must be between 0 and 1");
  }
  if (
    !Array.isArray(value.meta_moe_routing_path) ||
    value.meta_moe_routing_path.length === 0 ||
    value.meta_moe_routing_path.some(
      (entry) => typeof entry !== "string" || entry.trim() === "",
    )
  ) {
    throw new TypeError("meta_moe_routing_path is required and must not be empty");
  }
  requireTimestamp(value.timestamp);
  return value as unknown as FusionMindAnswer;
}

export function validateBase2Audit(value: unknown): Base2Audit {
  if (!isRecord(value)) {
    throw new TypeError("base_2 audit must be an object");
  }
  requireNonEmptyString(value.trace_id, "trace_id");
  if (value.base_identity !== "base_2") {
    throw new TypeError("base_identity must be base_2");
  }
  requireVerdict(value.verdict, "verdict");
  requireNonEmptyString(value.reasoning_pointer, "reasoning_pointer");
  if (typeof value.internal_routing_divergence !== "boolean") {
    throw new TypeError("internal_routing_divergence must be recorded as a boolean");
  }
  if (
    value.specific_concern !== null &&
    typeof value.specific_concern !== "string"
  ) {
    throw new TypeError("specific_concern must be a string or null");
  }
  requireTimestamp(value.timestamp);
  return value as unknown as Base2Audit;
}

export function validateBase1Audit(value: unknown): Base1Audit {
  if (!isRecord(value)) {
    throw new TypeError("base_1 audit must be an object");
  }
  requireNonEmptyString(value.trace_id, "trace_id");
  if (value.base_identity !== "base_1") {
    throw new TypeError("base_identity must be base_1");
  }
  requireVerdict(value.verdict, "verdict");
  requireNonEmptyString(value.reasoning_pointer, "reasoning_pointer");
  if (
    value.specific_concern !== null &&
    typeof value.specific_concern !== "string"
  ) {
    throw new TypeError("specific_concern must be a string or null");
  }
  requireTimestamp(value.timestamp);
  return value as unknown as Base1Audit;
}

export function validateFusionFailureEvent(
  value: unknown,
): FusionFailureEvent {
  if (!isRecord(value)) {
    throw new TypeError("fusion failure event must be an object");
  }
  requireNonEmptyString(value.trace_id, "trace_id");
  if (
    typeof value.failure_type !== "string" ||
    !failureTypes.includes(value.failure_type)
  ) {
    throw new TypeError("failure_type is not supported");
  }
  requireVerdict(value.base_1_verdict, "base_1_verdict");
  requireVerdict(value.base_2_verdict, "base_2_verdict");
  const axis = requireAxis(value.architecture_axis);
  if (value.failure_type === "architectural" && axis !== "architecture") {
    throw new TypeError("architectural failure must implicate architecture");
  }
  if (
    typeof value.resolution !== "string" ||
    !resolutions.includes(value.resolution)
  ) {
    throw new TypeError("resolution is not supported");
  }
  requireTimestamp(value.timestamp);
  return value as unknown as FusionFailureEvent;
}

export function toSchemaPayload(
  event: FusionFailureEvent,
): FusionFailurePayload {
  const validated = validateFusionFailureEvent(event);
  const { architecture_axis, ...rest } = validated;
  return {
    ...rest,
    architecture_axis_implicated: architecture_axis,
  };
}

export function validateTraceEvent(value: unknown): void {
  if (!isRecord(value)) {
    throw new TypeError("trace event must be an object");
  }
  requireNonEmptyString(value.trace_id, "trace_id");
  const eventType = requireNonEmptyString(value.event_type, "event_type");
  if (!traceEventTypes.includes(eventType)) {
    throw new TypeError("event_type is not supported");
  }
  requireNonEmptyString(value.lane_or_actor, "lane_or_actor");
  requireTimestamp(value.timestamp);
  if (
    eventType === "fusion_failure_detected" ||
    eventType === "architectural_divergence_detected"
  ) {
    requireAxis(value.architecture_axis);
  }
  if (eventType === "fusion_mind_answer") {
    validateFusionMindAnswer(value);
  }
  if (
    eventType === "base_2_audit" &&
    typeof value.internal_routing_divergence !== "boolean"
  ) {
    throw new TypeError(
      "base_2 audit trace must record internal_routing_divergence as a boolean",
    );
  }
}
