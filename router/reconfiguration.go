package router

import (
	"errors"
	"fmt"
	"math"
)

const (
	RequiredConsistentSignals = 3
	FusionFailureThreshold    = 0.15
)

type TriggerReason string

const (
	ConsistentSignal               TriggerReason = "consistent_signal"
	ManualOperatorRequest          TriggerReason = "manual_operator_request"
	EvalHarnessRegression          TriggerReason = "eval_harness_regression"
	FusionFailureThresholdExceeded TriggerReason = "fusion_failure_threshold_exceeded"
	ArchitecturalFailureDominance  TriggerReason = "architectural_failure_dominance"
)

type ReconfigurationTarget string

const (
	FusionPipelineTarget ReconfigurationTarget = "fusion_pipeline"
	MetaMoERoutingTarget ReconfigurationTarget = "meta_moe_routing"
)

type GateAction string

const (
	HoldGate               GateAction = "hold"
	ProposeReconfiguration GateAction = "propose_reconfiguration"
	RollbackRequired       GateAction = "rollback_required"
)

type ReconfigurationDecision struct {
	Action                 GateAction
	Trigger                TriggerReason
	ConsecutiveSignals     int
	Target                 ReconfigurationTarget
	CandidateConfigID      string
	RollbackTargetConfigID string
}

// ReconfigurationGate emits decisions only. It never applies a model or
// router configuration. Reconfiguration and rollback proposals both pass
// through the same three-consecutive-signal hysteresis.
type ReconfigurationGate struct {
	lastTrigger     TriggerReason
	consecutive     int
	proposalIssued  bool
	candidateConfig string
	rollbackConfig  string
}

func (gate *ReconfigurationGate) Observe(
	trigger TriggerReason,
	candidateConfigID string,
	rollbackTargetConfigID string,
) (ReconfigurationDecision, error) {
	if !validTrigger(trigger) {
		return ReconfigurationDecision{}, fmt.Errorf("unsupported trigger reason %q", trigger)
	}
	if trigger == EvalHarnessRegression {
		if candidateConfigID == "" {
			return ReconfigurationDecision{}, errors.New("candidate config ID is required for regression")
		}
		if rollbackTargetConfigID == "" {
			return ReconfigurationDecision{}, errors.New("rollback target config ID is required for regression")
		}
	}

	sameSignal := trigger == gate.lastTrigger
	if sameSignal && trigger == EvalHarnessRegression {
		sameSignal = candidateConfigID == gate.candidateConfig &&
			rollbackTargetConfigID == gate.rollbackConfig
	}
	if sameSignal {
		gate.consecutive++
	} else {
		gate.lastTrigger = trigger
		gate.consecutive = 1
		gate.proposalIssued = false
		gate.candidateConfig = candidateConfigID
		gate.rollbackConfig = rollbackTargetConfigID
	}

	decision := ReconfigurationDecision{
		Action:             HoldGate,
		Trigger:            trigger,
		ConsecutiveSignals: gate.consecutive,
	}
	if gate.consecutive < RequiredConsistentSignals || gate.proposalIssued {
		return decision, nil
	}

	gate.proposalIssued = true
	decision.Target = FusionPipelineTarget
	if trigger == ArchitecturalFailureDominance {
		decision.Target = MetaMoERoutingTarget
	}
	if trigger == EvalHarnessRegression {
		decision.Action = RollbackRequired
		decision.CandidateConfigID = candidateConfigID
		decision.RollbackTargetConfigID = rollbackTargetConfigID
		return decision, nil
	}

	decision.Action = ProposeReconfiguration
	return decision, nil
}

func FusionFailureRateExceeded(rate float64) (bool, error) {
	if math.IsNaN(rate) || math.IsInf(rate, 0) || rate < 0 || rate > 1 {
		return false, errors.New("fusion failure rate must be a finite number between 0 and 1")
	}
	return rate > FusionFailureThreshold, nil
}

func validTrigger(trigger TriggerReason) bool {
	switch trigger {
	case ConsistentSignal,
		ManualOperatorRequest,
		EvalHarnessRegression,
		FusionFailureThresholdExceeded,
		ArchitecturalFailureDominance:
		return true
	default:
		return false
	}
}
