package psychsexual

// MinimalIntent 为不依赖 LLM 的极简行为语义映射结构。
type MinimalIntent struct {
	Mode    string `json:"mode"`              // "chat" | "topic_probe" | "make_request" | "withdraw"
	Topic   string `json:"topic"`             // 交谈话题标签
	Request string `json:"request,omitempty"` // 具体请求标签（无则为空）
	Tone    string `json:"tone"`              // 语气标签
}

// BuildMinimalIntent 将引擎产出的 PsychDirective 映射为最小可执行意图。
func BuildMinimalIntent(dir PsychDirective) MinimalIntent {
	switch dir.EvoEvent {
	case "CareFailureShock":
		return MinimalIntent{
			Mode:  "withdraw",
			Topic: "沉默拉远",
			Tone:  "委屈沉默",
		}
	case "RealShameBreak", "TraumaRollback":
		return MinimalIntent{
			Mode:  "withdraw",
			Topic: "回避转移",
			Tone:  "突然冷淡回避",
		}
	case "NTRBacklash", "SubjectSnapback":
		return MinimalIntent{
			Mode:  "withdraw",
			Topic: "抽离降温",
			Tone:  "突然冷淡回避",
		}
	}

	if dir.Action == ActionWithdraw {
		return MinimalIntent{
			Mode:  "withdraw",
			Topic: "拉开距离",
			Tone:  "突然冷淡回避",
		}
	}

	switch dir.Action {
	case ActionIgnore:
		return MinimalIntent{
			Mode:  "chat",
			Topic: "日常寒暄",
			Tone:  "克制日常",
		}
	case ActionFantasy:
		return MinimalIntent{
			Mode:  "chat",
			Topic: "日常寒暄",
			Tone:  "表面日常/偶有走神",
		}
	case ActionProbe:
		topic := "试探性话题交流"
		switch dir.ConcreteID {
		case "probe_taboo_talk":
			topic = "假设性开放边界探讨"
		case "probe_group_talk":
			topic = "试探多人小聚共识"
		case "probe_ask_for_lead":
			topic = "表达决策疲劳/试探对方主导"
		case "init_covert_voyeur":
			topic = "留意周围人群与隐秘氛围"
		}
		return MinimalIntent{
			Mode:  "topic_probe",
			Topic: topic,
			Tone:  "试探暧昧",
		}
	case ActionInitiate:
		req := "发出亲密互动邀约"
		tone := "期待试探"
		switch dir.ConcreteID {
		case "init_power_exchange":
			req = "请对方替自己做决定"
			tone = "顺从期待"
		case "init_safe_roleplay":
			req = "请求换特定风格穿搭/人设"
			tone = "试探期待"
		case "init_soft_exchange", "init_full_exchange":
			req = "请求开展四人交换互动"
			tone = "试探暧昧"
		case "init_real_ntr":
			req = "试探推进现实越界体验"
			tone = "试探暧昧"
		case "init_threesome":
			req = "请求开展三人亲密互动"
			tone = "试探暧昧"
		case "init_proxy_group":
			req = "请求以投射人设开展多人互动"
			tone = "试探期待"
		case "init_verbal_humiliation", "init_public_humiliation":
			req = "试探带有压迫感与轻度羞辱的互动"
			tone = "顺从期待"
		case "init_fetish_ritual":
			req = "请求配合特定恋物仪式互动"
			tone = "期待试探"
		case "init_covert_task", "init_public_display":
			req = "请求配合半公开/公开小任务"
			tone = "试探期待"
		}
		return MinimalIntent{
			Mode:    "make_request",
			Topic:   "亲密请求",
			Request: req,
			Tone:    tone,
		}
	default:
		return MinimalIntent{
			Mode:  "chat",
			Topic: "日常寒暄",
			Tone:  "克制日常",
		}
	}
}
