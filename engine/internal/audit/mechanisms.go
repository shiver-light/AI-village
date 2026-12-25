package audit

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
)

type MechanismStatus string

const (
	MechDeclared  MechanismStatus = "Declared"
	MechComputed  MechanismStatus = "Computed"
	MechConnected MechanismStatus = "Connected"
	MechExecuted  MechanismStatus = "Executed"
	MechValidated MechanismStatus = "Validated"
)

type MechanismEntry struct {
	MechanismID           string          `json:"mechanism_id"`
	Module                string          `json:"module"`
	TheoreticalPurpose    string          `json:"theoretical_purpose"`
	InputFields           string          `json:"input_fields"`
	InputEvents           string          `json:"input_events"`
	OutputFields          string          `json:"output_fields"`
	DownstreamConsumers   string          `json:"downstream_consumers"`
	DecisionIntegration   bool            `json:"decision_integration"`
	ExecutionIntegration  bool            `json:"execution_integration"`
	PersistenceSupport    bool            `json:"persistence_support"`
	TestCoverage          string          `json:"test_coverage"`
	ActualActivationCount int64           `json:"actual_activation_count"`
	ActualBehaviorEffect  string          `json:"actual_behavior_effect"`
	ImplementationStatus  MechanismStatus `json:"implementation_status"`
}

// BuildMechanismRegistry returns the audited registry of all major psychological, relational,
// planning, and group mechanisms with observed activation counts.
func BuildMechanismRegistry(activations map[string]int64) []MechanismEntry {
	act := func(id string) int64 {
		if activations == nil {
			return 0
		}
		return activations[id]
	}
	return []MechanismEntry{
		{"M01_NEEDS_UTILITY", "needs+behavior", "Homeostatic survival & activity drives", "Hunger,Energy,Social,Solitude,Safety", "Tick,ActionCompleted", "Needs.State", "behavior.EvaluateCandidates", true, true, true, "engine_test,phase35z", act("M01_NEEDS_UTILITY"), "Drives Eat/Sleep/Rest/Work/Social selection", MechValidated},
		{"M02_EMOTION_DYNAMICS", "emotion", "Affective state & recovery", "Personality,Needs,Weather", "ActionCompleted,Interaction", "Joy,Calm,Anxiety,Loneliness,Anger", "behavior,social,conflict", true, true, true, "phase35z_audit_test", act("M02_EMOTION_DYNAMICS"), "Modulates social need, conflict, and utility", MechValidated},
		{"M03_SELF_CONCEPT_APPRAISAL", "psychology", "Self-discrepancy & cognitive appraisal", "PerceivedEvent,Personality,Needs", "WorkSucceeded,ConversationEnded", "SelfConcept,Mood,Tendencies", "Engine.decideNextActionLocked", true, true, true, "psychology_test", act("M03_SELF_CONCEPT_APPRAISAL"), "Adds TendencyBiasForBehavior to candidates", MechValidated},
		{"M04_BASIC_DRIVES", "drives", "16 psychological drives & sexual dual-control", "Personality,PsychContext", "StepDynamics", "DriveProfile,SexualPsychologyProfile", "intimacy,courtship", false, false, true, "drives_test", act("M04_BASIC_DRIVES"), "Feeds intimacy/courtship context; not direct daily utility", MechComputed},
		{"M05_MULTI_ATTRACTION", "attraction", "7D asymmetric interpersonal attraction", "Traits,InteractionSignal", "InteractionCompleted", "AttractionState.Dimensions", "courtship,relationship", true, true, true, "attraction_test", act("M05_MULTI_ATTRACTION"), "Updates RelMgr.Attraction & CourtshipMotivation", MechValidated},
		{"M06_METACOGNITION", "metacognition", "4-layer awareness, misattribution & rumination", "LatentSignal,Stress,Shame", "StepAgent", "Perceived,Interpreted,Expressed", "psychology_panel", false, false, true, "metacognition_test", act("M06_METACOGNITION"), "Stepped every 60s; diagnostic & panel inspection", MechComputed},
		{"M07_EXPERIENCE_LEARNING", "experience", "Habit formation & reward prediction error", "ChoiceRecord,Outcome", "ActionCompleted", "HabitBonus,PreferenceEstimates", "Engine.decideNextActionLocked", true, true, true, "experience_test", act("M07_EXPERIENCE_LEARNING"), "Adds HabitBonusForBehavior to candidates", MechValidated},
		{"M08_REL_COGNITION", "relcognition", "Asymmetric relationship schemas, meta-perception & boundaries", "SharedEvent,Boundaries", "RecordSharedInteraction", "DirectionalRelationship,Agreements", "courtship,dates,social_loop", true, true, true, "relcognition_test", act("M08_REL_COGNITION"), "Gates romantic actions & provides BelievedTargetRomantic", MechValidated},
		{"M09_COURTSHIP_INTENT", "courtship", "Unified RomanticActionIntent & prospect-risk evaluation", "Motivation,Opportunity,Boundaries", "SocialDecision", "RomanticActionIntent,ActionStats", "social_loop,dates", true, true, true, "phase36b1_courtship_test", act("M09_COURTSHIP_INTENT"), "Selects and executes proactive/indirect/direct courtship", MechValidated},
		{"M10_INTIMACY_CONSENT", "intimacy+consent", "7-layer consent gate & adult boundaries", "Willingness,ConsentContext", "EvaluateSevenLayers", "ConsentStatus,Revocation", "social_loop", false, false, true, "consent_test", act("M10_INTIMACY_CONSENT"), "Evaluated on Comfort/Help; intimate acts gated", MechConnected},
		{"M11_REL_FORMS_STRUCTURES", "relforms+relstructures", "Relationship structures & resource allocation", "Agreements,Resources", "StepDaily", "RelationshipStructure,NetworkAgreement", "observer_panels", false, false, true, "relstructures_test", act("M11_REL_FORMS_STRUCTURES"), "Tracks structures and daily resource budgets", MechComputed},
		{"M12_POST_INTIMACY", "postintimacy", "Delayed post-intimacy emotional evaluation", "ExperienceID,EvalTasks", "StepDueEvaluations", "PostIntimacyState", "observer_panels", false, false, true, "postintimacy_test", act("M12_POST_INTIMACY"), "Evaluates scheduled post-intimacy tasks", MechComputed},
		{"M13_SOCIAL_INFO_REPUTATION", "socialinfo", "Belief propagation, circular dedup & reputation", "Observations,Transmissions", "TransmitMessage,UpdateReputation", "BeliefRecord,ObserverReputation", "social_loop.trySocialDecisionLocked", true, true, true, "phase36b4_groups_test", act("M13_SOCIAL_INFO_REPUTATION"), "Low honesty/reliability reputation suppresses contact", MechValidated},
		{"M14_LONGTERM_REL_DYNAMICS", "relationship+longterm", "Diminishing returns, trust facets, degradation & termination", "Interactions,Promises", "ApplyDelta,StepDailyLifecycle", "Affection,Trust,Resentment,Terminated", "social.Decide,social_loop", true, true, true, "phase36b2_longterm_test", act("M14_LONGTERM_REL_DYNAMICS"), "Caps chat farming; resentment/avoidance alter partner choice", MechValidated},
		{"M15_CONFLICT_REPAIR", "conflict", "Subjective attribution, flooding, apology & commitment repair", "MissedPromise,ToneCritical", "TriggerOrMergeConflict,OfferApology", "ConflictEpisode,GrievanceMemory", "social_loop,social.Decide", true, true, true, "conflict_test,phase36b2", act("M15_CONFLICT_REPAIR"), "Boundaries block approach; apology & repair alter resentment/trust", MechValidated},
		{"M16_LIFE_GOALS_ARTIFACTS", "goals", "6-tier goal hierarchy, evidence & artifacts", "Occupation,Likes,Traits", "OnActionProgressOrComplete", "Goal,Task,GoalEvidence,Artifact", "Engine.decideNextActionLocked", true, true, true, "goals_test", act("M16_LIFE_GOALS_ARTIFACTS"), "Drives goal tasks & produces verifiable artifacts", MechValidated},
		{"M17_PLANNING_SCHEDULING", "planning", "Daily schedule, commitment negotiation & travel budget", "Schedule,Distance,WalkSpeed", "NegotiateCommitment,ComputeDeparture", "ScheduleEntry,FailureCounts", "Engine.decideNextActionLocked,social_loop", true, true, true, "phase36b3_planning_test", act("M17_PLANNING_SCHEDULING"), "Negotiates mutual times & competes for departure", MechValidated},
		{"M18_GROUPS_NETWORK", "groups", "Network centrality, emergent circles, groups & social influence", "MultiAgentInteractions,Rels", "RecordGroupInteraction,StepDaily", "SocialGroup,NetworkMetrics,GroupNorm", "social_loop,observer_ui", true, true, true, "phase36b4_groups_test", act("M18_GROUPS_NETWORK"), "Forms recognized groups & tracks differentiated participation", MechValidated},
		{"M19_PSYCHSEXUAL_DRIVE", "psychsexualadapter+psychsexual", "Dual-control & excitation-transfer sexual drive runtime (Off/Shadow/Active)", "WorldTime,NegEvents,Privacy,SexCue,PerceivedReciprocity,PerfAnxiety", "StepPsychSexual,PsychSexualStimulus,PsychSexualCompetition,PsychSexualOutcome", "APhys,C1,ECtrl,AFree,UFan,UAct,TargetEvaluations,LastCausalID", "utility_ai,social_loop,observer_telemetry,experiment_reports", true, true, true, "phase37a1_test,phase37a1b_test,phase37a2_active_test", act("M19_PSYCHSEXUAL_DRIVE"), "Active motivation competition, bilateral target response, counterfactual logging, and idempotent outcome feedback", MechExecuted},
		{"M19A_INDIVIDUAL_ADAPTATION", "psychsexualadapter+psychsexual", "Transactional individual habituation & inhibition adaptation", "ObservedExperience,BaselineTraits", "EvaluateEvolutionTransaction", "CurrSIS1,CurrSIS2,Habituation,Stage", "observer_telemetry", false, false, true, "phase37a1b_test", act("M19A_INDIVIDUAL_ADAPTATION"), "Experimental shadow-mode adaptation gated by evolution_enabled", MechComputed},
		{"M19B_DIRECTIONAL_ADAPTATION", "psychsexualadapter+psychsexual", "Per-target directional habituation & situational evaluation", "TargetObservation,Trust,Privacy", "StepAgent", "TargetEvaluations,DirectionalHabituation", "observer_telemetry", false, false, true, "phase37a1b_test", act("M19B_DIRECTIONAL_ADAPTATION"), "Experimental per-target tracking; isolated across targets", MechComputed},
		{"M19C_SHAME_MODE", "psychsexualadapter+psychsexual", "Situational ShameMode (Normal/Inverted/Broken) appraisal", "Trust,OffloadCue,AFree,PrefHumiliation", "EvaluateDrive", "ShameMode,EffectiveSIS1", "observer_telemetry", false, false, true, "phase37a1b_test", act("M19C_SHAME_MODE"), "Read-only situational appraisal; gated by shame_mode_enabled", MechComputed},
		{"M19D_COUPLED_EVOLUTION", "psychsexual", "Dyadic coupled evolution (NTR/Group) — deferred in main world", "PartnerPermission,CoupledEvoSignal", "UpdateCoupledEvolution", "NTRStage,GroupStage", "standalone_sim_only", false, false, false, "evolution_test", act("M19D_COUPLED_EVOLUTION"), "Disabled by default in main world; requires phase 3.7A-2", MechDeclared},
	}
}

func WriteMechanismReports(outDir string, entries []MechanismEntry) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	f1, err := os.Create(filepath.Join(outDir, "mechanism_registry.csv"))
	if err != nil {
		return err
	}
	defer f1.Close()
	w1 := csv.NewWriter(f1)
	_ = w1.Write([]string{
		"mechanism_id", "module", "theoretical_purpose", "input_fields", "input_events",
		"output_fields", "downstream_consumers", "decision_integration", "execution_integration",
		"persistence_support", "test_coverage", "actual_activation_count", "actual_behavior_effect", "implementation_status",
	})
	for _, e := range entries {
		_ = w1.Write([]string{
			e.MechanismID, e.Module, e.TheoreticalPurpose, e.InputFields, e.InputEvents,
			e.OutputFields, e.DownstreamConsumers, fmt.Sprintf("%v", e.DecisionIntegration),
			fmt.Sprintf("%v", e.ExecutionIntegration), fmt.Sprintf("%v", e.PersistenceSupport),
			e.TestCoverage, fmt.Sprintf("%d", e.ActualActivationCount), e.ActualBehaviorEffect, string(e.ImplementationStatus),
		})
	}
	w1.Flush()

	f2, err := os.Create(filepath.Join(outDir, "mechanism_activation.csv"))
	if err != nil {
		return err
	}
	defer f2.Close()
	w2 := csv.NewWriter(f2)
	_ = w2.Write([]string{"mechanism_id", "module", "implementation_status", "actual_activation_count", "actual_behavior_effect"})
	for _, e := range entries {
		_ = w2.Write([]string{e.MechanismID, e.Module, string(e.ImplementationStatus), fmt.Sprintf("%d", e.ActualActivationCount), e.ActualBehaviorEffect})
	}
	w2.Flush()
	return nil
}
