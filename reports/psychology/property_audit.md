# Psychological Property Registry & AST Audit

- **Total Domain Modules Scanned**: 29
- **Total Audited Properties**: 2131
- **Initialized Properties**: 182
- **Dynamically Updated Properties**: 916
- **Decision Consumers (Direct AST)**: 192
- **Persisted (SQLite Snapshot JSON)**: 1936
- **Diagnostic-Only Properties**: 74
- **Zero-Reference (Unused in AST)**: 489
- **Shared Field Names Across Structs**: 298

## Status Distribution

| Status | Count |
|---|---:|
| `ACTIVE` | 731 |
| `DIAGNOSTIC_ONLY` | 74 |
| `READ_ONLY_UNINITIALIZED` | 584 |
| `STATIC_TRAIT` | 140 |
| `UNVERIFIED` | 473 |
| `WRITE_ONLY` | 129 |

## Cross-Struct Shared Field Names (Ownership Review)

- `Active`: conflict.CommunicationWithdrawalState.Active, psychology.EmotionEpisode.Active, courtship.RejectionRecord.Active
- `ActorID`: relcognition.SharedEventRecord.ActorID, longterm.LongTermRelationState.ActorID, relstructures.AgreementAssessment.ActorID, consent.TickConsentEvent.ActorID, consent.RevocationRecord.ActorID, courtship.SocialSignal.ActorID, courtship.SignalInterpretation.ActorID, courtship.CourtshipState.ActorID, intimacy.TargetIntimacyState.ActorID
- `Age`: agent.Agent.Age, consent.AutonomyProfile.Age, drives.PsychContext.Age, intimacy.IntimacyPsychologyProfile.Age
- `AgentA`: conflict.ConflictEpisode.AgentA, relcognition.RelationshipPair.AgentA, relforms.RelationshipStructure.AgentA
- `AgentB`: conflict.ConflictEpisode.AgentB, relcognition.RelationshipPair.AgentB, relforms.RelationshipStructure.AgentB
- `Agents`: app.Engine.Agents, app.WorldStateView.Agents, app.SimulationReport.Agents
- `AgreementID`: relcognition.RelationshipAgreement.AgreementID, relstructures.NetworkAgreement.AgreementID, relstructures.ExclusivityRule.AgreementID
- `Ambiguity`: conflict.AttributionContext.Ambiguity, metacognition.LatentSignal.Ambiguity, metacognition.InternalSignal.Ambiguity, courtship.SocialSignal.Ambiguity
- `Arousal`: attraction.ObserverContext.Arousal, psychology.MoodState.Arousal, metacognition.LatentSignal.Arousal, metacognition.InternalSignal.Arousal
- `Attachment`: relcognition.DirectionalDimensions.Attachment, longterm.LongTermRelationState.Attachment, intimacy.TargetIntimacyState.Attachment
- `Attraction`: relationship.Relationship.Attraction, relationship.DailySnapshot.Attraction, consent.IntimacyDecisionContext.Attraction, courtship.CourtshipMotivation.Attraction
- `AudienceID`: relcognition.SocialDisclosure.AudienceID, metacognition.ExpressionContext.AudienceID, metacognition.ExpressionOutput.AudienceID
- `Baseline`: attraction.AttractionDimState.Baseline, experience.PreferenceRepresentation.Baseline, psychology.EmotionEpisode.Baseline, drives.Drive.Baseline
- `BuildingID`: agent.Agent.BuildingID, behavior.Action.BuildingID, behavior.Candidate.BuildingID, perception.ObservableAgent.BuildingID
- `Category`: experience.LifeMilestone.Category, longterm.SharedMilestone.Category, drives.Preference.Category, relforms.TimelineEntry.Category, courtship.ActionUtilityResult.Category, intimacy.TimelineEntry.Category
- `Commitment`: relcognition.ExpectationVector.Commitment, relcognition.DirectionalDimensions.Commitment, longterm.LoveTriangle.Commitment, longterm.LongTermRelationState.Commitment
- `Compersion`: relstructures.PersistedState.Compersion, relstructures.CompersionState.Compersion, relstructures.MetamourView.Compersion
- `Confidence`: attraction.AttractionDimState.Confidence, attraction.PerceivedTraitEstimate.Confidence, relcognition.ThirdPartyRelationshipBelief.Confidence, relcognition.RelationshipBelief.Confidence, relcognition.MetaRelationshipPerception.Confidence, experience.SelfKnowledgeRevisionCandidate.Confidence, experience.PreferenceEstimate.Confidence, experience.OutcomePrediction.Confidence, experience.MemoryReappraisal.Confidence, experience.ExperienceRecord.Confidence, memory.SocialMemory.Confidence, psychology.Interpretation.Confidence, psychology.AppraisalResult.Confidence, psychology.Attribution.Confidence, psychology.ReflectedEvaluation.Confidence, relstructures.RelationshipAcceptanceProfile.Confidence, consent.WillingnessState.Confidence, drives.Preference.Confidence, drives.PreferenceMatchResult.Confidence, metacognition.AttributionHypothesis.Confidence, metacognition.ExpressionOutput.Confidence, socialinfo.BeliefRecord.Confidence, courtship.SignalInterpretation.Confidence
- `Context`: relcognition.SharedEventRecord.Context, experience.HabitRecord.Context, experience.PreferenceEstimate.Context, experience.ChoiceRecord.Context, socialinfo.SocialProposition.Context, socialinfo.ContextPersona.Context, courtship.SocialSignal.Context
- `Curiosity`: emotion.State.Curiosity, personality.Traits.Curiosity, config.CharacterPersonality.Curiosity
- `Day`: relationship.DailySnapshot.Day, longterm.TrajectoryPoint.Day, app.WorldStateView.Day
- `Decision`: experience.SelfKnowledgeRevisionCandidate.Decision, consent.TickConsentEvent.Decision, consent.ParticipantConsent.Decision
- `Delta`: attraction.Contribution.Delta, relationship.RelationshipDelta.Delta, drives.Contribution.Delta
- `Dimensions`: attraction.AttractionState.Dimensions, relcognition.DirectionalRelationship.Dimensions, psychology.SelfConcept.Dimensions
- `Drives`: psychology.AgentPsychState.Drives, drives.AgentDriveBundle.Drives, drives.DriveProfile.Drives
- `EffectiveAt`: relstructures.NetworkAgreement.EffectiveAt, relstructures.ExclusivityRule.EffectiveAt, courtship.RejectionRecord.EffectiveAt
- `EmotionType`: psychology.EmotionEpisode.EmotionType, psychology.EmotionDelta.EmotionType, psychology.EmotionStimulus.EmotionType
- `Emotional`: attraction.AttractionSnapshotPoint.Emotional, relcognition.AttractionSnapshot.Emotional, relforms.RelationshipTimelines.Emotional
- `EmotionalAwareness`: psychology.CoreSelfParams.EmotionalAwareness, drives.PsychContext.EmotionalAwareness, metacognition.MetacognitiveProfile.EmotionalAwareness
- `EmotionalCost`: experience.SelfKnowledgeRevisionCandidate.EmotionalCost, experience.RewardEvaluation.EmotionalCost, metacognition.DissonanceRecord.EmotionalCost, metacognition.RuminationRecord.EmotionalCost, relforms.ParticipantEvaluation.EmotionalCost
- `EmotionalSafety`: relcognition.DirectionalDimensions.EmotionalSafety, drives.PsychContext.EmotionalSafety, metacognition.ExpressionContext.EmotionalSafety, relforms.ParticipantEvaluation.EmotionalSafety, postintimacy.EvaluationSnapshot.EmotionalSafety, intimacy.TargetIntimacyState.EmotionalSafety
- `EmotionalValence`: attraction.InteractionSignal.EmotionalValence, metacognition.LatentSignal.EmotionalValence, metacognition.InternalSignal.EmotionalValence
- `EpisodeID`: conflict.DirectionalConflictAppraisal.EpisodeID, conflict.GrievanceMemory.EpisodeID, conflict.ApologyRecord.EpisodeID, conflict.RepairCommitment.EpisodeID
- `EvaluatedAt`: conflict.RepairCommitment.EvaluatedAt, consent.WillingnessState.EvaluatedAt, postintimacy.EvaluationSnapshot.EvaluatedAt
- `EventID`: attraction.InteractionSignal.EventID, relationship.RelationshipDelta.EventID, relcognition.RelationshipEvidence.EventID, relcognition.SharedEventRecord.EventID, memory.Entry.EventID, memory.SocialMemory.EventID, psychology.PerceivedEvent.EventID, psychology.Interpretation.EventID, psychology.AppraisalResult.EventID, psychology.Attribution.EventID, psychology.PsychologicalTrace.EventID, relstructures.StructureTimelineEntry.EventID, relstructures.AgreementAssessment.EventID, socialinfo.SocialProposition.EventID, event.Event.EventID
- `EventType`: relcognition.SharedEventRecord.EventType, psychology.PerceivedEvent.EventType, psychology.PsychologicalTrace.EventType, event.Event.EventType
- `EvidenceIDs`: psychology.PerceivedEvent.EvidenceIDs, psychology.Interpretation.EvidenceIDs, psychology.AppraisalResult.EvidenceIDs, psychology.Attribution.EvidenceIDs, psychology.ReflectedEvaluation.EvidenceIDs
- `Exclusivity`: relcognition.RelationshipAgreement.Exclusivity, relcognition.ExpectationVector.Exclusivity, relforms.RelationshipStructure.Exclusivity, courtship.SocialSignal.Exclusivity
- `ExperienceID`: experience.NostalgiaRecord.ExperienceID, experience.DelayedEvalTask.ExperienceID, experience.ExperienceRecord.ExperienceID, relforms.IntimateExperienceEvent.ExperienceID, postintimacy.ScheduledEvalTask.ExperienceID, postintimacy.PostIntimacyState.ExperienceID
- `ExpiresAt`: relcognition.RelationshipAgreement.ExpiresAt, psychology.ActionTendency.ExpiresAt, psychology.PsychologicalConflict.ExpiresAt, relstructures.NetworkAgreement.ExpiresAt, relstructures.ExclusivityRule.ExpiresAt, courtship.Invitation.ExpiresAt, courtship.SocialSignal.ExpiresAt, courtship.SocialOpportunity.ExpiresAt, courtship.RejectionRecord.ExpiresAt
- `Expressed`: consent.ExtendedBoundary.Expressed, metacognition.PsychologicalRepresentation.Expressed, intimacy.IntimacyMotivations.Expressed
- `Familiarity`: attraction.AttractionSnapshotPoint.Familiarity, attraction.AttractionState.Familiarity, relationship.Relationship.Familiarity, relationship.DailySnapshot.Familiarity, socialinfo.BeliefRecord.Familiarity, intimacy.TargetIntimacyState.Familiarity
- `Fear`: conflict.DirectionalConflictAppraisal.Fear, relationship.Relationship.Fear, emotion.State.Fear
- `FearOfAbandonment`: relcognition.DirectionalDimensions.FearOfAbandonment, consent.AutonomyProfile.FearOfAbandonment, intimacy.IntimacyPsychologyProfile.FearOfAbandonment
- `Guilt`: conflict.DirectionalConflictAppraisal.Guilt, relationship.Relationship.Guilt, relforms.ParticipantEvaluation.Guilt, postintimacy.EvaluationSnapshot.Guilt, intimacy.TargetIntimacyState.Guilt
- `Habituation`: attraction.AttractionState.Habituation, longterm.LongTermRelationState.Habituation, intimacy.TargetIntimacyState.Habituation
- `HomeID`: agent.Agent.HomeID, behavior.EvalContext.HomeID, social.CandidateAgent.HomeID
- `Honesty`: personality.Traits.Honesty, socialinfo.ObserverReputation.Honesty, config.CharacterPersonality.Honesty
- `Identity`: relcognition.DirectionalRelationship.Identity, drives.AgentDriveBundle.Identity, relforms.RelationshipTimelines.Identity
- `Importance`: experience.LifeMilestone.Importance, experience.PreferenceEstimate.Importance, experience.ExperienceRecord.Importance, memory.Entry.Importance, memory.SocialMemory.Importance, psychology.PerceivedEvent.Importance, psychology.AppraisalResult.Importance, psychology.SelfDimension.Importance, drives.Drive.Importance, drives.Preference.Importance, interaction.Commitment.Importance, intimacy.IntimacyMotivationItem.Importance
- `InitiatorID`: conflict.ConflictEpisode.InitiatorID, interaction.Interaction.InitiatorID, interaction.Commitment.InitiatorID, courtship.SocialOpportunity.InitiatorID
- `Intensity`: conflict.CommunicationWithdrawalState.Intensity, relcognition.SharedEventRecord.Intensity, experience.NostalgiaRecord.Intensity, psychology.EmotionEpisode.Intensity, psychology.EmotionStimulus.Intensity, metacognition.RuminationRecord.Intensity, courtship.RomanticDisclosure.Intensity, courtship.SocialSignal.Intensity, intimacy.IntimacyMotivationItem.Intensity
- `InteractionID`: agent.Agent.InteractionID, consent.TickConsentEvent.InteractionID, consent.ParticipantConsent.InteractionID, consent.ConsentContext.InteractionID, relforms.IntimateExperienceEvent.InteractionID, interaction.ConversationTurn.InteractionID
- `InteractionType`: consent.ConsentContext.InteractionType, consent.WillingnessState.InteractionType, social.SocialDecisionOutput.InteractionType
- `InternalTension`: drives.SexualPsychologyProfile.InternalTension, metacognition.PsychodynamicSnapshot.InternalTension, intimacy.DualControlExtended.InternalTension
- `Intimacy`: relcognition.RelationshipIdentity.Intimacy, longterm.LoveTriangle.Intimacy, longterm.LongTermRelationState.Intimacy, relforms.RelationshipTimelines.Intimacy
- `IsAdult`: attraction.ObserverContext.IsAdult, consent.AutonomyProfile.IsAdult, drives.DriveProfile.IsAdult, intimacy.IntimacyPsychologyProfile.IsAdult
- `Jealousy`: relationship.Relationship.Jealousy, relationship.DailySnapshot.Jealousy, personality.Traits.Jealousy, config.CharacterPersonality.Jealousy
- `Kind`: experience.NostalgiaRecord.Kind, memory.Entry.Kind, postintimacy.EmotionalAftereffect.Kind, world.LocationTarget.Kind
- `LastEvaluatedAt`: relcognition.RelationshipEvaluation.LastEvaluatedAt, experience.ExperienceRecord.LastEvaluatedAt, postintimacy.PostIntimacyState.LastEvaluatedAt, courtship.CourtshipState.LastEvaluatedAt
- `Loneliness`: drives.PsychContext.Loneliness, emotion.State.Loneliness, metacognition.AttributionContext.Loneliness
- `Motivation`: consent.WillingnessState.Motivation, consent.IntimacyDecisionContext.Motivation, courtship.CourtshipState.Motivation
- `Name`: agent.Agent.Name, social.CandidateAgent.Name, drives.Drive.Name, world.LocationTarget.Name, world.Map.Name, perception.ObservableAgent.Name, intimacy.CouplingRuleSpec.Name
- `NewValue`: relationship.RelationshipDelta.NewValue, psychology.EmotionDelta.NewValue, psychology.SelfChangeRecord.NewValue
- `Nostalgia`: experience.AgentDevState.Nostalgia, experience.RewardEvaluation.Nostalgia, postintimacy.EvaluationSnapshot.Nostalgia
- `Novelty`: attraction.AttractionSnapshotPoint.Novelty, attraction.AttractionState.Novelty, longterm.LongTermRelationState.Novelty, psychology.AppraisalResult.Novelty, intimacy.TargetIntimacyState.Novelty
- `ObserverID`: attraction.AttractionState.ObserverID, attraction.ObserverContext.ObserverID, attraction.PerceivedAgentProfile.ObserverID, relcognition.RelationshipBelief.ObserverID, relcognition.DirectionalRelationship.ObserverID, psychology.ReflectedEvaluation.ObserverID, relstructures.MetamourView.ObserverID, consent.PowerAsymmetryAssessment.ObserverID, socialinfo.ObserverReputation.ObserverID, perception.Perception.ObserverID
- `OccurredAt`: experience.LifeMilestone.OccurredAt, longterm.SharedMilestone.OccurredAt, relstructures.AgreementAssessment.OccurredAt, postintimacy.PostIntimacyState.OccurredAt
- `OldValue`: relationship.RelationshipDelta.OldValue, psychology.EmotionDelta.OldValue, psychology.SelfChangeRecord.OldValue
- `OwnerID`: relcognition.PersonalRelationshipBoundary.OwnerID, memory.SocialMemory.OwnerID, consent.ExtendedBoundary.OwnerID
- `PairID`: relcognition.ThirdPartyRelationshipBelief.PairID, relcognition.RelationshipPair.PairID, relcognition.RelationshipRepresentation.PairID, relforms.RelationshipStructure.PairID
- `ParticipantIDs`: longterm.SharedRoutine.ParticipantIDs, longterm.SharedMilestone.ParticipantIDs, relstructures.NetworkAgreement.ParticipantIDs, relstructures.StructureTimelineEntry.ParticipantIDs, consent.ConsentContext.ParticipantIDs, relforms.IntimateExperienceEvent.ParticipantIDs
- `Participants`: memory.Entry.Participants, relstructures.ExclusivityRule.Participants, relforms.TimelineEntry.Participants, interaction.Interaction.Participants, interaction.Commitment.Participants
- `Passion`: longterm.LoveTriangle.Passion, longterm.TrajectoryPoint.Passion, longterm.LongTermRelationState.Passion
- `Perceived`: attraction.AttractionState.Perceived, experience.PreferenceRepresentation.Perceived, metacognition.PsychologicalRepresentation.Perceived, intimacy.IntimacyMotivations.Perceived
- `Preferences`: experience.AgentDevState.Preferences, drives.AgentDriveBundle.Preferences, drives.AttractionPreferenceProfile.Preferences
- `Priority`: behavior.Action.Priority, behavior.Candidate.Priority, consent.TickConsentEvent.Priority
- `PrivacyLevel`: metacognition.ExpressionContext.PrivacyLevel, courtship.Invitation.PrivacyLevel, courtship.SocialOpportunity.PrivacyLevel
- `PrivacyPreference`: drives.SexualPsychologyProfile.PrivacyPreference, courtship.CourtshipProfile.PrivacyPreference, intimacy.RelationshipOrientationProfile.PrivacyPreference
- `PrivacyScope`: relforms.IntimateExperienceEvent.PrivacyScope, relforms.RelationshipStructure.PrivacyScope, socialinfo.SecretRecord.PrivacyScope
- `Profiles`: relstructures.PersistedState.Profiles, consent.PersistedState.Profiles, courtship.PersistedState.Profiles, intimacy.PersistedState.Profiles
- `PropositionID`: socialinfo.SocialProposition.PropositionID, socialinfo.BeliefRecord.PropositionID, socialinfo.InformationTransmission.PropositionID
- `Reason`: agent.HistoryEntry.Reason, behavior.Action.Reason, behavior.Candidate.Reason, conflict.CommunicationWithdrawalState.Reason, relationship.RelationshipDelta.Reason, psychology.EmotionEpisode.Reason, psychology.EmotionDelta.Reason, psychology.EmotionStimulus.Reason, psychology.SelfChangeRecord.Reason, consent.RevocationRecord.Reason, social.SocialDecisionOutput.Reason, drives.DriveConflict.Reason, interaction.Interaction.Reason, interaction.Commitment.Reason
- `RecipientID`: socialinfo.KnowledgeEvidence.RecipientID, courtship.RomanticDisclosure.RecipientID, courtship.SocialSignal.RecipientID
- `Regret`: experience.RewardEvaluation.Regret, relforms.ParticipantEvaluation.Regret, postintimacy.EvaluationSnapshot.Regret
- `RejectionSensitivity`: relcognition.RelationshipSchemaProfile.RejectionSensitivity, psychology.CoreSelfParams.RejectionSensitivity, drives.PsychContext.RejectionSensitivity, drives.SexualPsychologyProfile.RejectionSensitivity, courtship.CourtshipProfile.RejectionSensitivity
- `RelationshipReadiness`: consent.ReadinessState.RelationshipReadiness, courtship.CourtshipProfile.RelationshipReadiness, courtship.CourtshipMotivation.RelationshipReadiness
- `Relief`: experience.RewardEvaluation.Relief, relforms.ParticipantEvaluation.Relief, postintimacy.EvaluationSnapshot.Relief
- `RepetitionCount`: experience.HabitRecord.RepetitionCount, longterm.SharedRoutine.RepetitionCount, metacognition.RuminationRecord.RepetitionCount
- `Romantic`: attraction.AttractionSnapshotPoint.Romantic, relcognition.RelationshipIdentity.Romantic, relcognition.AttractionSnapshot.Romantic
- `Salience`: attraction.AttractionState.Salience, metacognition.LatentSignal.Salience, metacognition.InternalSignal.Salience
- `Satisfaction`: relcognition.RelationshipEvaluation.Satisfaction, experience.RewardEvaluation.Satisfaction, drives.Drive.Satisfaction, postintimacy.EvaluationSnapshot.Satisfaction
- `Scope`: relstructures.ExclusivityRule.Scope, consent.TickConsentEvent.Scope, consent.ConsentContext.Scope, consent.WillingnessState.Scope, courtship.RejectionRecord.Scope
- `Score`: behavior.Candidate.Score, social.SocialDecisionOutput.Score, drives.PreferenceMatchResult.Score
- `SelfAcceptance`: psychology.CoreSelfParams.SelfAcceptance, drives.PsychContext.SelfAcceptance, drives.IdentityProfile.SelfAcceptance, metacognition.MetacognitiveProfile.SelfAcceptance, postintimacy.EvaluationSnapshot.SelfAcceptance
- `SelfEsteem`: psychology.CoreSelfParams.SelfEsteem, drives.PsychContext.SelfEsteem, personality.Traits.SelfEsteem, config.CharacterPersonality.SelfEsteem
- `SenderID`: conflict.ApologyRecord.SenderID, socialinfo.InformationTransmission.SenderID, courtship.Invitation.SenderID, courtship.RomanticDisclosure.SenderID
- `Sexual`: attraction.AttractionSnapshotPoint.Sexual, relcognition.AttractionSnapshot.Sexual, drives.AgentDriveBundle.Sexual
- `Shame`: conflict.DirectionalConflictAppraisal.Shame, drives.PsychContext.Shame, relforms.ParticipantEvaluation.Shame, postintimacy.EvaluationSnapshot.Shame, intimacy.TargetIntimacyState.Shame
- `ShameSensitivity`: psychology.CoreSelfParams.ShameSensitivity, drives.PsychContext.ShameSensitivity, metacognition.MetacognitiveProfile.ShameSensitivity
- `SignalID`: metacognition.LatentSignal.SignalID, metacognition.InternalSignal.SignalID, metacognition.InterpretedState.SignalID, courtship.SocialSignal.SignalID, courtship.SignalInterpretation.SignalID
- `Social`: attraction.AttractionSnapshotPoint.Social, relcognition.RelationshipIdentity.Social, relcognition.AttractionSnapshot.Social, needs.State.Social
- `Source`: attraction.PerceivedTraitEstimate.Source, relcognition.RelationshipEvidence.Source, memory.Entry.Source, drives.Contribution.Source, drives.Preference.Source, config.DriveInteractionRule.Source, intimacy.CouplingRuleSpec.Source
- `SourceEventID`: experience.ExperienceRecord.SourceEventID, psychology.ActionTendency.SourceEventID, psychology.EmotionEpisode.SourceEventID, consent.ExtendedBoundary.SourceEventID, relforms.TimelineEntry.SourceEventID, courtship.RejectionRecord.SourceEventID
- `SpeakerID`: metacognition.ExpressionContext.SpeakerID, metacognition.ExpressionOutput.SpeakerID, interaction.ConversationTurn.SpeakerID, interaction.Interaction.SpeakerID
- `Stage`: conflict.ConflictEpisode.Stage, postintimacy.ScheduledEvalTask.Stage, postintimacy.EvaluationSnapshot.Stage, courtship.DecisionTimelineEntry.Stage
- `StartedAt`: conflict.CommunicationWithdrawalState.StartedAt, psychology.EmotionEpisode.StartedAt, relforms.IntimateExperienceEvent.StartedAt, postintimacy.EmotionalAftereffect.StartedAt
- `States`: longterm.PersistedState.States, postintimacy.PersistedState.States, courtship.PersistedState.States, intimacy.PersistedState.States
- `Stats`: agent.Agent.Stats, longterm.PersistedState.Stats, relstructures.PersistedState.Stats, consent.PersistedState.Stats, relforms.PersistedState.Stats, socialinfo.PersistedState.Stats, postintimacy.PersistedState.Stats, courtship.PersistedState.Stats
- `Status`: agent.HistoryEntry.Status, behavior.Action.Status, relcognition.RelationshipAgreement.Status, relstructures.NetworkAgreement.Status, relstructures.AgreementAssessment.Status, relstructures.ExclusivityRule.Status, consent.WillingnessState.Status, consent.ExtendedBoundary.Status, socialinfo.SecretRecord.Status, postintimacy.PostExperienceExpectation.Status, interaction.Commitment.Status, courtship.Invitation.Status, courtship.RomanticDisclosure.Status
- `Strength`: longterm.SharedRoutine.Strength, memory.Entry.Strength, memory.SocialMemory.Strength, psychology.ActionTendency.Strength
- `Summary`: longterm.SharedMilestone.Summary, memory.SocialMemory.Summary, psychology.PerceivedEvent.Summary, psychology.PsychologicalTrace.Summary, interaction.ConversationTurn.Summary, interaction.DialogueOutput.Summary, courtship.DecisionTimelineEntry.Summary, intimacy.TimelineEntry.Summary, event.Event.Summary
- `SurfaceIssue`: conflict.DirectionalConflictAppraisal.SurfaceIssue, conflict.GrievanceMemory.SurfaceIssue, conflict.ConflictEpisode.SurfaceIssue
- `Target`: agent.HistoryEntry.Target, attraction.AttractionDimState.Target, behavior.Action.Target, behavior.Candidate.Target, config.DriveInteractionRule.Target, intimacy.CouplingRuleSpec.Target, event.Location.Target
- `TargetPoint`: behavior.Action.TargetPoint, behavior.Candidate.TargetPoint, interaction.Commitment.TargetPoint
- `Timestamp`: relcognition.RelationshipEvidence.Timestamp, relcognition.SharedEventRecord.Timestamp, experience.ChoiceRecord.Timestamp, relstructures.StructureTimelineEntry.Timestamp, consent.TickConsentEvent.Timestamp, consent.RevocationRecord.Timestamp, metacognition.ExpressionContext.Timestamp, metacognition.ExpressionOutput.Timestamp, relforms.TimelineEntry.Timestamp, socialinfo.KnowledgeEvidence.Timestamp, socialinfo.InformationTransmission.Timestamp, courtship.SocialSignal.Timestamp, courtship.SignalInterpretation.Timestamp, courtship.DecisionTimelineEntry.Timestamp, intimacy.TimelineEntry.Timestamp
- `Tone`: interaction.ConversationTurn.Tone, interaction.DialogueOutput.Tone, interaction.Interaction.Tone
- `Topic`: metacognition.RuminationRecord.Topic, metacognition.ExpressionContext.Topic, interaction.ConversationTurn.Topic, interaction.DialogueOutput.Topic, interaction.Interaction.Topic
- `Trust`: relationship.Relationship.Trust, relationship.DailySnapshot.Trust, longterm.LongTermRelationState.Trust, metacognition.ExpressionContext.Trust, intimacy.TargetIntimacyState.Trust
- `Type`: behavior.Action.Type, behavior.Candidate.Type, memory.SocialMemory.Type, psychology.ActionTendency.Type, app.OutboundMsg.Type, interaction.Interaction.Type, courtship.Invitation.Type, courtship.RomanticDisclosure.Type, intimacy.IntimacyMotivationItem.Type
- `Uncertainty`: attraction.AttractionState.Uncertainty, attraction.PerceivedTraitEstimate.Uncertainty, relcognition.RelationshipBelief.Uncertainty, relcognition.DirectionalRelationship.Uncertainty, metacognition.RuminationRecord.Uncertainty, socialinfo.BeliefRecord.Uncertainty, courtship.ActionUtilityResult.Uncertainty
- `Valence`: relcognition.RelationshipEvidence.Valence, memory.SocialMemory.Valence, psychology.MoodState.Valence
- `Version`: relationship.Relationship.Version, experience.MemoryReappraisal.Version, psychology.AppraisalResult.Version, relstructures.NetworkAgreement.Version, relstructures.ExclusivityRule.Version, app.OutboundMsg.Version, consent.TickConsentEvent.Version, postintimacy.EvaluationSnapshot.Version, world.Map.Version
- `Visibility`: relcognition.PersonalRelationshipBoundary.Visibility, relstructures.NetworkAgreement.Visibility, relstructures.StructureTimelineEntry.Visibility, relforms.IntimateExperienceEvent.Visibility, relforms.TimelineEntry.Visibility, socialinfo.SocialProposition.Visibility, socialinfo.InformationTransmission.Visibility, courtship.SocialSignal.Visibility
- `Weather`: behavior.EvalContext.Weather, app.Engine.Weather, app.WorldStateView.Weather
- `WorkplaceID`: agent.Agent.WorkplaceID, behavior.EvalContext.WorkplaceID, social.CandidateAgent.WorkplaceID
- `WorldID`: app.OutboundMsg.WorldID, app.WorldStateView.WorldID, event.Event.WorldID
- `X`: agent.Agent.X, social.CandidateAgent.X, interaction.Position.X, interaction.Direction.X, perception.ObservableAgent.X, config.Point.X, event.Location.X
- `Y`: agent.Agent.Y, social.CandidateAgent.Y, interaction.Position.Y, interaction.Direction.Y, perception.ObservableAgent.Y, config.Point.Y, event.Location.Y
