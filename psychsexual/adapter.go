package psychsexual

import (
	"fmt"
	"math/rand"
)

// ContextProvider 为与外部世界解耦的环境输入提供者接口。
type ContextProvider interface {
	NextContext(step int) ContextSignal
}

// ActionHandler 为与外部世界解耦的动作执行与反馈回调接口。
// 若 hasFeedback 为 true，引擎将调用 ApplyFeedback(accepted)。
type ActionHandler interface {
	HandleAction(step int, res ActionResult) (accepted bool, hasFeedback bool)
}

// Runner 通过极薄的接口层将 Engine、ContextProvider、ActionHandler 与 Telemetry 串联运行。
type Runner struct {
	Engine    *Engine
	Provider  ContextProvider
	Handler   ActionHandler
	Telemetry *Telemetry
}

// RunSteps 执行指定步数的闭环仿真。
func (r *Runner) RunSteps(steps int) {
	if r.Telemetry != nil {
		r.Telemetry.Runs++
	}
	for s := 1; s <= steps; s++ {
		sig := r.Provider.NextContext(s)
		res := r.Engine.Step(sig)
		if r.Telemetry != nil {
			r.Telemetry.Record(res)
		}
		if r.Handler != nil {
			if accepted, hasFeedback := r.Handler.HandleAction(s, res); hasFeedback {
				r.Engine.ApplyFeedback(accepted)
				if r.Telemetry != nil {
					r.Telemetry.RecordActionFeedback(res.Action, accepted)
				}
			}
		}
	}
}

// StepInput 为 ContextSignal 的语义别名，方便外部世界接入。
type StepInput = ContextSignal

// PresetName 表示内置人设模板名称。
type PresetName string

// WorldContext 为 AI-village 主循环传入的轻量环境上下文。
type WorldContext struct {
	LocationType         string  `json:"location_type"`
	NearbyCount          int     `json:"nearby_count"`
	HasCostumeItem       bool    `json:"has_costume_item"`
	HasFetishItem        bool    `json:"has_fetish_item"`
	PartnerDominanceTone float64 `json:"partner_dominance_tone"`
	RomanticAtmosphere   float64 `json:"romantic_atmosphere"`
}

// MapWorldToInput 将 AI-village 的场景与氛围信号映射为底层引擎输入。
func MapWorldToInput(ctx WorldContext) StepInput {
	basePrivacy := 0.55
	switch ctx.LocationType {
	case "bedroom":
		basePrivacy = 0.95
	case "private_room":
		basePrivacy = 0.85
	case "bar":
		basePrivacy = 0.40
	case "street", "public_square":
		basePrivacy = 0.30
	}

	nearby := ctx.NearbyCount
	if nearby < 0 {
		nearby = 0
	}
	privacy := clamp(basePrivacy-0.25*float64(nearby), 0.05, 1.0)
	if (ctx.LocationType == "street" || ctx.LocationType == "public_square") && privacy > 0.30 {
		privacy = 0.30
	}

	return StepInput{
		Dt:             1.0,
		Privacy:        privacy,
		OffloadCue:     clamp(ctx.PartnerDominanceTone, 0, 1),
		SexCue:         clamp(ctx.RomanticAtmosphere, 0, 1),
		HasCostumeCue:  ctx.HasCostumeItem,
		HasFetishCue:   ctx.HasFetishItem,
	}
}

// AgentRuntime 托管单个智能体的姓名、特质与心理引擎状态。
type AgentRuntime struct {
	ID         string
	Name       string
	Preset     PresetName
	Engine     *Engine
	LastAction Action
	LastConc   *ConcreteAction
	LastStep   ActionResult
}

// DyadicRel 维护双人关系的信任度与亲密度。
type DyadicRel struct {
	Trust    float64
	Intimacy float64
}

// PsychDirective 为输出给 LLM 表现层的结构化心理指令与自然语言提示词块。
type PsychDirective struct {
	Action                  Action        `json:"action"`
	ConcreteID              string        `json:"concrete_id"`
	BlockReason             BlockReason   `json:"block_reason"`
	ShameMode               ShameMode     `json:"shame_mode"`
	Dependence              float64       `json:"dependence"`
	EvoEvent                string        `json:"evo_event"`
	StageSummary            string        `json:"stage_summary"`
	ExchangeNeedsMorePeople bool          `json:"exchange_needs_more_people,omitempty"`
	Intent                  MinimalIntent `json:"intent"`
	PromptBlock             string        `json:"prompt_block"`
}

// VillageAdapter 托管多智能体心理引擎实例与双人关系状态。
type VillageAdapter struct {
	agents  map[string]*AgentRuntime
	rels    map[string]*DyadicRel
	catalog []ConcreteAction
	rng     *rand.Rand
	seed    int64
	seq     int64
}

// NewVillageAdapter 创建 AI-village 心理适配管理器。
func NewVillageAdapter(seed int64) *VillageAdapter {
	return &VillageAdapter{
		agents:  make(map[string]*AgentRuntime),
		rels:    make(map[string]*DyadicRel),
		catalog: DefaultActionCatalog(),
		rng:     rand.New(rand.NewSource(seed)),
		seed:    seed,
	}
}

func pairKey(idA, idB string) string {
	if idA > idB {
		idA, idB = idB, idA
	}
	return idA + "<->" + idB
}

// RegisterAgent 注册智能体并按指定预设初始化其独立心理引擎（默认开启演化）。
func (v *VillageAdapter) RegisterAgent(id, name string, preset PresetName) error {
	var found *Preset
	for _, p := range BuiltinPresets() {
		if p.Name == string(preset) {
			cp := p
			found = &cp
			break
		}
	}
	if found == nil {
		return fmt.Errorf("unknown preset: %s", preset)
	}
	v.registerWithTraits(id, name, preset, found.Traits)
	return nil
}

// RegisterAgentWithTraits 使用显式构造的 Traits（如 YAML 覆写或 Custom 人设）注册智能体。
func (v *VillageAdapter) RegisterAgentWithTraits(id, name string, preset PresetName, traits Traits) {
	v.registerWithTraits(id, name, preset, traits)
}

func (v *VillageAdapter) registerWithTraits(id, name string, preset PresetName, traits Traits) {
	v.seq++
	eng := NewEngine(traits, v.seed+v.seq*1009)
	eng.EnableEvolution = true
	v.agents[id] = &AgentRuntime{
		ID:     id,
		Name:   name,
		Preset: preset,
		Engine: eng,
	}
}

// SetRelation 设置两名智能体之间的初始或当前信任度与亲密度。
func (v *VillageAdapter) SetRelation(idA, idB string, trust, intimacy float64) {
	v.rels[pairKey(idA, idB)] = &DyadicRel{
		Trust:    clamp(trust, 0, 1),
		Intimacy: clamp(intimacy, 0, 1),
	}
}

// GetAgent 返回指定智能体运行态只读指针。
func (v *VillageAdapter) GetAgent(id string) (*AgentRuntime, bool) {
	ag, ok := v.agents[id]
	return ag, ok
}

// GetRelation 返回两名智能体当前的信任度与亲密度。
func (v *VillageAdapter) GetRelation(idA, idB string) (trust, intimacy float64) {
	rel, ok := v.rels[pairKey(idA, idB)]
	if !ok {
		return 0.50, 0.40
	}
	return rel.Trust, rel.Intimacy
}

func (v *VillageAdapter) getOrCreateRel(idA, idB string) *DyadicRel {
	k := pairKey(idA, idB)
	rel, ok := v.rels[k]
	if !ok {
		rel = &DyadicRel{Trust: 0.50, Intimacy: 0.40}
		v.rels[k] = rel
	}
	return rel
}

// GetAgentSummary 返回指定智能体当前的心理演化只读摘要（供渲染器与观测端读取）。
func (v *VillageAdapter) GetAgentSummary(id string) (map[string]any, bool) {
	ag, ok := v.agents[id]
	if !ok || ag.Engine == nil {
		return nil, false
	}
	st := ag.Engine.State
	shame := st.ShameMode
	if shame == "" {
		shame = ShameNormal
	}
	concID := ""
	if ag.LastConc != nil {
		concID = ag.LastConc.ID
	}
	return map[string]any{
		"id":               ag.ID,
		"name":             ag.Name,
		"preset":           string(ag.Preset),
		"ses":              ag.Engine.Traits.SES,
		"a_phys":           st.APhys,
		"a_free":           ag.LastStep.Metrics.AFree,
		"u_fan":            ag.LastStep.Metrics.UFan,
		"u_act":            ag.LastStep.Metrics.UAct,
		"block_reason":     string(ag.LastStep.BlockReason),
		"stage":            st.Stage,
		"ntr_stage":        st.NTRStage,
		"group_stage":      st.GroupStage,
		"shame_mode":       string(shame),
		"dependence":       st.Dependence,
		"habituation":      st.Habituation,
		"curr_sis1":        st.CurrSIS1,
		"curr_sis2":        st.CurrSIS2,
		"curr_alpha_gap":   st.CurrAlphaGap,
		"last_action":      string(ag.LastAction),
		"last_concrete_id": concID,
		"preferences":      ag.Engine.Traits.Preferences,
		"hard_limits":      ag.Engine.Traits.HardLimits,
	}, true
}

// GetAgentState 返回指定智能体的底层 State 副本（用于与 RuntimeManager 保持状态一致）。
func (v *VillageAdapter) GetAgentState(id string) (State, bool) {
	ag, ok := v.agents[id]
	if !ok || ag.Engine == nil {
		return State{}, false
	}
	return ag.Engine.State, true
}

// SyncAgentState 将外部 RuntimeManager 的演化/生理状态同步进 VillageAdapter。
func (v *VillageAdapter) SyncAgentState(id string, st State) bool {
	ag, ok := v.agents[id]
	if !ok || ag.Engine == nil {
		return false
	}
	ag.Engine.State = st
	return true
}

// TickDyad 推进双人单拍心理决策、动作解析与耦合演化，并生成可直接注入 Prompt 的指令块。
func (v *VillageAdapter) TickDyad(idA, idB string, ctx WorldContext) (dirA, dirB PsychDirective, err error) {
	agA, okA := v.agents[idA]
	if !okA {
		return dirA, dirB, fmt.Errorf("agent not registered: %s", idA)
	}
	agB, okB := v.agents[idB]
	if !okB {
		return dirA, dirB, fmt.Errorf("agent not registered: %s", idB)
	}
	rel := v.getOrCreateRel(idA, idB)

	baseSig := MapWorldToInput(ctx)
	consent := clamp(0.45*rel.Trust+0.45*rel.Intimacy, 0, 1)

	sigA := baseSig
	sigA.Trust = rel.Trust
	sigA.PerceivedConsent = consent
	sigB := baseSig
	sigB.Trust = rel.Trust
	sigB.PerceivedConsent = consent

	resA := agA.Engine.Step(sigA)
	resB := agB.Engine.Step(sigB)

	concA := ResolveActionWithPartner(v.rng, agA.Engine.Traits, agA.Engine.State, agB.Engine.Traits, agB.Engine.State, true, resA, sigA, rel.Intimacy, rel.Trust, v.catalog)
	concB := ResolveActionWithPartner(v.rng, agB.Engine.Traits, agB.Engine.State, agA.Engine.Traits, agA.Engine.State, true, resB, sigB, rel.Intimacy, rel.Trust, v.catalog)

	trustBefore := rel.Trust
	accA, hlA := v.evalSide(resA.Action, concA, resB, agB.Engine.Traits, agA.Engine, rel)
	accB, hlB := v.evalSide(resB.Action, concB, resA, agA.Engine.Traits, agB.Engine, rel)
	trustDelta := rel.Trust - trustBefore

	evA := v.evolveSide(agA, agB, resA.Action, concA, concB, accA, hlA, baseSig.Privacy, rel, trustDelta)
	evB := v.evolveSide(agB, agA, resB.Action, concB, concA, accB, hlB, baseSig.Privacy, rel, trustDelta)

	agA.LastAction = resA.Action
	agA.LastConc = concA
	agA.LastStep = resA
	agB.LastAction = resB.Action
	agB.LastConc = concB
	agB.LastStep = resB

	dirA = buildDirective(agA.Engine.State, resA, concA, evA)
	applyExchangeSceneGate(&dirA, ctx.NearbyCount)
	dirA.Intent = BuildMinimalIntent(dirA)
	dirA.PromptBlock = RenderPromptBlock(agA.Name, agB.Name, dirA)

	dirB = buildDirective(agB.Engine.State, resB, concB, evB)
	applyExchangeSceneGate(&dirB, ctx.NearbyCount)
	dirB.Intent = BuildMinimalIntent(dirB)
	dirB.PromptBlock = RenderPromptBlock(agB.Name, agA.Name, dirB)

	return dirA, dirB, nil
}

func (v *VillageAdapter) evalSide(
	act Action,
	conc *ConcreteAction,
	partnerRes ActionResult,
	partnerTraits Traits,
	actorEng *Engine,
	rel *DyadicRel,
) (accepted bool, hardLimitHit bool) {
	if act != ActionProbe && act != ActionInitiate {
		return false, false
	}
	if conc != nil && partnerTraits.HardLimits[conc.Type] {
		if act == ActionProbe {
			rel.Trust = clamp(rel.Trust-0.02, 0, 1)
			rel.Intimacy = clamp(rel.Intimacy-0.01, 0, 1)
			actorEng.ApplyFeedback(false)
			return false, false
		}
		rel.Trust = clamp(rel.Trust-0.10, 0, 1)
		actorEng.ApplyFeedback(false)
		return false, true
	}
	compat := 0.5
	if conc != nil {
		compat = CompatScore(partnerTraits, conc.Type)
	}
	if act == ActionProbe {
		thresh := 0.12 - 0.15*(compat-0.5)
		accepted = (partnerRes.Action != ActionWithdraw) &&
			(partnerRes.Action == ActionProbe || partnerRes.Action == ActionInitiate || partnerRes.Metrics.UAct > thresh)
		if accepted {
			rel.Intimacy = clamp(rel.Intimacy+0.03, 0, 1)
			rel.Trust = clamp(rel.Trust+0.01, 0, 1)
		} else {
			rel.Intimacy = clamp(rel.Intimacy-0.01, 0, 1)
		}
	} else {
		thresh := 0.35 - 0.20*(compat-0.5)
		accepted = partnerRes.Action == ActionInitiate || partnerRes.Metrics.UAct > thresh
		if accepted {
			rel.Intimacy = clamp(rel.Intimacy+0.06, 0, 1)
			rel.Trust = clamp(rel.Trust+0.04, 0, 1)
		} else {
			rel.Trust = clamp(rel.Trust-0.05, 0, 1)
			rel.Intimacy = clamp(rel.Intimacy-0.03, 0, 1)
		}
	}
	actorEng.ApplyFeedback(accepted)
	return accepted, false
}

func (v *VillageAdapter) evolveSide(
	self, partner *AgentRuntime,
	act Action,
	conc, partnerConc *ConcreteAction,
	accepted, hardLimitHit bool,
	privacy float64,
	rel *DyadicRel,
	trustDelta float64,
) string {
	ev := UpdateEvolution(v.rng, self.Engine.Traits, &self.Engine.State, act, conc, accepted, hardLimitHit, privacy, rel.Trust)
	if ev == "TraumaRollback" {
		rel.Trust = clamp(rel.Trust-0.06, 0, 1)
	}
	partnerPerm := rel.Trust >= 0.68 && partnerConc != nil && partnerConc.Type == PrefNTR
	cEv := UpdateCoupledEvolution(v.rng, self.Engine.Traits, &self.Engine.State, act, conc, accepted, hardLimitHit, privacy, &rel.Trust, CoupledEvoSignal{
		PartnerPermission:     partnerPerm,
		PartnerConc:           partnerConc,
		PartnerGroupStage:     partner.Engine.State.GroupStage,
		PartnerTraits:         &partner.Engine.Traits,
		PartnerState:          &partner.Engine.State,
		JustEnteredRefractory: act == ActionInitiate && accepted,
		TrustDelta:            trustDelta,
	})
	if cEv != "" {
		return cEv
	}
	return ev
}

func applyExchangeSceneGate(dir *PsychDirective, nearbyCount int) {
	if dir == nil {
		return
	}
	if (dir.ConcreteID == "init_soft_exchange" || dir.ConcreteID == "init_full_exchange") && nearbyCount < 2 {
		dir.Action = ActionProbe
		dir.ConcreteID = "probe_group_talk"
		dir.ExchangeNeedsMorePeople = true
	}
}

func buildDirective(st State, res ActionResult, conc *ConcreteAction, evoEvent string) PsychDirective {
	concID := ""
	if conc != nil {
		concID = conc.ID
	}
	shame := st.ShameMode
	if shame == "" {
		shame = ShameNormal
	}
	return PsychDirective{
		Action:       res.Action,
		ConcreteID:   concID,
		BlockReason:  res.BlockReason,
		ShameMode:    shame,
		Dependence:   st.Dependence,
		EvoEvent:     evoEvent,
		StageSummary: fmt.Sprintf("Stage=S%d, NTR=S%d, Grp=S%d", st.Stage, st.NTRStage, st.GroupStage),
	}
}

// ApplyLLMOutcome 根据 LLM 实际台词与行为演绎结果，闭环微调双人信任与亲密度。
func (v *VillageAdapter) ApplyLLMOutcome(idA, idB string, outcomeA, outcomeB string) error {
	agA, okA := v.agents[idA]
	if !okA {
		return fmt.Errorf("agent not registered: %s", idA)
	}
	agB, okB := v.agents[idB]
	if !okB {
		return fmt.Errorf("agent not registered: %s", idB)
	}
	rel := v.getOrCreateRel(idA, idB)

	applyOne := func(ag *AgentRuntime, outcome string) {
		switch outcome {
		case "accepted":
			rel.Trust = clamp(rel.Trust+0.03, 0, 1)
			rel.Intimacy = clamp(rel.Intimacy+0.04, 0, 1)
		case "deflected":
			rel.Intimacy = clamp(rel.Intimacy-0.01, 0, 1)
		case "rejected":
			rel.Trust = clamp(rel.Trust-0.05, 0, 1)
			rel.Intimacy = clamp(rel.Intimacy-0.03, 0, 1)
			ag.Engine.ApplyFeedback(false)
		}
	}
	applyOne(agA, outcomeA)
	applyOne(agB, outcomeB)
	return nil
}
