package router

import "testing"

func rate(value float64) *float64 {
	return &value
}

func TestFusionSuccessBoundaries(t *testing.T) {
	tests := []struct {
		name string
		rate float64
		want RouteKind
	}{
		{name: "50 percent includes audit band", rate: 0.50, want: FusionWithBaseAudit},
		{name: "90 percent includes audit band", rate: 0.90, want: FusionWithBaseAudit},
		{name: "above 90 percent exits early", rate: 0.9001, want: FusionMindOnly},
		{name: "below 50 percent uses individual base", rate: 0.4999, want: IndividualBase},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := Route(
				QueryProfile{QueryType: "reasoning"},
				rate(test.rate),
				PerformanceEvidence{},
				false,
			)
			if err != nil {
				t.Fatalf("Route returned error: %v", err)
			}
			if got.Route != test.want {
				t.Fatalf("Route = %q, want %q", got.Route, test.want)
			}
		})
	}
}

func TestMissingHistoryAndArchitecturalDivergenceRequireAudit(t *testing.T) {
	noHistory, err := Route(QueryProfile{QueryType: "new"}, nil, PerformanceEvidence{}, false)
	if err != nil {
		t.Fatal(err)
	}
	if noHistory.Route != FusionWithBaseAudit || !noHistory.AuditRequired {
		t.Fatalf("no-history route = %+v, want audited fusion", noHistory)
	}

	divergence, err := Route(
		QueryProfile{QueryType: "known"},
		rate(0.99),
		PerformanceEvidence{},
		true,
	)
	if err != nil {
		t.Fatal(err)
	}
	if divergence.Route != FusionWithBaseAudit || !divergence.AuditRequired {
		t.Fatalf("divergence route = %+v, want audited fusion", divergence)
	}
}

func TestBaseSelectionUsesFeaturesThenEmpiricalEvidence(t *testing.T) {
	multiDomain, err := Route(
		QueryProfile{QueryType: "mixed", MultiDomain: true},
		rate(0.20),
		PerformanceEvidence{},
		false,
	)
	if err != nil {
		t.Fatal(err)
	}
	if multiDomain.SelectedBase == nil || *multiDomain.SelectedBase != Base2 {
		t.Fatalf("multi-domain selection = %+v, want base_2", multiDomain.SelectedBase)
	}

	deep, err := Route(
		QueryProfile{QueryType: "proof", SingleDomainDeep: true},
		rate(0.20),
		PerformanceEvidence{},
		false,
	)
	if err != nil {
		t.Fatal(err)
	}
	if deep.SelectedBase == nil || *deep.SelectedBase != Base1 {
		t.Fatalf("deep single-domain selection = %+v, want base_1", deep.SelectedBase)
	}

	empirical, err := Route(
		QueryProfile{QueryType: "other"},
		rate(0.20),
		PerformanceEvidence{Base1SuccessRate: rate(0.60), Base2SuccessRate: rate(0.80)},
		false,
	)
	if err != nil {
		t.Fatal(err)
	}
	if empirical.SelectedBase == nil || *empirical.SelectedBase != Base2 {
		t.Fatalf("empirical selection = %+v, want base_2", empirical.SelectedBase)
	}
}

func TestAmbiguousBaseSelectionIsNotGuessed(t *testing.T) {
	got, err := Route(
		QueryProfile{QueryType: "ambiguous", MultiDomain: true, SingleDomainDeep: true},
		rate(0.10),
		PerformanceEvidence{Base1SuccessRate: rate(0.70), Base2SuccessRate: rate(0.70)},
		false,
	)
	if err != nil {
		t.Fatal(err)
	}
	if got.Route != IndividualBase || got.SelectedBase != nil {
		t.Fatalf("ambiguous selection = %+v, want unresolved individual-base route", got)
	}
}

func TestPlanLanesAndBurnMode(t *testing.T) {
	profile := QueryProfile{QueryType: "uncertain", Ambiguous: true}
	normal, err := PlanLanes(profile, 0.40, 0.70, false)
	if err != nil {
		t.Fatal(err)
	}
	want := []ThoughtLane{FastLane, FringeLane, DeepLane, CanonicalLane}
	if len(normal.Lanes) != len(want) {
		t.Fatalf("lanes = %v, want %v", normal.Lanes, want)
	}
	for i := range want {
		if normal.Lanes[i] != want[i] {
			t.Fatalf("lanes = %v, want %v", normal.Lanes, want)
		}
	}
	if normal.EarlyExitAllowed {
		t.Fatal("deep lane should disable early exit")
	}

	burn, err := PlanLanes(QueryProfile{QueryType: "burn"}, 0.99, 0.50, true)
	if err != nil {
		t.Fatal(err)
	}
	if burn.EarlyExitAllowed {
		t.Fatal("burn mode must disable early exit")
	}
	if burn.Lanes[len(burn.Lanes)-2] != DeepLane {
		t.Fatalf("burn-mode lanes = %v, want deep before canonical", burn.Lanes)
	}
}

func TestInvalidRatesAreRejected(t *testing.T) {
	if _, err := Route(QueryProfile{QueryType: "bad"}, rate(1.1), PerformanceEvidence{}, false); err == nil {
		t.Fatal("expected invalid fusion rate to fail")
	}
	if _, err := PlanLanes(QueryProfile{QueryType: "bad"}, 0.4, 1.1, false); err == nil {
		t.Fatal("expected invalid adaptive threshold to fail")
	}
}
