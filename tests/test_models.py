import unittest

from mdi70_runtime.models import (
    ArchitectureAxis,
    AuditVerdict,
    BaseAudit,
    BaseIdentity,
    FailureType,
    FusionAnswer,
    FusionFailureEvent,
    QueryProfile,
    ReconfigurationResolution,
)
from mdi70_runtime.trace import EventType, TraceEvent, TraceStore


STAMP = "2026-11-21T12:00:00Z"


class ValueObjectTests(unittest.TestCase):
    def test_fusion_answer_requires_recorded_meta_moe_path(self):
        answer = FusionAnswer(
            trace_id="trace-1",
            content_pointer="memory://trace-1/answer",
            confidence=0.91,
            meta_moe_routing_path=("dense_reasoning", "mixtral.expert_3"),
            timestamp=STAMP,
        )
        self.assertEqual(
            answer.to_payload()["meta_moe_routing_path"],
            ["dense_reasoning", "mixtral.expert_3"],
        )

        with self.assertRaisesRegex(ValueError, "meta_moe_routing_path"):
            FusionAnswer(
                trace_id="trace-1",
                content_pointer="memory://trace-1/answer",
                confidence=0.91,
                meta_moe_routing_path=(),
                timestamp=STAMP,
            )

    def test_base_2_audit_requires_internal_routing_signal(self):
        with self.assertRaisesRegex(ValueError, "internal_routing_divergence"):
            BaseAudit(
                trace_id="trace-1",
                base_identity=BaseIdentity.BASE_2,
                verdict=AuditVerdict.ACCEPT,
                reasoning_pointer="memory://trace-1/base-2",
                timestamp=STAMP,
            )

        audit = BaseAudit(
            trace_id="trace-1",
            base_identity=BaseIdentity.BASE_2,
            verdict=AuditVerdict.ACCEPT,
            reasoning_pointer="memory://trace-1/base-2",
            timestamp=STAMP,
            internal_routing_divergence=False,
        )
        self.assertFalse(audit.to_payload()["internal_routing_divergence"])

    def test_every_failure_requires_axis_and_architectural_failure_uses_architecture(self):
        with self.assertRaisesRegex(ValueError, "architecture_axis"):
            FusionFailureEvent(
                trace_id="trace-1",
                failure_type=FailureType.REASONING,
                base_1_verdict=AuditVerdict.REJECT,
                base_2_verdict=AuditVerdict.ACCEPT,
                architecture_axis=None,  # type: ignore[arg-type]
                resolution=ReconfigurationResolution.PENDING,
                timestamp=STAMP,
            )

        with self.assertRaisesRegex(ValueError, "architecture axis"):
            FusionFailureEvent(
                trace_id="trace-1",
                failure_type=FailureType.ARCHITECTURAL,
                base_1_verdict=AuditVerdict.ACCEPT,
                base_2_verdict=AuditVerdict.ACCEPT,
                architecture_axis=ArchitectureAxis.TRAINING_DATA,
                resolution=ReconfigurationResolution.PENDING,
                timestamp=STAMP,
            )

    def test_query_profile_requires_type(self):
        with self.assertRaisesRegex(ValueError, "query_type"):
            QueryProfile(query_type=" ")


class TraceStoreTests(unittest.TestCase):
    def test_required_architecture_axis_on_failure_event(self):
        with self.assertRaisesRegex(ValueError, "architecture_axis"):
            TraceEvent(
                trace_id="trace-1",
                event_type=EventType.FUSION_FAILURE_DETECTED,
                lane_or_actor="audit_panel",
                content_pointer="memory://trace-1/failure",
            )

    def test_fusion_answer_trace_requires_routing_path(self):
        with self.assertRaisesRegex(ValueError, "routing path"):
            TraceEvent(
                trace_id="trace-1",
                event_type=EventType.FUSION_MIND_ANSWER,
                lane_or_actor="canonical",
                content_pointer="memory://trace-1/answer",
                model_identity="mdi-m70-fusion",
            )

    def test_append_only_store_returns_immutable_snapshots_and_rejects_duplicates(self):
        event = TraceEvent(
            event_id="event-1",
            trace_id="trace-1",
            event_type=EventType.LANE_PASS_COMPLETED,
            lane_or_actor="fast",
            content_pointer="memory://trace-1/fast",
        )
        store = TraceStore()
        store.append(event)
        self.assertEqual(store.events_for_trace("trace-1"), (event,))
        with self.assertRaisesRegex(ValueError, "unique"):
            store.append(event)


if __name__ == "__main__":
    unittest.main()
