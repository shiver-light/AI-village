package groups

type GroupRole string

const (
	RoleInitiator             GroupRole = "Initiator"
	RoleCoordinator           GroupRole = "Coordinator"
	RoleConnector             GroupRole = "Connector"
	RoleSupporter             GroupRole = "Supporter"
	RoleMediator              GroupRole = "Mediator"
	RoleActiveParticipant     GroupRole = "ActiveParticipant"
	RolePeripheralParticipant GroupRole = "PeripheralParticipant"
)

type ParticipationMode string

const (
	PartInitiate   ParticipationMode = "initiate"
	PartActive     ParticipationMode = "active"
	PartListen     ParticipationMode = "listen"
	PartAgree      ParticipationMode = "agree"
	PartDissent    ParticipationMode = "dissent"
	PartSilent     ParticipationMode = "silent"
	PartEarlyLeave ParticipationMode = "early_leave"
)

type SocialInfluenceOutcome string

const (
	InflAccept        SocialInfluenceOutcome = "accept"
	InflPartial       SocialInfluenceOutcome = "partial_accept"
	InflObserve       SocialInfluenceOutcome = "continue_observing"
	InflSkeptical     SocialInfluenceOutcome = "skeptical"
	InflOppose        SocialInfluenceOutcome = "oppose"
	InflSurfaceComply SocialInfluenceOutcome = "surface_comply"
	InflInternalChange SocialInfluenceOutcome = "internal_change"
)

type NormKind string

const (
	NormPunctuality  NormKind = "punctuality"
	NormTurnTaking   NormKind = "turn_taking"
	NormMutualHelp   NormKind = "mutual_help"
	NormRespectSpace NormKind = "respect_space"
	NormSharedDuty   NormKind = "shared_duty"
)

type GroupNorm struct {
	NormID              string   `json:"norm_id"`
	GroupID             string   `json:"group_id"`
	Kind                NormKind `json:"kind"`
	DescriptiveStrength float64  `json:"descriptive_strength"`
	InjunctiveStrength  float64  `json:"injunctive_strength"`
	ExplicitRule        bool     `json:"explicit_rule"`
	UpdatedAt           int64    `json:"updated_at"`
}

type GroupMember struct {
	AgentID                string    `json:"agent_id"`
	JoinTime               int64     `json:"join_time"`
	ParticipationLevel     float64   `json:"participation_level"`
	PerceivedBelonging     float64   `json:"perceived_belonging"`
	PerceivedAcceptance    float64   `json:"perceived_acceptance"`
	IdentificationStrength float64   `json:"identification_strength"`
	GroupSatisfaction      float64   `json:"group_satisfaction"`
	SocialSafety           float64   `json:"social_safety"`
	GroupCommitment        float64   `json:"group_commitment"`
	Role                   GroupRole `json:"role"`
	InitiatedCount         int       `json:"initiated_count"`
	HelpCount              int       `json:"help_count"`
	LastParticipationAt    int64     `json:"last_participation_at"`
	Exited                 bool      `json:"exited,omitempty"`
	ExitReason             string    `json:"exit_reason,omitempty"`
}

type SocialGroup struct {
	GroupID            string                  `json:"group_id"`
	CreationTime       int64                   `json:"creation_time"`
	ActivityContext    string                  `json:"activity_context"`
	SharedGoals        []string                `json:"shared_goals,omitempty"`
	Members            map[string]*GroupMember `json:"members"`
	Norms              map[NormKind]*GroupNorm `json:"norms,omitempty"`
	InteractionHistory []string                `json:"interaction_history,omitempty"`
	GroupActivityCount int                     `json:"group_activity_count"`
	RecognizedIdentity string                  `json:"recognized_identity"`
	Stability          float64                 `json:"stability"`
	LastActiveTime     int64                   `json:"last_active_time"`
	Active             bool                    `json:"active"`
	DisbandedReason    string                  `json:"disbanded_reason,omitempty"`
}

// EmergentCircle is an observer-only implicit community discovered from relationship ties.
// It never automatically assigns subjective belongingness to agents.
type EmergentCircle struct {
	CircleID  string   `json:"circle_id"`
	MemberIDs []string `json:"member_ids"`
	Cohesion  float64  `json:"cohesion"`
}

type NetworkMetricsSnapshot struct {
	UpdatedAt             int64              `json:"updated_at"`
	DegreeCentrality      map[string]float64 `json:"degree_centrality"`
	WeightedDegree        map[string]float64 `json:"weighted_degree"`
	BetweennessCentrality map[string]float64 `json:"betweenness_centrality"`
	ClusteringCoefficient map[string]float64 `json:"clustering_coefficient"`
	AvgClustering         float64            `json:"avg_clustering"`
	Density               float64            `json:"density"`
	Reciprocity           float64            `json:"reciprocity"`
	Isolates              []string           `json:"isolates"`
	EmergentCircles       []EmergentCircle   `json:"emergent_circles"`
	Connectors            []string           `json:"connectors"`
}

type GroupStats struct {
	EmergentCircleCount      int   `json:"emergent_circle_count"`
	ActiveGroupCount         int   `json:"active_group_count"`
	DisbandedGroupCount      int   `json:"disbanded_group_count"`
	TotalGroupInteractions   int64 `json:"total_group_interactions"`
	SocialInfluenceEvents    int64 `json:"social_influence_events"`
	IndependentDissents      int64 `json:"independent_dissents"`
	SurfaceCompliances       int64 `json:"surface_compliances"`
	TriadicIntroductions     int64 `json:"triadic_introductions"`
	ExclusionEvents          int64 `json:"exclusion_events"`
	GroupSplits              int64 `json:"group_splits"`
	AvgNetworkDensity        float64 `json:"avg_network_density"`
	AvgClustering            float64 `json:"avg_clustering"`
	Reciprocity              float64 `json:"reciprocity"`
}

type AgentGroupView struct {
	AgentID     string         `json:"agent_id"`
	Groups      []*SocialGroup `json:"groups"`
	Roles       []GroupRole    `json:"roles"`
	Isolated    bool           `json:"isolated"`
	Degree      float64        `json:"degree"`
	Betweenness float64        `json:"betweenness"`
}
