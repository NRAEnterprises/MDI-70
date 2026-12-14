// Package router implements the MDI-M70 routing and lane-planning rules.
package router

import (
	"errors"
	"fmt"
	"math"
)

const (
	FusionOnlyThreshold = 0.90
	IndividualBaseLimit = 0.50
)

type RouteKind string

const (
	FusionMindOnly      RouteKind = "fusion_mind_only"
	FusionWithBaseAudit RouteKind = "fusion_mind_with_base_audit"
	IndividualBase      RouteKind = "individual_base"
)

type BaseIdentity string

const (
	Base1 BaseIdentity = "base_1"
	Base2 BaseIdentity = "base_2"
)

type ThoughtLane string

const (
	FastLane      ThoughtLane = "fast"
	FringeLane    ThoughtLane = "fringe"
	DeepLane      ThoughtLane = "deep"
	CanonicalLane ThoughtLane = "canonical"
)

type QueryProfile struct {
	QueryType        string
	MultiDomain      bool
	SingleDomainDeep bool
	Ambiguous        bool
}

type PerformanceEvidence struct {
	Base1SuccessRate *float64
	Base2SuccessRate *float64
}

type Decision struct {
	QueryType     string
	Route         RouteKind
	SelectedBase  *BaseIdentity
	AuditRequired bool
	Rationale     string
}

type LanePlan struct {
	Lanes             []ThoughtLane
	EarlyExitAllowed  bool
	CancellationTopic string
}

// Route applies the documented >90%, 50–90%, and <50% fusion-success bands.
// A nil fusion rate means there is no calibrated history, so the result is
// audited rather than silently treated as a success.
func Route(
	profile QueryProfile,
	fusionSuccessRate *float64,
	evidence PerformanceEvidence,
	priorInternalRoutingDivergence bool,
) (Decision, error) {
	if profile.QueryType == "" {
		return Decision{}, errors.New("query type must not be empty")
	}
	if err := validateRate("fusion success rate", fusionSuccessRate); err != nil {
		return Decision{}, err
	}
	if err := validateRate("base 1 success rate", evidence.Base1SuccessRate); err != nil {
		return Decision{}, err
	}
	if err := validateRate("base 2 success rate", evidence.Base2SuccessRate); err != nil {
		return Decision{}, err
	}

	if fusionSuccessRate == nil {
		return Decision{
			QueryType:     profile.QueryType,
			Route:         FusionWithBaseAudit,
			AuditRequired: true,
			Rationale:     "No calibrated fusion history; audit while evidence is gathered.",
		}, nil
	}

	rate := *fusionSuccessRate
	if rate > FusionOnlyThreshold {
		if priorInternalRoutingDivergence {
			return Decision{
				QueryType:     profile.QueryType,
				Route:         FusionWithBaseAudit,
				AuditRequired: true,
				Rationale:     "Prior internal-routing divergence requires diagnostic base audits.",
			}, nil
		}
		return Decision{
			QueryType: profile.QueryType,
			Route:     FusionMindOnly,
			Rationale: "Fusion success rate is above 90%.",
		}, nil
	}

	if rate >= IndividualBaseLimit {
		return Decision{
			QueryType:     profile.QueryType,
			Route:         FusionWithBaseAudit,
			AuditRequired: true,
			Rationale:     "Fusion success rate is between 50% and 90%, inclusive.",
		}, nil
	}

	base := selectBase(profile, evidence)
	rationale := "Fusion success rate is below 50%; route to an individual base."
	if base == nil {
		rationale += " Base selection is unresolved because evidence is tied or absent."
	}
	return Decision{
		QueryType:     profile.QueryType,
		Route:         IndividualBase,
		SelectedBase:  base,
		AuditRequired: false,
		Rationale:     rationale,
	}, nil
}

// PlanLanes plans the ordered lane participation for one request. It does not
// publish messages to NATS/Kafka; those transports remain adapter boundaries.
func PlanLanes(
	profile QueryProfile,
	fastConfidence float64,
	adaptiveThreshold float64,
	burnMode bool,
) (LanePlan, error) {
	if profile.QueryType == "" {
		return LanePlan{}, errors.New("query type must not be empty")
	}
	if err := validateRequiredRate("fast confidence", fastConfidence); err != nil {
		return LanePlan{}, err
	}
	if err := validateRequiredRate("adaptive threshold", adaptiveThreshold); err != nil {
		return LanePlan{}, err
	}

	lanes := []ThoughtLane{FastLane}
	if profile.Ambiguous {
		lanes = append(lanes, FringeLane)
	}

	needsDeepLane := burnMode || fastConfidence < adaptiveThreshold
	if needsDeepLane {
		lanes = append(lanes, DeepLane)
	}
	lanes = append(lanes, CanonicalLane)

	return LanePlan{
		Lanes:             lanes,
		EarlyExitAllowed:  !burnMode && !needsDeepLane,
		CancellationTopic: "cancel.{trace_id}",
	}, nil
}

func selectBase(profile QueryProfile, evidence PerformanceEvidence) *BaseIdentity {
	if profile.MultiDomain && !profile.SingleDomainDeep {
		base := Base2
		return &base
	}
	if profile.SingleDomainDeep && !profile.MultiDomain {
		base := Base1
		return &base
	}

	switch {
	case evidence.Base1SuccessRate == nil && evidence.Base2SuccessRate == nil:
		return nil
	case evidence.Base1SuccessRate == nil:
		base := Base2
		return &base
	case evidence.Base2SuccessRate == nil:
		base := Base1
		return &base
	case *evidence.Base1SuccessRate > *evidence.Base2SuccessRate:
		base := Base1
		return &base
	case *evidence.Base2SuccessRate > *evidence.Base1SuccessRate:
		base := Base2
		return &base
	default:
		return nil
	}
}

func validateRate(name string, value *float64) error {
	if value == nil {
		return nil
	}
	if math.IsNaN(*value) || math.IsInf(*value, 0) || *value < 0 || *value > 1 {
		return fmt.Errorf("%s must be a finite number between 0 and 1", name)
	}
	return nil
}

func validateRequiredRate(name string, value float64) error {
	if math.IsNaN(value) || math.IsInf(value, 0) || value < 0 || value > 1 {
		return fmt.Errorf("%s must be a finite number between 0 and 1", name)
	}
	return nil
}
