export const architectureAxes = [
  "training_data",
  "training_objective",
  "architecture",
] as const;

export type ArchitectureAxis = (typeof architectureAxes)[number];
export type AuditVerdict = "accept" | "reject" | "uncertain";
export type FailureType =
  | "reasoning"
  | "generation"
  | "double"
  | "correlated"
  | "architectural";
export type Resolution = "accepted" | "rejected" | "escalated" | "pending";

export interface FusionMindAnswer {
  trace_id: string;
  model_identity: "mdi-m70-fusion";
  content_pointer: string;
  confidence: number;
  meta_moe_routing_path: string[];
  timestamp: string;
}

export interface Base1Audit {
  trace_id: string;
  base_identity: "base_1";
  verdict: AuditVerdict;
  reasoning_pointer: string;
  specific_concern: string | null;
  timestamp: string;
}

export interface Base2Audit {
  trace_id: string;
  base_identity: "base_2";
  verdict: AuditVerdict;
  reasoning_pointer: string;
  specific_concern: string | null;
  internal_routing_divergence: boolean;
  timestamp: string;
}

export interface FusionFailureEvent {
  trace_id: string;
  failure_type: FailureType;
  base_1_verdict: AuditVerdict;
  base_2_verdict: AuditVerdict;
  architecture_axis: ArchitectureAxis;
  resolution: Resolution;
  timestamp: string;
}

export interface FusionFailurePayload
  extends Omit<FusionFailureEvent, "architecture_axis"> {
  architecture_axis_implicated: ArchitectureAxis;
}

export interface ReasoningTraceEvent {
  trace_id: string;
  event_type: string;
  lane_or_actor: string;
  timestamp: string;
  content_pointer?: string;
  model_identity?: string;
  architecture_axis?: ArchitectureAxis | null;
  confidence?: number | null;
  internal_routing_divergence?: boolean | null;
  meta_moe_routing_path?: string[] | null;
}
