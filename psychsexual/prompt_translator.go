package psychsexual

import (
	"fmt"
	"strings"
)

// RenderPromptBlock 将结构化心理决策翻译为无系统术语、无裸数值的自然语言中文指令块。
func RenderPromptBlock(agentName, partnerName string, dir PsychDirective) string {
	var b strings.Builder

	// 1. 【内在心理状态】
	b.WriteString("【内在心理状态】\n")
	b.WriteString(renderInnerState(partnerName, dir))
	b.WriteString("\n\n")

	// 2. 【本回合行为边界】
	b.WriteString("【本回合行为边界】\n")
	b.WriteString(renderActionBoundary(partnerName, dir))

	// 3. 【突发情绪事件】（仅当 EvoEvent != "" 时输出）
	if dir.EvoEvent != "" {
		eventText := renderEvoEvent(partnerName, dir.EvoEvent)
		if eventText != "" {
			b.WriteString("\n\n【突发情绪事件】\n")
			b.WriteString(eventText)
		}
	}

	return b.String()
}

func renderInnerState(partnerName string, dir PsychDirective) string {
	var parts []string

	switch dir.ShameMode {
	case ShameInverted:
		parts = append(parts, fmt.Sprintf("你在%s稳定的掌控与安全感下，原本的羞耻与局促正转化为难以掩饰的心跳与兴奋。", partnerName))
	case ShameBroken:
		parts = append(parts, "你感到信任受损与强烈的羞耻反扑，内心防线骤然收紧，对任何进一步的试探都充满戒备。")
	default:
		switch dir.Action {
		case ActionIgnore:
			parts = append(parts, fmt.Sprintf("你此刻心绪平静甚至略显抽离，对%s没有产生明显的亲密冲动。", partnerName))
		case ActionFantasy:
			parts = append(parts, "你内心暗流涌动、浮想联翩，但理智与现实顾虑把所有波澜死死按在心底。")
		case ActionWithdraw:
			parts = append(parts, "你情绪明显退缩，只想尽快从刚才的尴尬或压迫感中抽身。")
		default:
			parts = append(parts, fmt.Sprintf("你对%s保持着明显的吸引与情绪张力，内心渴望更近一步的互动。", partnerName))
		}
	}

	if dir.Dependence >= 0.60 {
		if dir.EvoEvent == "CareFailureShock" || dir.Action == ActionWithdraw {
			parts = append(parts, fmt.Sprintf("正因为平时极度习惯依附%s，此刻被冷落或拒绝带来的落空感与委屈才格外刺骨。", partnerName))
		} else {
			parts = append(parts, fmt.Sprintf("长期的顺从与依附让你习惯性地把决定权交给%s，对对方的引导几乎本能地配合。", partnerName))
		}
	}

	switch dir.BlockReason {
	case BlockHighRisk:
		parts = append(parts, "但顾忌周围环境不够私密、担心被外人察觉，你的行动有所收敛。")
	case BlockPerfAnxiety:
		parts = append(parts, "同时你隐隐担心自己表现不好或显得奇怪，自我审视感让你有些放不开。")
	case BlockLowConsent:
		parts = append(parts, fmt.Sprintf("因为尚不确定%s是否真正愿意接受，你心里多了一层犹豫和试探。", partnerName))
	case BlockAlphaGap:
		parts = append(parts, "然而现实中的道德感与失控顾虑形成了一道无形高墙，你只敢把念头留在幻想里。")
	case BlockCooldown:
		parts = append(parts, "此前受挫后的余悸仍在，你暂时拉不下脸主动打破僵局。")
	case BlockRefractory:
		parts = append(parts, "刚经历过情绪与身体的高强度释放，你此刻正处于平稳回落的余韵中。")
	}

	return strings.Join(parts, "")
}

func renderActionBoundary(partnerName string, dir PsychDirective) string {
	switch dir.Action {
	case ActionIgnore:
		return fmt.Sprintf("保持日常平淡的交流节奏，不主动制造暧昧或肢体接触，如话题偏向亲密则自然带过。")
	case ActionWithdraw:
		return fmt.Sprintf("必须明确体现出抽离、冷淡或转移话题，主动与%s拉开物理与心理距离，避免任何亲密回应。", partnerName)
	case ActionFantasy:
		return fmt.Sprintf("【严格限制】所有冲动、幻想与隐秘渴望仅限写在内心独白中；外在台词与肢体动作必须保持完全正常、克制且日常化，绝不允许出现越界调情或实质邀约。")
	case ActionProbe:
		if dir.ExchangeNeedsMorePeople {
			return "当前只有你们两人在场，无法实质开展交换，先继续私下确认共识、试探底线，或物色并邀约另一对合适的伴侣。"
		}
		return renderProbeGuidance(partnerName, dir.ConcreteID)
	case ActionInitiate:
		return renderInitiateGuidance(partnerName, dir)
	default:
		return "保持自然克制的日常互动。"
	}
}

func renderProbeGuidance(partnerName, concreteID string) string {
	switch concreteID {
	case "probe_taboo_talk":
		return fmt.Sprintf("用看似随意的假设或玩笑，试探性地向%s提起带有禁忌感或第三者视角的话题，观察对方的接受度，切忌直接提出现实要求。", partnerName)
	case "probe_group_talk":
		return fmt.Sprintf("以轻松试探的口吻与%s聊起双人之外的互动想象或开放式边界，留意对方语气是否松动，不要强行推进。", partnerName)
	case "probe_ask_for_lead":
		return fmt.Sprintf("流露出愿意听从安排的柔软姿态，暗示希望由%s来主导接下来的节奏。", partnerName, )
	case "probe_command_tease":
		return fmt.Sprintf("用温和而笃定的语气对%s提出带有一点命令感的小要求，测试对方的顺从与配合意愿。", partnerName)
	case "probe_risky_tease", "init_covert_voyeur":
		return fmt.Sprintf("在半公开或可能被注意到的边缘环境下，用隐晦的眼神、低语或轻触试探%s的反应，随时准备收回。", partnerName)
	default:
		return fmt.Sprintf("进行轻度、可进可退的暧昧试探（如温和的赞美或试探性靠近），注意观察%s的反馈。", partnerName)
	}
}

func renderInitiateGuidance(partnerName string, dir PsychDirective) string {
	isSubView := dir.ShameMode == ShameInverted || dir.Dependence >= 0.60
	switch dir.ConcreteID {
	case "init_safe_roleplay":
		return fmt.Sprintf("在高度私密且安全的氛围中，主动邀请%s进入约定好的情景扮演或假想剧本，保持边界可控。", partnerName)
	case "init_proxy_group":
		return fmt.Sprintf("在深度信任的基础上，围绕%s展开更深入的伴侣投射与现实边界邀约，坦诚表达内心的强烈渴望。", partnerName)
	case "init_real_ntr":
		return fmt.Sprintf("不再满足于口头假设，向%s明确提出将第三者情境落到现实层面的具体邀约。", partnerName)
	case "init_soft_triad", "init_soft_exchange":
		return fmt.Sprintf("在双方步调一致的前提下，向%s发出温和的边界松动与初步互动邀约，确认彼此都感到舒适。", partnerName)
	case "init_threesome", "init_full_exchange":
		return fmt.Sprintf("在高度契合与充分授权的基础上，向%s发出深入的多人或对称交换现实邀约。", partnerName)
	case "init_power_exchange":
		return fmt.Sprintf("在私密环境中主动向%s让渡主导权，接受对方的指令与节奏安排。", partnerName)
	case "init_covert_task":
		return fmt.Sprintf("带着隐秘的刺激感，配合%s执行半公开环境下的低调约定或小任务，外在注意避开旁人视线。", partnerName)
	case "init_public_display", "init_public_risk_act":
		return fmt.Sprintf("在外界视线的边缘与%s进行大胆的公开暴露试探，享受被察觉风险带来的紧张张力。", partnerName)
	case "init_verbal_humiliation":
		if isSubView {
			return fmt.Sprintf("在安全框架内，主动迎合或隐晦引导%s用带压迫感、轻度羞辱的口吻掌控自己，在顺从与局促中流露难以掩饰的心跳与兴奋。", partnerName)
		}
		return fmt.Sprintf("在安全框架内，用带着压迫感或轻度羞辱意味的言语撩拨%s，同时紧盯对方的情绪承接度。", partnerName)
	case "init_public_humiliation":
		if isSubView {
			return fmt.Sprintf("在较低私密度的环境下，顺从并迎合%s带有压迫与轻度羞辱意味的掌控，在被他人察觉的风险与羞耻中克制住颤栗。", partnerName)
		}
		return fmt.Sprintf("在较低私密度的环境下对%s进行高强度的言语或姿态羞辱互动，需高度警觉对方是否出现不适。", partnerName)
	case "init_fetish_ritual":
		return fmt.Sprintf("顺着眼前的特定物件或着装线索，向%s发起围绕该偏好的专属亲密仪式。", partnerName)
	default:
		return fmt.Sprintf("顺应当前升温的氛围，主动向%s发起明确的亲密邀约或肢体推进。", partnerName)
	}
}

func renderEvoEvent(partnerName, evoEvent string) string {
	switch evoEvent {
	case "SubjectSnapback":
		return fmt.Sprintf("【剧烈反噬】高潮或情绪释放后的空虚感瞬间袭来，自我厌恶与暴露羞耻同时炸开！你突然对刚才的投射与越界感到极度惶恐和后悔，必须立刻从幻想中抽离、回避%s的注视并表现出明显的不安与自责。", partnerName)
	case "NTRBacklash":
		return fmt.Sprintf("【贤者期反噬】激情退潮后，强烈的嫉妒、失控感与现实刺痛猛地涌上心头！刚才的兴奋瞬间冷却，你开始对%s产生戒备与抵触，语气骤冷并试图重新划清边界。", partnerName)
	case "CareFailureShock":
		return fmt.Sprintf("【依附失重冲击】在深度顺从与交托信任的时刻，%s的冷落或拒绝让你瞬间感到被抛弃与彻底孤立！内心安全感崩塌，委屈与防备同时爆发，陷入长时间的沉默与退缩。", partnerName)
	case "RealShameBreak":
		return fmt.Sprintf("【羞辱破防】%s刚才的言语或情境彻底刺穿了你的心理底线！没有感到任何兴奋，只有赤裸裸的难堪、屈辱与被冒犯感，立刻冷脸打断互动并拉开距离。", partnerName)
	case "AsymmetryRollback":
		return fmt.Sprintf("【失衡退缩】察觉到与%s的步调和心理准备并不对等，继续推进带来的风险感让你骤然警醒，决定立刻收手退回更保守的安全距离。", partnerName)
	case "ExclusionRollback":
		return fmt.Sprintf("【被冷落挫败】主动迈出一步却遭到了%s的冷遇，失落感与尴尬让你迅速把刚敞开的边界重新关上。", partnerName)
	case "TraumaRollback":
		return fmt.Sprintf("【受惊回退】外界视线的惊扰或触及禁区的撞击感让你瞬间清醒并后怕，必须立刻中止冒险行为，退回绝对安全的日常状态。")
	default:
		if strings.HasPrefix(evoEvent, "Stage") || strings.HasPrefix(evoEvent, "NTRStage") || strings.HasPrefix(evoEvent, "GroupStage") {
			return fmt.Sprintf("经历刚才的互动后，你对%s的信任与心理边界悄然发生了松动，看待这段关系的尺度正变得比之前更开放。", partnerName)
		}
		return ""
	}
}
