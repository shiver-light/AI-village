package template

import "between-mountains/engine/internal/config"

// BuiltInTemplates returns the 4 read-only built-in runnable world templates.
func BuiltInTemplates() []WorldTemplate {
	return []WorldTemplate{
		villageTemplate(),
		islandTemplate(),
		colivingTemplate(),
		psychLabTemplate(),
	}
}

func villageTemplate() WorldTemplate {
	locs := []LocationSpec{
		{ID: "square", Name: "村口广场", Type: "social", Capacity: 24, Privacy: 0.15, Accessible: true, AllowedActivities: []string{"socialize", "rest", "gather"}},
		{ID: "tea_house", Name: "山间茶馆", Type: "social", Capacity: 12, Privacy: 0.30, Accessible: true, AllowedActivities: []string{"socialize", "work", "eat"}},
		{ID: "market", Name: "村落集市", Type: "work", Capacity: 16, Privacy: 0.15, Accessible: true, AllowedActivities: []string{"work", "socialize", "shop"}},
		{ID: "library", Name: "村头书屋", Type: "work", Capacity: 8, Privacy: 0.55, Accessible: true, AllowedActivities: []string{"read", "work", "talk"}},
		{ID: "farm_east_1", Name: "东坡农田", Type: "work", Capacity: 10, Privacy: 0.25, Accessible: true, AllowedActivities: []string{"work", "farm"}},
	}
	for i := 1; i <= 12; i++ {
		locs = append(locs, LocationSpec{
			ID:                homeID(i),
			Name:              "居民住宅",
			Type:              "residential",
			Capacity:          2,
			Privacy:           0.90,
			Accessible:        true,
			AllowedActivities: []string{"sleep", "rest", "eat", "private_visit"},
		})
	}
	return WorldTemplate{
		SchemaVersion: TemplateSchemaVersion,
		Metadata: Metadata{
			ID:          "village",
			Name:        "Village 山间村落",
			Description: "12 名成年居民在安静山间村落中自主作息、劳作与建立社会关系的默认生态模板。",
			Version:     1,
			BuiltIn:     true,
		},
		Population: PopulationConfig{
			Count:               12,
			MinAge:              21,
			MaxAge:              45,
			OccupationPool:      []string{"木匠", "茶馆老板", "农夫", "采药人", "画师", "铁匠", "教师", "酿酒师"},
			PersonalityMode:     "diverse",
			GenerationMode:      "hybrid",
			MinCapacityPerHouse: 1,
		},
		Environment: EnvironmentConfig{
			MapID:     "mountain_village_64x64",
			MapFile:   "configs/map.json",
			Enclosure: "open",
			Locations: locs,
		},
		ScenarioRules: ScenarioRules{
			DailyScheduleMode: "standard",
			GroupTasks:        []string{"集市修缮", "茶馆共聚"},
			RandomTaskPool:    []string{"采茶", "耕作", "木工", "整理书屋"},
			AllowCooperation:  true,
			AllowCompetition:  true,
			FreeGrouping:      true,
			ResourceLimits:    "abundant",
			EndCondition:      "none",
			MaxDays:           0,
		},
		Motivation: MotivationTemplateConfig{
			Preset:                  "village_default",
			PsychSexualMode:         "active",
			PsychSexualActiveWeight: 0.35,
		},
		Psychology: PsychologyTemplateConfig{
			DualControlEnabled: true, AttractionEnabled: true, MetacognitionEnabled: true,
			CourtshipEnabled: true, IntimacyEnabled: true, ConsentEnabled: true,
		},
		Runtime: RuntimeTemplateConfig{
			DefaultDays: 0, TimeScale: 60, StepSeconds: 10.0, DisableLLM: true,
		},
		InitialState: InitialStateConfig{
			RelationshipMode: "partial_acquaintance", MemoryMode: "empty", ResourceDistribution: "balanced",
		},
	}
}

func islandTemplate() WorldTemplate {
	locs := []LocationSpec{
		{ID: "square", Name: "海滩营地广场", Type: "social", Capacity: 24, Privacy: 0.10, Accessible: true, AllowedActivities: []string{"socialize", "challenge", "gather"}},
		{ID: "tea_house", Name: "篝火长桌", Type: "social", Capacity: 14, Privacy: 0.20, Accessible: true, AllowedActivities: []string{"eat", "talk", "gather"}},
		{ID: "market", Name: "补给驿站", Type: "work", Capacity: 12, Privacy: 0.20, Accessible: true, AllowedActivities: []string{"gather_supplies", "work"}},
		{ID: "riverside_rest", Name: "礁石海岸", Type: "private", Capacity: 4, Privacy: 0.70, Accessible: true, AllowedActivities: []string{"talk", "walk", "rest"}},
	}
	for i := 1; i <= 12; i++ {
		locs = append(locs, LocationSpec{
			ID: homeID(i), Name: "海岛木屋", Type: "residential", Capacity: 2, Privacy: 0.85, Accessible: true,
			AllowedActivities: []string{"sleep", "rest", "private_talk"},
		})
	}
	return WorldTemplate{
		SchemaVersion: TemplateSchemaVersion,
		Metadata: Metadata{
			ID:          "island",
			Name:        "Island 海岛真人秀",
			Description: "12 名互不相识的成年嘉宾在封闭海岛环境中开展 30 天生存协作与自由社交演化。",
			Version:     1,
			BuiltIn:     true,
		},
		Population: PopulationConfig{
			Count:           12,
			MinAge:          22,
			MaxAge:          36,
			OccupationPool:  []string{"摄影师", "潜水教练", "设计师", "记者", "音乐人", "厨师"},
			PersonalityMode: "high_extraversion",
			GenerationMode:  "random",
		},
		Environment: EnvironmentConfig{
			MapID:     "island_camp_64x64",
			MapFile:   "configs/map.json",
			Enclosure: "closed",
			Locations: locs,
		},
		ScenarioRules: ScenarioRules{
			DailyScheduleMode: "flexible",
			GroupTasks:        []string{"海滩搭棚", "篝火晚餐"},
			RandomTaskPool:    []string{"采集淡水", "海边寻物", "双人散步"},
			AllowCooperation:  true,
			AllowCompetition:  true,
			FreeGrouping:      true,
			ResourceLimits:    "moderate",
			EndCondition:      "fixed_days",
			MaxDays:           30,
		},
		Motivation: MotivationTemplateConfig{
			Preset:                  "island_social",
			PsychSexualMode:         "active",
			PsychSexualActiveWeight: 0.45,
			Modules: map[string]config.MotivationModuleEntry{
				"work":        {Mode: "shadow", Weight: 0.4},
				"social":      {Mode: "active", Weight: 1.25},
				"romantic":    {Mode: "active", Weight: 1.20},
				"psychsexual": {Mode: "active", Weight: 0.45},
			},
		},
		Psychology: PsychologyTemplateConfig{
			DualControlEnabled: true, AttractionEnabled: true, MetacognitionEnabled: true,
			CourtshipEnabled: true, IntimacyEnabled: true, ConsentEnabled: true,
		},
		Runtime: RuntimeTemplateConfig{
			DefaultDays: 30, TimeScale: 60, StepSeconds: 10.0, DisableLLM: true,
		},
		InitialState: InitialStateConfig{
			RelationshipMode: "strangers", MemoryMode: "empty", ResourceDistribution: "balanced",
		},
	}
}

func colivingTemplate() WorldTemplate {
	locs := []LocationSpec{
		{ID: "tea_house", Name: "共享客厅", Type: "social", Capacity: 8, Privacy: 0.35, Accessible: true, AllowedActivities: []string{"socialize", "rest", "eat"}},
		{ID: "market", Name: "开放式厨房", Type: "social", Capacity: 6, Privacy: 0.30, Accessible: true, AllowedActivities: []string{"cook", "eat", "talk"}},
		{ID: "library", Name: "公共书房", Type: "work", Capacity: 4, Privacy: 0.60, Accessible: true, AllowedActivities: []string{"work", "read"}},
	}
	for i := 1; i <= 6; i++ {
		locs = append(locs, LocationSpec{
			ID: homeID(i), Name: "独立卧室", Type: "residential", Capacity: 2, Privacy: 0.95, Accessible: true,
			AllowedActivities: []string{"sleep", "rest", "private_visit"},
		})
	}
	return WorldTemplate{
		SchemaVersion: TemplateSchemaVersion,
		Metadata: Metadata{
			ID:          "coliving",
			Name:        "Co-living 合租公寓",
			Description: "6 名都市成年室友在合租公寓中共同生活 90 天，高频率日常擦肩与室友关系演化。",
			Version:     1,
			BuiltIn:     true,
		},
		Population: PopulationConfig{
			Count:           6,
			MinAge:          22,
			MaxAge:          34,
			OccupationPool:  []string{"程序员", "插画师", "编辑", "咖啡师", "研究生", "产品经理"},
			PersonalityMode: "diverse",
			GenerationMode:  "random",
		},
		Environment: EnvironmentConfig{
			MapID:     "coliving_apartment_64x64",
			MapFile:   "configs/map.json",
			Enclosure: "closed",
			Locations: locs,
		},
		ScenarioRules: ScenarioRules{
			DailyScheduleMode: "standard",
			GroupTasks:        []string{"周末大扫除", "合租聚餐"},
			RandomTaskPool:    []string{"做饭", "客厅闲聊", "书房工作"},
			AllowCooperation:  true,
			AllowCompetition:  false,
			FreeGrouping:      true,
			ResourceLimits:    "abundant",
			EndCondition:      "fixed_days",
			MaxDays:           90,
		},
		Motivation: MotivationTemplateConfig{
			Preset:                  "coliving_balanced",
			PsychSexualMode:         "active",
			PsychSexualActiveWeight: 0.35,
			Modules: map[string]config.MotivationModuleEntry{
				"work":        {Mode: "active", Weight: 0.9},
				"social":      {Mode: "active", Weight: 1.15},
				"psychsexual": {Mode: "active", Weight: 0.35},
			},
		},
		Psychology: PsychologyTemplateConfig{
			DualControlEnabled: true, AttractionEnabled: true, MetacognitionEnabled: true,
			CourtshipEnabled: true, IntimacyEnabled: true, ConsentEnabled: true,
		},
		Runtime: RuntimeTemplateConfig{
			DefaultDays: 90, TimeScale: 60, StepSeconds: 10.0, DisableLLM: true,
		},
		InitialState: InitialStateConfig{
			RelationshipMode: "strangers", MemoryMode: "empty", ResourceDistribution: "balanced",
		},
	}
}

func psychLabTemplate() WorldTemplate {
	locs := []LocationSpec{
		{ID: "tea_house", Name: "实验会谈室", Type: "social", Capacity: 4, Privacy: 0.65, Accessible: true, AllowedActivities: []string{"talk", "socialize"}},
		{ID: "house_01", Name: "一号观察室", Type: "residential", Capacity: 2, Privacy: 0.95, Accessible: true, AllowedActivities: []string{"sleep", "rest", "private_visit"}},
		{ID: "house_02", Name: "二号观察室", Type: "residential", Capacity: 2, Privacy: 0.95, Accessible: true, AllowedActivities: []string{"sleep", "rest", "private_visit"}},
	}
	return WorldTemplate{
		SchemaVersion: TemplateSchemaVersion,
		Metadata: Metadata{
			ID:          "psych_lab",
			Name:        "Psychology Lab 心理实验室",
			Description: "双人受控心理实验环境（30 天），屏蔽繁重劳作干扰，聚焦亲密、依恋与 Psychsexual 动态演化。",
			Version:     1,
			BuiltIn:     true,
		},
		Population: PopulationConfig{
			Count:           2,
			MinAge:          24,
			MaxAge:          32,
			OccupationPool:  []string{"实验参与者"},
			PersonalityMode: "diverse",
			GenerationMode:  "hybrid",
		},
		Environment: EnvironmentConfig{
			MapID:     "psych_lab_64x64",
			MapFile:   "configs/map.json",
			Enclosure: "closed",
			Locations: locs,
		},
		ScenarioRules: ScenarioRules{
			DailyScheduleMode: "lab",
			AllowCooperation:  true,
			AllowCompetition:  false,
			FreeGrouping:      false,
			ResourceLimits:    "abundant",
			EndCondition:      "fixed_days",
			MaxDays:           30,
		},
		Motivation: MotivationTemplateConfig{
			Preset:                  "psych_lab_dyadic",
			PsychSexualMode:         "active",
			PsychSexualActiveWeight: 0.50,
			Modules: map[string]config.MotivationModuleEntry{
				"work":        {Mode: "off", Weight: 0.0},
				"social":      {Mode: "active", Weight: 1.2},
				"romantic":    {Mode: "active", Weight: 1.2},
				"psychsexual": {Mode: "active", Weight: 0.50},
			},
		},
		Psychology: PsychologyTemplateConfig{
			DualControlEnabled: true, AttractionEnabled: true, MetacognitionEnabled: true,
			CourtshipEnabled: true, IntimacyEnabled: true, ConsentEnabled: true,
		},
		Runtime: RuntimeTemplateConfig{
			DefaultDays: 30, TimeScale: 60, StepSeconds: 10.0, DisableLLM: true,
		},
		InitialState: InitialStateConfig{
			RelationshipMode: "strangers", MemoryMode: "empty", ResourceDistribution: "balanced",
		},
	}
}

func homeID(i int) string {
	if i < 10 {
		return "house_0" + string(rune('0'+i))
	}
	return "house_" + string(rune('0'+i/10)) + string(rune('0'+i%10))
}
