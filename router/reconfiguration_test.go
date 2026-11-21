package router

import "testing"

func TestReconfigurationRequiresThreeConsistentSignals(t *testing.T) {
	gate := &ReconfigurationGate{}
	for count := 1; count <= 2; count++ {
		decision, err := gate.Observe(ManualOperatorRequest, "", "")
		if err != nil {
			t.Fatal(err)
		}
		if decision.Action != HoldGate || decision.ConsecutiveSignals != count {
			t.Fatalf("signal %d decision = %+v, want hold at count %d", count, decision, count)
		}
	}

	decision, err := gate.Observe(ManualOperatorRequest, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if decision.Action != ProposeReconfiguration || decision.ConsecutiveSignals != 3 {
		t.Fatalf("third signal decision = %+v, want proposal at count 3", decision)
	}
	if decision.Target != FusionPipelineTarget {
		t.Fatalf("target = %q, want %q", decision.Target, FusionPipelineTarget)
	}

	repeated, err := gate.Observe(ManualOperatorRequest, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if repeated.Action != HoldGate {
		t.Fatalf("fourth signal = %+v, want no duplicate proposal", repeated)
	}
}

func TestArchitecturalDominanceTargetsOnlyMetaMoERouting(t *testing.T) {
	gate := &ReconfigurationGate{}
	for range RequiredConsistentSignals - 1 {
		decision, err := gate.Observe(ArchitecturalFailureDominance, "", "")
		if err != nil {
			t.Fatal(err)
		}
		if decision.Action != HoldGate {
			t.Fatalf("early decision = %+v, want hold", decision)
		}
	}
	decision, err := gate.Observe(ArchitecturalFailureDominance, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if decision.Action != ProposeReconfiguration || decision.Target != MetaMoERoutingTarget {
		t.Fatalf("decision = %+v, want meta-MoE routing proposal", decision)
	}
}

func TestRegressionRequiresHysteresisAndNamesRollbackTarget(t *testing.T) {
	gate := &ReconfigurationGate{}
	if _, err := gate.Observe(EvalHarnessRegression, "", "known-good"); err == nil {
		t.Fatal("expected missing candidate ID to be rejected")
	}

	for count := 1; count < RequiredConsistentSignals; count++ {
		decision, err := gate.Observe(EvalHarnessRegression, "candidate-2", "known-good")
		if err != nil {
			t.Fatal(err)
		}
		if decision.Action != HoldGate {
			t.Fatalf("regression signal %d = %+v, want hold", count, decision)
		}
	}
	decision, err := gate.Observe(EvalHarnessRegression, "candidate-2", "known-good")
	if err != nil {
		t.Fatal(err)
	}
	if decision.Action != RollbackRequired {
		t.Fatalf("decision = %+v, want rollback requirement", decision)
	}
	if decision.CandidateConfigID != "candidate-2" || decision.RollbackTargetConfigID != "known-good" {
		t.Fatalf("rollback identifiers = %+v", decision)
	}
}

func TestDifferentRegressionCandidateStartsNewHysteresisSequence(t *testing.T) {
	gate := &ReconfigurationGate{}
	for range RequiredConsistentSignals - 1 {
		if _, err := gate.Observe(EvalHarnessRegression, "candidate-1", "known-good"); err != nil {
			t.Fatal(err)
		}
	}
	decision, err := gate.Observe(EvalHarnessRegression, "candidate-2", "known-good")
	if err != nil {
		t.Fatal(err)
	}
	if decision.Action != HoldGate || decision.ConsecutiveSignals != 1 {
		t.Fatalf("changed candidate decision = %+v, want a reset to one signal", decision)
	}
}

func TestFusionFailureThresholdIsStrictlyGreaterThanFifteenPercent(t *testing.T) {
	exceeded, err := FusionFailureRateExceeded(0.15)
	if err != nil {
		t.Fatal(err)
	}
	if exceeded {
		t.Fatal("exactly 15 percent must not exceed the threshold")
	}
	exceeded, err = FusionFailureRateExceeded(0.1501)
	if err != nil {
		t.Fatal(err)
	}
	if !exceeded {
		t.Fatal("a rate above 15 percent should exceed the threshold")
	}
	if _, err := FusionFailureRateExceeded(1.1); err == nil {
		t.Fatal("expected out-of-range rate to fail")
	}
}
