"""Append-only, in-memory trace primitives for the reference runtime."""

from __future__ import annotations

from dataclasses import dataclass, field
from enum import Enum
from uuid import uuid4

from .models import (
    ArchitectureAxis,
    _validate_confidence,
    _validate_timestamp,
    utc_now,
)


class EventType(str, Enum):
    LANE_PASS_STARTED = "lane_pass_started"
    LANE_PASS_COMPLETED = "lane_pass_completed"
    LANE_CANCELLED = "lane_cancelled"
    FUSION_MIND_ANSWER = "fusion_mind_answer"
    BASE_1_AUDIT = "base_1_audit"
    BASE_2_AUDIT = "base_2_audit"
    THIRD_AUDIT = "third_audit"
    FUSION_FAILURE_DETECTED = "fusion_failure_detected"
    FUSION_FAILURE_RESOLUTION = "fusion_failure_resolution"
    ARCHITECTURAL_DIVERGENCE_DETECTED = "architectural_divergence_detected"
    TOOLKIT_CHECKOUT = "toolkit_checkout"
    TOOLKIT_RETURN = "toolkit_return"
    RECONFIG_TRIGGERED = "reconfig_triggered"
    RECONFIG_ROLLED_BACK = "reconfig_rolled_back"


@dataclass(frozen=True)
class TraceEvent:
    trace_id: str
    event_type: EventType
    lane_or_actor: str
    content_pointer: str
    model_identity: str | None = None
    parent_event_id: str | None = None
    pass_number: int | None = None
    confidence: float | None = None
    architecture_axis: ArchitectureAxis | None = None
    meta_moe_routing_path: tuple[str, ...] | None = None
    internal_routing_divergence: bool | None = None
    timestamp: str = field(default_factory=utc_now)
    event_id: str = field(default_factory=lambda: str(uuid4()))

    def __post_init__(self) -> None:
        if not isinstance(self.trace_id, str) or not self.trace_id.strip():
            raise ValueError("trace_id must not be empty")
        if not isinstance(self.event_type, EventType):
            raise ValueError("event_type must be an EventType")
        if not isinstance(self.lane_or_actor, str) or not self.lane_or_actor.strip():
            raise ValueError("lane_or_actor must not be empty")
        if not isinstance(self.content_pointer, str) or not self.content_pointer.strip():
            raise ValueError("content_pointer must not be empty")
        if not isinstance(self.event_id, str) or not self.event_id.strip():
            raise ValueError("event_id must not be empty")
        if self.pass_number is not None and self.pass_number < 0:
            raise ValueError("pass_number must be non-negative")
        if self.confidence is not None:
            _validate_confidence(self.confidence)
        _validate_timestamp(self.timestamp)
        if self.architecture_axis is not None and not isinstance(
            self.architecture_axis, ArchitectureAxis
        ):
            raise ValueError("architecture_axis must be an ArchitectureAxis or None")
        if self.internal_routing_divergence is not None and not isinstance(
            self.internal_routing_divergence, bool
        ):
            raise ValueError("internal_routing_divergence must be a boolean or None")
        if self.event_type in {
            EventType.FUSION_FAILURE_DETECTED,
            EventType.ARCHITECTURAL_DIVERGENCE_DETECTED,
        } and self.architecture_axis is None:
            raise ValueError("fusion failure trace events require architecture_axis")
        if self.event_type is EventType.FUSION_MIND_ANSWER:
            if self.model_identity != "mdi-m70-fusion":
                raise ValueError("fusion answer traces require mdi-m70-fusion identity")
            if not self.meta_moe_routing_path:
                raise ValueError("fusion answer traces require meta-MoE routing path")
        if self.event_type is EventType.BASE_2_AUDIT:
            if self.internal_routing_divergence is None:
                raise ValueError(
                    "base_2 audit traces must record internal routing divergence"
                )

    def to_payload(self) -> dict[str, object]:
        return {
            "event_id": self.event_id,
            "trace_id": self.trace_id,
            "parent_event_id": self.parent_event_id,
            "event_type": self.event_type.value,
            "lane_or_actor": self.lane_or_actor,
            "model_identity": self.model_identity,
            "pass_number": self.pass_number,
            "confidence": self.confidence,
            "content_pointer": self.content_pointer,
            "architecture_axis": (
                self.architecture_axis.value if self.architecture_axis else None
            ),
            "meta_moe_routing_path": (
                list(self.meta_moe_routing_path)
                if self.meta_moe_routing_path is not None
                else None
            ),
            "internal_routing_divergence": self.internal_routing_divergence,
            "timestamp": self.timestamp,
        }


class TraceStore:
    """Minimal append-only store; a durable NATS/Kafka adapter can replace it."""

    def __init__(self) -> None:
        self._events: list[TraceEvent] = []
        self._event_ids: set[str] = set()

    def append(self, event: TraceEvent) -> None:
        self.append_many((event,))

    def append_many(self, events: tuple[TraceEvent, ...] | list[TraceEvent]) -> None:
        batch_ids = [event.event_id for event in events]
        if len(batch_ids) != len(set(batch_ids)):
            raise ValueError("event_id values must be unique within a batch")
        duplicate = self._event_ids.intersection(batch_ids)
        if duplicate:
            raise ValueError("event_id values must be unique in the trace store")
        self._events.extend(events)
        self._event_ids.update(batch_ids)

    def events_for_trace(self, trace_id: str) -> tuple[TraceEvent, ...]:
        return tuple(event for event in self._events if event.trace_id == trace_id)

    @property
    def events(self) -> tuple[TraceEvent, ...]:
        return tuple(self._events)
