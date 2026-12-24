package relforms

import (
	"fmt"
	"math"

	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/intimacy"
	"between-mountains/engine/internal/relcognition"
)

// ClassifyRelationshipForm is a pure descriptive classifier.
// It produces DescriptiveForms and SimulatorAnalyticalTags without altering agent cognition.
func ClassifyRelationshipForm(
	st *RelationshipStructure,
	pair *relcognition.RelationshipPair,
	imA, imB *intimacy.TargetIntimacyState,
	cfg config.IntimateFormsConfig,
) {
	if st == nil {
		return
	}
	var forms []RelationshipForm
	var analytical []string

	closeThresh := cfg.Classification.CloseFriendIntimacyThreshold
	if closeThresh <= 0 {
		closeThresh = 0.65
	}
	unreqThresh := cfg.Classification.UnrequitedRomanticThreshold
	if unreqThresh <= 0 {
		unreqThresh = 0.50
	}
	asymThresh := cfg.Classification.AsymmetryGapThreshold
	if asymThresh <= 0 {
		asymThresh = 0.30
	}

	var romA, romB, intA, intB, attA, attB float64
	if imA != nil {
		romA, intA, attA = imA.RomanticInterest, imA.EmotionalIntimacy, imA.Attachment.AttachmentSecurity
	}
	if imB != nil {
		romB, intB, attB = imB.RomanticInterest, imB.EmotionalIntimacy, imB.Attachment.AttachmentSecurity
	}

	// Partnership & Explicit Arrangements
	switch st.PartnershipStatus {
	case PartnerRomantic, PartnerLongTerm, PartnerDating, PartnerEngaged, PartnerMarried:
		if st.IsNonsexualAgreed {
			forms = append(forms, FormNonsexualPartnership)
		} else {
			forms = append(forms, FormRomanticPartnership)
		}
		if st.PrivacyScope == "Private" || st.PrivacyScope == "ParticipantsOnly" {
			forms = append(forms, FormPrivatePartnership)
		}
	case PartnerPlatonic:
		forms = append(forms, FormPlatonicPartnership)
	case PartnerFormer:
		if st.SexualHistory.CompletedExperienceCount > 0 && st.SexualHistory.LastIntimateExperienceAt > 0 {
			forms = append(forms, FormPostBreakupIntimacy)
		}
	}

	if st.IsFWBAgreed {
		forms = append(forms, FormFriendsWithBenefits)
	} else if st.IsCasualAgreed {
		forms = append(forms, FormCasualIntimateRelationship)
	} else if st.SexualHistory.CompletedExperienceCount == 1 && st.PartnershipStatus == PartnerNone {
		forms = append(forms, FormOneTimeIntimateExperience)
	}

	// Friendship / Unrequited / Mutual Unexpressed / Situationship
	if intA >= closeThresh && intB >= closeThresh && st.PartnershipStatus == PartnerNone {
		forms = append(forms, FormCloseFriendship)
	} else if st.PartnershipStatus == PartnerNone {
		forms = append(forms, FormOrdinaryFriendship)
	}

	if (romA >= unreqThresh && romB < unreqThresh*0.6) || (romB >= unreqThresh && romA < unreqThresh*0.6) {
		forms = append(forms, FormUnrequitedLove)
		analytical = append(analytical, "AsymmetricRomanticInterest")
	} else if romA >= unreqThresh && romB >= unreqThresh && st.PartnershipStatus == PartnerNone {
		forms = append(forms, FormMutualUnexpressedInterest)
		analytical = append(analytical, "MutualUnexpressedInterest")
	}

	if st.PartnershipStatus == PartnerNone && (intA >= 0.5 || intB >= 0.5) && (st.SexualHistory.CompletedExperienceCount > 0 || romA >= 0.5 || romB >= 0.5) {
		forms = append(forms, FormSituationship)
	}

	if math.Abs(romA-romB) >= asymThresh || math.Abs(attA-attB) >= asymThresh || math.Abs(intA-intB) >= asymThresh {
		forms = append(forms, FormAsymmetricIntimate)
		analytical = append(analytical, "AsymmetricIntimateRelationship")
	}
	if st.SexualHistory.HasSexualHistory {
		analytical = append(analytical, "IntimateHistory")
	}
	if pair != nil && pair.Discrepancy.ActualExpectationGap >= asymThresh {
		analytical = append(analytical, "RelationshipExpectationGap")
	}

	st.DescriptiveForms = forms
	st.Tags.SimulatorAnalyticalTags = analytical
}

// ValidatePartnershipTransition enforces that partnership status transitions ONLY occur
// via explicit mutual confirmation of matching agreement version (never automatically from sexual history).
func ValidatePartnershipTransition(
	st *RelationshipStructure,
	newStatus PartnershipStatus,
	mutualConfirmed bool,
	sourceEventID string,
	now int64,
	maxTimeline int,
) error {
	if !mutualConfirmed {
		return fmt.Errorf("partnership transition to %s requires explicit mutual confirmation", newStatus)
	}
	prev := string(st.PartnershipStatus)
	st.PartnershipStatus = newStatus
	st.LastUpdatedAt = now
	st.Timelines.Identity = appendBounded(st.Timelines.Identity, TimelineEntry{
		TimelineEntryID: fmt.Sprintf("tl_id_%d_%s", now, sourceEventID),
		SourceEventID:   sourceEventID,
		Timestamp:       now,
		Participants:    []string{st.AgentA, st.AgentB},
		Category:        "PartnershipTransition",
		PreviousState:   prev,
		CurrentState:    string(newStatus),
		Visibility:      st.PrivacyScope,
	}, maxTimeline)
	return nil
}
