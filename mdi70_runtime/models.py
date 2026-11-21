"""Validated value objects shared by the MDI-M70 reference runtime.

These types describe orchestration data; they do not load or merge model
weights. Content is represented by pointers so callers can keep sensitive
prompts and reasoning out of the event log.
"""

from __future__ import annotations

import math
from dataclasses import dataclass
from datetime import datetime, timezone
from enum import Enum


class ArchitectureAxis(str, Enum):
    TRAINING_DATA = "training_data"
    TRAINING_OBJECTIVE = "training_objective"
    ARCHITECTURE = "architecture"


class AuditVerdict(str, Enum):
    ACCEPT = "accept"
    REJECT = "reject"
    UNCERTAIN = "uncertain"


class BaseIdentity(str, Enum):
    BASE_1 = "base_1"
    BASE_2 = "base_2"
    BASE_3_OPTIONAL = "base_3_optional"


class FailureType(str, Enum):
    REASONING = "reasoning"
    GENERATION = "generation"
    DOUBLE = "double"
    CORRELATED = "correlated"
    ARCHITECTURAL = "architectural"


class ReconfigurationResolution(str, Enum):
    ACCEPTED = "accepted"
    REJECTED = "rejected"
    ESCALATED = "escalated"
    PENDING = "pending"


def utc_now() -> str:
    """Return an RFC 3339 UTC timestamp suitable for event payloads."""
    return datetime.now(timezone.utc).isoformat(timespec="seconds").replace(
        "+00:00", "Z"
    )


def _validate_timestamp(value: str) -> None:
    if not isinstance(value, str) or not value:
        raise ValueError("timestamp must be a non-empty RFC 3339 string")
    try:
        parsed = datetime.fromisoformat(value.replace("Z", "+00:00"))
    except ValueError as exc:
        raise ValueError("timestamp must be a valid RFC 3339 string") from exc
    if parsed.tzinfo is None:
        raise ValueError("timestamp must include a timezone")


def _validate_confidence(value: float, field_name: str = "confidence") -> None:
    if not isinstance(value, (int, float)) or not math.isfinite(value):
        raise ValueError(f"{field_name} must be a finite number")
    if not 0.0 <= value <= 1.0:
        raise ValueError(f"{field_name} must be between 0 and 1")


@dataclass(frozen=True)
class QueryProfile:
    """Lightweight features the router may use without inspecting raw text."""

    query_type: str
    multi_domain: bool = False
    single_domain_deep: bool = False
    ambiguous: bool = False

    def __post_init__(self) -> None:
        if not isinstance(self.query_type, str) or not self.query_type.strip():
            raise ValueError("query_type must not be empty")


@dataclass(frozen=True)
class FusionAnswer:
    """A canonical answer plus the required meta-MoE routing trace."""

    trace_id: str
    content_pointer: str
    confidence: float
    meta_moe_routing_path: tuple[str, ...]
    timestamp: str
    model_identity: str = "mdi-m70-fusion"

    def __post_init__(self) -> None:
        if not isinstance(self.trace_id, str) or not self.trace_id.strip():
            raise ValueError("trace_id must not be empty")
        if not isinstance(self.content_pointer, str) or not self.content_pointer.strip():
            raise ValueError("content_pointer must not be empty")
        if self.model_identity != "mdi-m70-fusion":
            raise ValueError("FusionAnswer model_identity must be mdi-m70-fusion")
        _validate_confidence(self.confidence)
        if not isinstance(self.meta_moe_routing_path, (tuple, list)) or not self.meta_moe_routing_path:
            raise ValueError("meta_moe_routing_path is required and must not be empty")
        if any(not isinstance(item, str) or not item.strip() for item in self.meta_moe_routing_path):
            raise ValueError("meta_moe_routing_path entries must not be empty")
        _validate_timestamp(self.timestamp)

    def to_payload(self) -> dict[str, object]:
        return {
            "trace_id": self.trace_id,
            "model_identity": self.model_identity,
            "content_pointer": self.content_pointer,
            "confidence": self.confidence,
            "meta_moe_routing_path": list(self.meta_moe_routing_path),
            "timestamp": self.timestamp,
        }


@dataclass(frozen=True)
class BaseAudit:
    """One base model's validation result; it never selects the final answer."""

    trace_id: str
    base_identity: BaseIdentity
    verdict: AuditVerdict
    reasoning_pointer: str
    timestamp: str
    specific_concern: str | None = None
    internal_routing_divergence: bool | None = None

    def __post_init__(self) -> None:
        if not isinstance(self.trace_id, str) or not self.trace_id.strip():
            raise ValueError("trace_id must not be empty")
        if not isinstance(self.base_identity, BaseIdentity):
            raise ValueError("base_identity must be a BaseIdentity")
        if not isinstance(self.verdict, AuditVerdict):
            raise ValueError("verdict must be an AuditVerdict")
        if not isinstance(self.reasoning_pointer, str) or not self.reasoning_pointer.strip():
            raise ValueError("reasoning_pointer must not be empty")
        _validate_timestamp(self.timestamp)
        if (
            self.base_identity is BaseIdentity.BASE_2
            and self.internal_routing_divergence is None
        ):
            raise ValueError(
                "base_2 audits must record internal_routing_divergence"
            )
        if self.internal_routing_divergence is not None and not isinstance(
            self.internal_routing_divergence, bool
        ):
            raise ValueError("internal_routing_divergence must be a boolean or None")

    def to_payload(self) -> dict[str, object]:
        return {
            "trace_id": self.trace_id,
            "base_identity": self.base_identity.value,
            "verdict": self.verdict.value,
            "reasoning_pointer": self.reasoning_pointer,
            "specific_concern": self.specific_concern,
            "internal_routing_divergence": self.internal_routing_divergence,
            "timestamp": self.timestamp,
        }


@dataclass(frozen=True)
class FusionFailureEvent:
    """A detected fusion failure with a mandatory decorrelation axis."""

    trace_id: str
    failure_type: FailureType
    base_1_verdict: AuditVerdict
    base_2_verdict: AuditVerdict
    architecture_axis: ArchitectureAxis
    resolution: ReconfigurationResolution
    timestamp: str

    def __post_init__(self) -> None:
        if not isinstance(self.trace_id, str) or not self.trace_id.strip():
            raise ValueError("trace_id must not be empty")
        if not isinstance(self.failure_type, FailureType):
            raise ValueError("failure_type must be a FailureType")
        if not isinstance(self.base_1_verdict, AuditVerdict) or not isinstance(
            self.base_2_verdict, AuditVerdict
        ):
            raise ValueError("base verdicts must be AuditVerdict values")
        if not isinstance(self.resolution, ReconfigurationResolution):
            raise ValueError("resolution must be a ReconfigurationResolution")
        if not isinstance(self.architecture_axis, ArchitectureAxis):
            raise ValueError("architecture_axis is required on every failure event")
        _validate_timestamp(self.timestamp)
        if (
            self.failure_type is FailureType.ARCHITECTURAL
            and self.architecture_axis is not ArchitectureAxis.ARCHITECTURE
        ):
            raise ValueError(
                "architectural failures must implicate the architecture axis"
            )

    def to_payload(self) -> dict[str, object]:
        # The blueprint schema calls this field architecture_axis_implicated.
        # Keep the runtime property named architecture_axis to match the
        # non-negotiable event-logging rule.
        return {
            "trace_id": self.trace_id,
            "failure_type": self.failure_type.value,
            "base_1_verdict": self.base_1_verdict.value,
            "base_2_verdict": self.base_2_verdict.value,
            "architecture_axis_implicated": self.architecture_axis.value,
            "resolution": self.resolution.value,
            "timestamp": self.timestamp,
        }
