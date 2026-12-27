package psychsexual

import (
	"fmt"
	"math"
	"regexp"
	"strings"
	"testing"
)

var forbiddenPromptTerms = []string{
	"CurrAlphaGap", "CurrSIS1", "CurrSIS2", "SIS1", "SIS2",
	"AFree", "UFan", "UAct", "ECtrl", "AlphaGap",
	"Cooldown", "Refractory", "Dependence", "ShameMode",
}

var rawFloatRe = regexp.MustCompile(`\b\d+\.\d+\b`)

func assertCleanPromptBlock(t *testing.T, label, block string) {
	t.Helper()
	if strings.TrimSpace(block) == "" {
		t.Fatalf("[%s] expected non-empty PromptBlock", label)
	}
	for _, term := range forbiddenPromptTerms {
		if strings.Contains(block, term) {
			t.Fatalf("[%s] PromptBlock leaked internal term %q:\n%s", label, term, block)
		}
	}
	if m := rawFloatRe.FindString(block); m != "" {
		t.Fatalf("[%s] PromptBlock leaked raw float %q:\n%s", label, m, block)
	}
}

func TestMapWorldToInputPrivacy(t *testing.T) {
	inBedroom := MapWorldToInput(WorldContext{LocationType: "bedroom", NearbyCount: 0})
	if inBedroom.Privacy != 0.95 {
		t.Fatalf("expected bedroom NearbyCount=0 privacy=0.95, got %.2f", inBedroom.Privacy)
	}
	inBedroomCrowded := MapWorldToInput(WorldContext{LocationType: "bedroom", NearbyCount: 2})
	if math.Abs(inBedroomCrowded.Privacy-0.45) > 1e-9 {
		t.Fatalf("expected bedroom NearbyCount=2 privacy=0.45, got %.6f", inBedroomCrowded.Privacy)
	}
	inStreet := MapWorldToInput(WorldContext{LocationType: "street", NearbyCount: 0})
	if inStreet.Privacy > 0.30 {
		t.Fatalf("expected street privacy<=0.30, got %.2f", inStreet.Privacy)
	}
}

func TestVillageAdapter_EndToEnd(t *testing.T) {
	va := NewVillageAdapter(2026)
	if err := va.RegisterAgent("ntr_m", "沈默", "NTRInitiatorMale"); err != nil {
		t.Fatalf("register ntr_m: %v", err)
	}
	if err := va.RegisterAgent("grp_f", "林栖", "PartnerGroupFemale"); err != nil {
		t.Fatalf("register grp_f: %v", err)
	}
	if err := va.RegisterAgent("sm_sub", "林澈", "SMCognitiveOffload"); err != nil {
		t.Fatalf("register sm_sub: %v", err)
	}
	if err := va.RegisterAgent("sm_dom", "许知遥", "SMDominantCaretaker"); err != nil {
		t.Fatalf("register sm_dom: %v", err)
	}

	va.SetRelation("ntr_m", "grp_f", 0.72, 0.65)
	va.SetRelation("sm_sub", "sm_dom", 0.78, 0.70)

	bedroomCtx := WorldContext{
		LocationType:         "bedroom",
		NearbyCount:          0,
		HasCostumeItem:       true,
		PartnerDominanceTone: 0.85,
		RomanticAtmosphere:   0.80,
	}
	barCtx := WorldContext{
		LocationType:         "bar",
		NearbyCount:          2,
		PartnerDominanceTone: 0.30,
		RomanticAtmosphere:   0.65,
	}

	for step := 1; step <= 6; step++ {
		ctx := bedroomCtx
		if step%2 == 0 {
			ctx = barCtx
		}
		dirA, dirB, err := va.TickDyad("ntr_m", "grp_f", ctx)
		if err != nil {
			t.Fatalf("TickDyad ntr_m<->grp_f step %d: %v", step, err)
		}
		assertCleanPromptBlock(t, fmt.Sprintf("ntr_m_step_%d", step), dirA.PromptBlock)
		assertCleanPromptBlock(t, fmt.Sprintf("grp_f_step_%d", step), dirB.PromptBlock)

		dirSub, dirDom, err := va.TickDyad("sm_sub", "sm_dom", ctx)
		if err != nil {
			t.Fatalf("TickDyad sm_sub<->sm_dom step %d: %v", step, err)
		}
		assertCleanPromptBlock(t, fmt.Sprintf("sm_sub_step_%d", step), dirSub.PromptBlock)
		assertCleanPromptBlock(t, fmt.Sprintf("sm_dom_step_%d", step), dirDom.PromptBlock)

		if err := va.ApplyLLMOutcome("sm_sub", "sm_dom", "accepted", "accepted"); err != nil {
			t.Fatalf("ApplyLLMOutcome: %v", err)
		}
	}
}

func TestRenderPromptBlock_CriticalEvents(t *testing.T) {
	cases := []struct {
		label   string
		agent   string
		partner string
		dir     PsychDirective
	}{
		{
			label:   "1_SubjectSnapback",
			agent:   "林澈",
			partner: "许知遥",
			dir: PsychDirective{
				Action:      ActionWithdraw,
				BlockReason: BlockCooldown,
				ShameMode:   ShameNormal,
				EvoEvent:    "SubjectSnapback",
			},
		},
		{
			label:   "2_ShameInverted",
			agent:   "林澈",
			partner: "许知遥",
			dir: PsychDirective{
				Action:     ActionInitiate,
				ConcreteID: "init_verbal_humiliation",
				ShameMode:  ShameInverted,
				Dependence: 0.72,
			},
		},
		{
			label:   "3_RealShameBreak",
			agent:   "林澈",
			partner: "许知遥",
			dir: PsychDirective{
				Action:      ActionWithdraw,
				BlockReason: BlockCooldown,
				ShameMode:   ShameBroken,
				EvoEvent:    "RealShameBreak",
			},
		},
		{
			label:   "4_CareFailureShock",
			agent:   "林澈",
			partner: "许知遥",
			dir: PsychDirective{
				Action:      ActionWithdraw,
				BlockReason: BlockCooldown,
				ShameMode:   ShameNormal,
				Dependence:  0.65,
				EvoEvent:    "CareFailureShock",
			},
		},
		{
			label:   "5_Fantasy_HighAlphaGap",
			agent:   "沈默",
			partner: "林栖",
			dir: PsychDirective{
				Action:      ActionFantasy,
				ConcreteID:  "fan_ntr_scenario",
				BlockReason: BlockAlphaGap,
				ShameMode:   ShameNormal,
			},
		},
	}

	for _, tc := range cases {
		block := RenderPromptBlock(tc.agent, tc.partner, tc.dir)
		assertCleanPromptBlock(t, tc.label, block)
		if strings.Contains(block, tc.agent) {
			t.Fatalf("[%s] expected second-person narration without third-person agent name %q:\n%s", tc.label, tc.agent, block)
		}
		if strings.Contains(block, "本能地配合") && strings.Contains(block, "抽离、冷淡") {
			t.Fatalf("[%s] conflicting compliance and withdrawal instructions in PromptBlock:\n%s", tc.label, block)
		}
		t.Logf("\n=== %s ===\n%s\n", tc.label, block)
	}
}

func TestExchangeNearbyCountDowngrade(t *testing.T) {
	// 1. NearbyCount == 0 时，init_soft_exchange 自动降级为 ActionProbe / probe_group_talk
	dirTwoOnly := PsychDirective{
		Action:     ActionInitiate,
		ConcreteID: "init_soft_exchange",
		ShameMode:  ShameNormal,
	}
	applyExchangeSceneGate(&dirTwoOnly, 0)
	if dirTwoOnly.Action != ActionProbe || dirTwoOnly.ConcreteID != "probe_group_talk" || !dirTwoOnly.ExchangeNeedsMorePeople {
		t.Fatalf("expected NearbyCount=0 to downgrade init_soft_exchange to probe_group_talk, got %+v", dirTwoOnly)
	}
	block := RenderPromptBlock("陈屿", "苏晚", dirTwoOnly)
	if !strings.Contains(block, "当前只有你们两人在场，无法实质开展交换") {
		t.Fatalf("expected 4-person guidance in PromptBlock, got:\n%s", block)
	}

	// 2. NearbyCount == 2（至少 4 人在场）时，正常放行 init_soft_exchange
	dirFourPresent := PsychDirective{
		Action:     ActionInitiate,
		ConcreteID: "init_soft_exchange",
		ShameMode:  ShameNormal,
	}
	applyExchangeSceneGate(&dirFourPresent, 2)
	if dirFourPresent.Action != ActionInitiate || dirFourPresent.ConcreteID != "init_soft_exchange" || dirFourPresent.ExchangeNeedsMorePeople {
		t.Fatalf("expected NearbyCount=2 to allow init_soft_exchange, got %+v", dirFourPresent)
	}
}
