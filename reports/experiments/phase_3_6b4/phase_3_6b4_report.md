# Phase 3.6B-4 — Social Networks & Group Dynamics Report

## 1. Reused Mechanisms
- `relationship.Manager` (`ForAgent`, `ApplyDelta`, `ComputeNetworkStats`)
- `socialinfo.Manager` (`RecordObjectiveFact`, `ObserveFact`, `TransmitMessage` with circular-source dedup, `UpdateReputation`, `GetReputation`)
- `interaction.Manager` (`JoinGroup`, `TypeGroupTalk`)
- `social.RuleBasedSocialDecisionProvider` & `app.Engine`

## 2. New Multi-Agent Capabilities
- **`engine/internal/groups/`**:
  - **Objective Network Analytics** (`ComputeObjectiveNetworkMetrics`): Degree Centrality, Weighted Degree, Brandes Betweenness Centrality, Clustering Coefficient, Density, Reciprocity, Isolates, and observer-only `EmergentCircle`s.
  - **Two-Layer Group Model**: `EmergentCircle` (observer-only) vs `SocialGroup` (formed only after `>= 3` repeated shared group interactions in the same `ActivityContext`), with `GroupMember` roles (`Initiator`, `Coordinator`, `Connector`, `Supporter`, `Mediator`, `ActiveParticipant`, `PeripheralParticipant`), `GroupNorm`s, `LeaveGroup`, and `SplitGroup`.
  - **Differentiated Multi-Agent Participation & Social Influence**: `ParticipationMode` (`PartInitiate`, `PartActive`, `PartListen`, `PartAgree`, `PartDissent`, `PartSilent`, `PartEarlyLeave`) and `EvaluateSocialInfluence` separating informational vs normative influence (`InflSurfaceComply` vs `InflOppose`/`InflInternalChange`).
  - **Utility AI & SocialInfo Integration**: Wired `SocialInfo.GetReputation`, `SocialInfo.UpdateReputation`, `SocialInfo.TransmitMessage`, and `Groups.UtilityBonusForTarget` into `social_loop.go`.
  - **Persistence & UI**: `GroupsJSON` + `social_groups` table in `sqlite.go`; `GET /agents/{id}/groups` & `GET /network/groups` in `server.go`; `"群体与网络"` tab (index 25) in Godot `InnerWorldPanel`.

## 3. 3-Seed 365-Day Experimental Summary (`cmd/socialcheck`, step=300s)
- **Seed 35106 (Day 365)**: `emergent_circle_count=1`, `active_group_count=3`, `disbanded_group_count=2`, `total_group_interactions=161`, `avg_network_density=0.470`, `avg_clustering=0.673`, `reciprocity=1.000`.
- **17 Acceptance Tests (`TestPhase36B4All17GroupTests`)**: All passed (normal `0.582s`, `-race` `2.659s`).
