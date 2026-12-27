package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"math/rand"
	"os"
	"sort"
	"strings"

	"psychsexual"
)

type residentSpec struct {
	ID          string
	Name        string
	Preset      psychsexual.PresetName
	Custom      *psychsexual.Traits
	PartnerID   string
	InitTrust   float64
	InitIntimacy float64
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// RuleResponder 不依赖 LLM 的规则响应判定器（未来可直接替换为 LLM 调用）。
// 返回 "accepted" | "deflected" | "rejected"。
func RuleResponder(
	self *psychsexual.AgentRuntime,
	partner *psychsexual.AgentRuntime,
	intent psychsexual.MinimalIntent,
	trust float64,
	rng *rand.Rand,
) string {
	if intent.Mode == "chat" {
		return "accepted"
	}
	if intent.Mode == "withdraw" {
		return "deflected"
	}
	if partner != nil && partner.Engine != nil && partner.Engine.State.ShameMode == psychsexual.ShameBroken {
		return "rejected"
	}
	if self != nil && self.Engine != nil && self.Engine.State.ShameMode == psychsexual.ShameBroken {
		return "rejected"
	}

	if self != nil && self.LastConc != nil && partner != nil && partner.Engine != nil {
		pSt := partner.Engine.State
		pTr := partner.Engine.Traits
		concType := self.LastConc.Type
		hardLimitActive := pTr.HardLimits[concType]
		if concType == psychsexual.PrefGroup && pSt.CurrGroupPref >= 0.30 && pSt.CurrSIS2 <= 0.45 && pTr.MinGroupSIS2 <= 0.35 {
			hardLimitActive = false
		}
		if concType == psychsexual.PrefExhibitionism && pSt.CurrExhPref >= 0.30 && pTr.MinSIS2 <= 0.35 {
			hardLimitActive = false
		}
		if hardLimitActive {
			if intent.Mode == "make_request" {
				return "rejected"
			}
			if intent.Mode == "topic_probe" {
				return "deflected"
			}
		}
	}

	partnerAFree := 0.0
	if partner != nil {
		partnerAFree = partner.LastStep.Metrics.AFree
	}
	prob := clamp(0.25+0.55*trust+0.20*partnerAFree, 0.10, 0.92)
	if rng.Float64() < prob {
		return "accepted"
	}
	return "deflected"
}

func presetTraits(name psychsexual.PresetName) psychsexual.Traits {
	for _, p := range psychsexual.BuiltinPresets() {
		if p.Name == string(name) {
			return p.Traits
		}
	}
	return psychsexual.Traits{}
}

func buildResidents() []residentSpec {
	yeQing := presetTraits("PartnerGroupFemale")
	yeQing.Preferences[psychsexual.PrefRoleplayAGP] = 0.45
	yeQing.Preferences[psychsexual.PrefGroup] = 0.15

	luChen := presetTraits("DisinhibitedSensitive")
	luChen.Preferences = map[psychsexual.PrefType]float64{
		psychsexual.PrefVanilla: 0.80,
		psychsexual.PrefGroup:   0.65,
		psychsexual.PrefSMDom:   0.55,
	}
	luChen.HardLimits = map[psychsexual.PrefType]bool{}

	zhouXun := psychsexual.Traits{
		SES:         0.75,
		SIS1:        0.45,
		SIS2:        0.40,
		MinSIS1:     0.20,
		MinSIS2:     0.20,
		Wet:         0.75,
		Gamma:       0.60,
		AlphaGap:    0.80,
		MinAlphaGap: 0.25,
		LambdaP:     0.20,
		LambdaC:     0.55,
		Tau:         0.16,
		Plasticity:  0.60,
		Preferences: map[psychsexual.PrefType]float64{
			psychsexual.PrefVoyeurism: 0.85,
			psychsexual.PrefFetish:    0.80,
			psychsexual.PrefVanilla:   0.45,
		},
		HardLimits: map[psychsexual.PrefType]bool{
			psychsexual.PrefGroup: true,
			psychsexual.PrefNTR:   true,
		},
	}

	return []residentSpec{
		{ID: "npc_01", Name: "林澈", Preset: "SMCognitiveOffload", PartnerID: "npc_02", InitTrust: 0.65, InitIntimacy: 0.55},
		{ID: "npc_02", Name: "许知遥", Preset: "SMDominantCaretaker", PartnerID: "npc_01", InitTrust: 0.65, InitIntimacy: 0.55},
		{ID: "npc_03", Name: "陈屿", Preset: "NTRInitiatorMale", PartnerID: "npc_04", InitTrust: 0.70, InitIntimacy: 0.65},
		{ID: "npc_04", Name: "苏晚", Preset: "PartnerGroupFemale", PartnerID: "npc_03", InitTrust: 0.70, InitIntimacy: 0.65},
		{ID: "npc_05", Name: "顾言", Preset: "AGPProjectionMale", PartnerID: "npc_07", InitTrust: 0.70, InitIntimacy: 0.60},
		{ID: "npc_06", Name: "陆沉", Preset: "DisinhibitedSensitive", Custom: &luChen},
		{ID: "npc_07", Name: "叶清", Preset: "PartnerGroupFemale", Custom: &yeQing, PartnerID: "npc_05", InitTrust: 0.70, InitIntimacy: 0.60},
		{ID: "npc_08", Name: "江野", Preset: "HighArousalTransfer"},
		{ID: "npc_09", Name: "周寻", Preset: "Custom", Custom: &zhouXun},
		{ID: "npc_10", Name: "沈默", Preset: "PureFantasyHighInhibition"},
		{ID: "npc_11", Name: "温宁", Preset: "Balanced", PartnerID: "npc_12", InitTrust: 0.60, InitIntimacy: 0.50},
		{ID: "npc_12", Name: "程朗", Preset: "Balanced", PartnerID: "npc_11", InitTrust: 0.60, InitIntimacy: 0.50},
	}
}

func mapLocationType(loc string) string {
	switch loc {
	case "bedroom_1", "bedroom_2":
		return "bedroom"
	case "private_room":
		return "private_room"
	case "bar", "cafe":
		return "bar"
	default:
		return "street"
	}
}

func formatIntentTag(intent psychsexual.MinimalIntent) string {
	if intent.Request != "" {
		return fmt.Sprintf("%s: %s", intent.Mode, intent.Request)
	}
	return fmt.Sprintf("%s: %s", intent.Mode, intent.Topic)
}

func main() {
	steps := flag.Int("steps", 300, "simulation steps")
	seed := flag.Int64("seed", 2026, "random seed")
	outCSV := flag.String("out", "village_rel_matrix.csv", "output 12x12 trust/intimacy matrix CSV")
	flag.Parse()

	rng := rand.New(rand.NewSource(*seed))
	adapter := psychsexual.NewVillageAdapter(*seed)
	residents := buildResidents()
	nameByID := make(map[string]string, len(residents))
	initPairs := make(map[string]bool)

	for _, r := range residents {
		nameByID[r.ID] = r.Name
		if r.Custom != nil {
			adapter.RegisterAgentWithTraits(r.ID, r.Name, r.Preset, *r.Custom)
		} else if err := adapter.RegisterAgent(r.ID, r.Name, r.Preset); err != nil {
			fmt.Fprintf(os.Stderr, "register %s failed: %v\n", r.ID, err)
			os.Exit(1)
		}
	}

	for i := 0; i < len(residents); i++ {
		for j := i + 1; j < len(residents); j++ {
			a, b := residents[i], residents[j]
			if a.PartnerID == b.ID {
				adapter.SetRelation(a.ID, b.ID, a.InitTrust, a.InitIntimacy)
				k := a.ID + "<->" + b.ID
				if a.ID > b.ID {
					k = b.ID + "<->" + a.ID
				}
				initPairs[k] = true
			} else {
				adapter.SetRelation(a.ID, b.ID, 0.40, 0.15)
			}
		}
	}

	var logLines []string
	eventCounts := make(map[string]int)
	invertedAchieved := make(map[string]bool)
	exchangeTriggers := 0

	locations := []string{"bedroom_1", "bedroom_2", "private_room", "bar", "cafe", "street"}

	for step := 1; step <= *steps; step++ {
		locOcc := make(map[string][]string, len(locations))
		assigned := make(map[string]bool, len(residents))

		// High-intimacy pairs preferentially enter bedroom or private_room together
		pairIdx := 0
		for _, r := range residents {
			if assigned[r.ID] || r.PartnerID == "" || assigned[r.PartnerID] {
				continue
			}
			_, intim := adapter.GetRelation(r.ID, r.PartnerID)
			if intim >= 0.45 && rng.Float64() < 0.72 {
				loc := "private_room"
				if rng.Float64() < 0.48 {
					if pairIdx%2 == 0 {
						loc = "bedroom_1"
					} else {
						loc = "bedroom_2"
					}
				}
				pairIdx++
				locOcc[loc] = append(locOcc[loc], r.ID, r.PartnerID)
				assigned[r.ID] = true
				assigned[r.PartnerID] = true
			}
		}

		// Remaining residents & single catalysts mingle in bar/cafe/street (or private_room)
		publicPool := []string{"bar", "cafe", "street", "private_room"}
		for _, r := range residents {
			if assigned[r.ID] {
				continue
			}
			loc := publicPool[rng.Intn(len(publicPool))]
			locOcc[loc] = append(locOcc[loc], r.ID)
			assigned[r.ID] = true
		}

		for _, loc := range locations {
			occ := locOcc[loc]
			if len(occ) < 2 {
				continue
			}
			rng.Shuffle(len(occ), func(i, j int) { occ[i], occ[j] = occ[j], occ[i] })
			nearby := len(occ) - 2
			locType := mapLocationType(loc)

			for i := 0; i+1 < len(occ); i += 2 {
				idA, idB := occ[i], occ[i+1]
				trust, intim := adapter.GetRelation(idA, idB)
				ctx := psychsexual.WorldContext{
					LocationType:         locType,
					NearbyCount:          nearby,
					HasCostumeItem:       locType == "bedroom" && rng.Float64() < 0.35,
					HasFetishItem:        locType == "bedroom" && rng.Float64() < 0.30,
					PartnerDominanceTone: clamp(0.30+0.50*intim+rng.Float64()*0.20, 0, 1),
					RomanticAtmosphere:   clamp(0.25+0.55*intim+rng.Float64()*0.20, 0, 1),
				}

				dirA, dirB, err := adapter.TickDyad(idA, idB, ctx)
				if err != nil {
					continue
				}
				agA, _ := adapter.GetAgent(idA)
				agB, _ := adapter.GetAgent(idB)

				outA := RuleResponder(agA, agB, dirA.Intent, trust, rng)
				if dirA.EvoEvent == "TraumaRollback" || dirA.EvoEvent == "SubjectSnapback" {
					outA = "rejected"
				}
				outB := RuleResponder(agB, agA, dirB.Intent, trust, rng)
				if dirB.EvoEvent == "TraumaRollback" || dirB.EvoEvent == "SubjectSnapback" {
					outB = "rejected"
				}
				_ = adapter.ApplyLLMOutcome(idA, idB, outA, outB)
				newTrust, _ := adapter.GetRelation(idA, idB)

				recordSide := func(actorID, targetID string, d psychsexual.PsychDirective, outcome string) {
					if d.EvoEvent != "" {
						eventCounts[d.EvoEvent]++
					}
					isInvertedFirst := d.ShameMode == psychsexual.ShameInverted && !invertedAchieved[actorID]
					if isInvertedFirst {
						invertedAchieved[actorID] = true
						eventCounts["ShameInverted_First"]++
					}
					isExchange := nearby >= 2 && (d.ConcreteID == "init_soft_exchange" || d.ConcreteID == "init_full_exchange")
					if isExchange {
						exchangeTriggers++
						eventCounts["ExchangeTriggered_4P"]++
					}
					if d.EvoEvent != "" || isInvertedFirst || isExchange {
						tag := formatIntentTag(d.Intent)
						extra := ""
						if d.EvoEvent != "" {
							extra += " {" + d.EvoEvent + "}"
						}
						if isInvertedFirst {
							extra += " {ShameInverted}"
						}
						if isExchange {
							extra += " {" + d.ConcreteID + "}"
						}
						line := fmt.Sprintf("[Step %03d | %s | %d人] %s -> %s [%s] => %s (Trust=%.2f)%s",
							step, loc, len(occ), nameByID[actorID], nameByID[targetID], tag, outcome, newTrust, extra)
						logLines = append(logLines, line)
					}
				}
				recordSide(idA, idB, dirA, outA)
				recordSide(idB, idA, dirB, outB)
			}
		}
	}

	if err := os.WriteFile("village_events.log", []byte(strings.Join(logLines, "\n")+"\n"), 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "write village_events.log failed: %v\n", err)
	}

	// Write 12x12 Trust & Intimacy CSV matrix
	f, err := os.Create(*outCSV)
	if err != nil {
		fmt.Fprintf(os.Stderr, "create %s failed: %v\n", *outCSV, err)
		os.Exit(1)
	}
	w := csv.NewWriter(f)
	header := []string{"agent_id", "name", "metric"}
	for _, r := range residents {
		header = append(header, r.ID+"("+r.Name+")")
	}
	_ = w.Write(header)
	for _, metric := range []string{"trust", "intimacy"} {
		for _, a := range residents {
			row := []string{a.ID, a.Name, metric}
			for _, b := range residents {
				if a.ID == b.ID {
					row = append(row, "-")
					continue
				}
				tr, in := adapter.GetRelation(a.ID, b.ID)
				if metric == "trust" {
					row = append(row, fmt.Sprintf("%.3f", tr))
				} else {
					row = append(row, fmt.Sprintf("%.3f", in))
				}
			}
			_ = w.Write(row)
		}
	}
	w.Flush()
	_ = f.Close()

	// Terminal output: sample critical events + summary counts + Top 10 pairs
	fmt.Printf("=== 12人小镇自由社交仿真完成 (steps=%d, seed=%d) ===\n", *steps, *seed)
	fmt.Printf("关键事件战报总计 %d 条（已写入 village_events.log），节选前 12 条：\n", len(logLines))
	for i := 0; i < len(logLines) && i < 12; i++ {
		fmt.Println(" ", logLines[i])
	}

	fmt.Println("\n=== 关键演化事件统计 ===")
	evKeys := make([]string, 0, len(eventCounts))
	for k := range eventCounts {
		evKeys = append(evKeys, k)
	}
	sort.Strings(evKeys)
	if len(evKeys) == 0 {
		fmt.Println("  (无关键事件触发)")
	}
	for _, k := range evKeys {
		fmt.Printf("  %-22s: %d\n", k, eventCounts[k])
	}

	type pairStat struct {
		idA, idB string
		trust    float64
		intimacy float64
		isInit   bool
	}
	var allPairs []pairStat
	for i := 0; i < len(residents); i++ {
		for j := i + 1; j < len(residents); j++ {
			a, b := residents[i], residents[j]
			tr, in := adapter.GetRelation(a.ID, b.ID)
			k := a.ID + "<->" + b.ID
			allPairs = append(allPairs, pairStat{a.ID, b.ID, tr, in, initPairs[k]})
		}
	}
	sort.Slice(allPairs, func(i, j int) bool {
		if allPairs[i].intimacy != allPairs[j].intimacy {
			return allPairs[i].intimacy > allPairs[j].intimacy
		}
		return allPairs[i].trust > allPairs[j].trust
	})

	fmt.Println("\n=== Top 10 终态最高亲密关系对 ===")
	for i := 0; i < 10 && i < len(allPairs); i++ {
		p := allPairs[i]
		tag := "[新结合]"
		if p.isInit {
			tag = "[初始伴侣]"
		}
		fmt.Printf("  #%02d %s %s <-> %s | Intimacy=%.3f Trust=%.3f\n",
			i+1, tag, nameByID[p.idA], nameByID[p.idB], p.intimacy, p.trust)
	}
	fmt.Printf("\n已导出 12x12 关系矩阵: %s\n", *outCSV)
}
