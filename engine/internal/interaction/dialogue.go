package interaction

import (
	"fmt"
	"math/rand"

	"between-mountains/engine/internal/emotion"
	"between-mountains/engine/internal/personality"
	"between-mountains/engine/internal/relationship"
)

type Topic string

const (
	TopicWeather            Topic = "Weather"
	TopicWork               Topic = "Work"
	TopicDailyLife          Topic = "DailyLife"
	TopicHobby              Topic = "Hobby"
	TopicVillage            Topic = "Village"
	TopicFood               Topic = "Food"
	TopicPersonalExperience Topic = "PersonalExperience"
	TopicFuturePlan         Topic = "FuturePlan"
	TopicConcern            Topic = "Concern"
	TopicRequest            Topic = "Request"
	TopicDisagreement       Topic = "Disagreement"
	TopicRelationship       Topic = "Relationship"
)

type Tone string

const (
	ToneFriendly     Tone = "Friendly"
	ToneNeutral      Tone = "Neutral"
	ToneEnthusiastic Tone = "Enthusiastic"
	ToneAwkward      Tone = "Awkward"
	ToneDistant      Tone = "Distant"
	ToneSupportive   Tone = "Supportive"
	ToneImpatient    Tone = "Impatient"
	ToneCritical     Tone = "Critical"
	ToneAngry        Tone = "Angry"
	ToneApologetic   Tone = "Apologetic"
)

type ConversationTurn struct {
	InteractionID    string `json:"interaction_id"`
	TurnIndex        int    `json:"turn_index"`
	SpeakerID        string `json:"speaker_id"`
	SpeakerName      string `json:"speaker_name"`
	Topic            Topic  `json:"topic"`
	Tone             Tone   `json:"tone"`
	Intent           string `json:"intent"`
	Outcome          string `json:"outcome"`
	Summary          string `json:"summary"`
	WorldTime        int64  `json:"world_time"`
	PsychPromptBlock string `json:"psych_prompt_block,omitempty"`
}

type DialogueInput struct {
	InteractionID    string
	Type             InteractionType
	TurnIndex        int
	SpeakerID        string
	SpeakerName      string
	ListenerName     string
	LocationName     string
	SpeakerTraits    personality.Traits
	SpeakerEmo       emotion.State
	Relation         relationship.Relationship
	SharedLikes      []string
	PrevTopic        Topic
	PrevTone         Tone
	WorldTime        int64
	RNG              *rand.Rand
	PsychPromptBlock string
}

// BuildDialoguePrompt assembles the LLM context prompt, injecting PsychPromptBlock when present.
func BuildDialoguePrompt(in DialogueInput) string {
	base := fmt.Sprintf("角色：%s（对%s），地点：%s，关系：好感=%.0f 熟悉=%.0f 信任=%.0f，话题：%s，语气：%s。",
		in.SpeakerName, in.ListenerName, in.LocationName,
		in.Relation.Affection, in.Relation.Familiarity, in.Relation.Trust,
		in.PrevTopic, in.PrevTone,
	)
	if in.PsychPromptBlock != "" {
		return base + "\n\n" + in.PsychPromptBlock
	}
	return base
}

type DialogueOutput struct {
	Topic    Topic
	Tone     Tone
	Intent   string
	Outcome  string // "continue" | "positive_shift" | "conflict_shift" | "end"
	Summary  string
	Continue bool
}

// DialogueProvider defines a uniform interface replaceable by LLM in Phase 4.
type DialogueProvider interface {
	GenerateTurn(in DialogueInput) DialogueOutput
}

type RuleBasedDialogueProvider struct{}

func (p *RuleBasedDialogueProvider) GenerateTurn(in DialogueInput) DialogueOutput {
	topic := in.PrevTopic
	if topic == "" {
		topics := []Topic{TopicWeather, TopicDailyLife, TopicWork, TopicVillage, TopicFood}
		if len(in.SharedLikes) > 0 {
			topics = append(topics, TopicHobby, TopicHobby)
		}
		if in.Relation.Familiarity > 25 {
			topics = append(topics, TopicPersonalExperience, TopicFuturePlan)
		}
		if in.Type == TypeArgue {
			topic = TopicDisagreement
		} else if in.Type == TypeComfort {
			topic = TopicConcern
		} else if in.Type == TypeApologize {
			topic = TopicRelationship
		} else if in.Type == TypeHelp {
			topic = TopicRequest
		} else if in.RNG != nil {
			topic = topics[in.RNG.Intn(len(topics))]
		} else {
			topic = TopicDailyLife
		}
	}

	// Determine tone based on relationship, emotion, and interaction type
	tone := ToneNeutral
	outcome := "continue"
	intent := "交流近况"

	switch in.Type {
	case TypeArgue:
		tone = ToneAngry
		if in.SpeakerTraits.Agreeableness > 0.7 {
			tone = ToneCritical
		}
		intent = "表达强烈分歧"
		outcome = "conflict_shift"
	case TypeApologize:
		tone = ToneApologetic
		intent = "表达歉意并希望缓和"
		outcome = "positive_shift"
	case TypeComfort:
		tone = ToneSupportive
		intent = "倾听并安抚对方情绪"
		outcome = "positive_shift"
	case TypeHelp:
		tone = ToneFriendly
		intent = "提供实际帮助"
		outcome = "positive_shift"
	case TypeExpressInterest:
		tone = ToneFriendly
		if in.Relation.Familiarity < 20 {
			tone = ToneAwkward
		}
		intent = "流露好感与关心"
		outcome = "positive_shift"
	case TypePsychProbe:
		tone = ToneFriendly
		if in.Relation.Familiarity < 25 {
			tone = ToneAwkward
		}
		intent = "隐晦试探与情绪试音"
		outcome = "positive_shift"
	case TypePsychIntimacy:
		tone = ToneSupportive
		intent = "深入亲密互动与信任试探"
		outcome = "positive_shift"
	default:
		if in.Relation.Affection < -20 {
			tone = ToneDistant
			if in.SpeakerEmo.Anger > 0.45 && in.RNG != nil && in.RNG.Float64() < 0.35 {
				tone = ToneCritical
				topic = TopicDisagreement
				outcome = "conflict_shift"
			}
		} else if in.Relation.Affection >= 25 || len(in.SharedLikes) > 0 {
			if in.SpeakerTraits.Extraversion > 0.65 {
				tone = ToneEnthusiastic
			} else {
				tone = ToneFriendly
			}
			outcome = "positive_shift"
		} else if in.Relation.Familiarity < 10 {
			tone = ToneNeutral
			if in.SpeakerTraits.Extraversion < 0.35 {
				tone = ToneAwkward
			}
		} else {
			tone = ToneFriendly
		}

		// Natural friction chance when low agreeableness or high anger
		if in.TurnIndex >= 2 && in.SpeakerTraits.Agreeableness < 0.50 && in.SpeakerEmo.Anger > 0.35 {
			if in.RNG != nil && in.RNG.Float64() < 0.25 {
				topic = TopicDisagreement
				tone = ToneImpatient
				intent = "因看法不同产生争执"
				outcome = "conflict_shift"
			}
		}
	}

	cont := in.TurnIndex < 6
	if in.TurnIndex >= 2 && tone == ToneDistant {
		cont = false
		outcome = "end"
	}

	summary := formatTurnSummary(in.SpeakerName, in.ListenerName, in.LocationName, topic, tone, in.Type)
	return DialogueOutput{
		Topic:    topic,
		Tone:     tone,
		Intent:   intent,
		Outcome:  outcome,
		Summary:  summary,
		Continue: cont,
	}
}

func formatTurnSummary(speaker, listener, loc string, topic Topic, tone Tone, typ InteractionType) string {
	place := loc
	if place == "" {
		place = "村中"
	}
	switch typ {
	case TypeArgue:
		return fmt.Sprintf("%s与%s在%s因意见不合发生争执。", speaker, listener, place)
	case TypeApologize:
		return fmt.Sprintf("%s在%s向%s诚恳道歉。", speaker, place, listener)
	case TypeComfort:
		return fmt.Sprintf("%s在%s轻声安慰%s。", speaker, place, listener)
	case TypeHelp:
		return fmt.Sprintf("%s在%s热心帮助了%s。", speaker, place, listener)
	case TypeWalkTogether:
		return fmt.Sprintf("%s和%s正结伴散步交谈。", speaker, listener)
	case TypeDrinkTeaTogether:
		return fmt.Sprintf("%s和%s在茶馆一起喝茶聊天。", speaker, listener)
	default:
		return fmt.Sprintf("%s与%s在%s围绕「%s」交谈（%s）。", speaker, listener, place, topicLabel(topic), toneLabel(tone))
	}
}

func topicLabel(t Topic) string {
	switch t {
	case TopicWeather:
		return "天气"
	case TopicWork:
		return "日常劳作"
	case TopicDailyLife:
		return "村中日常"
	case TopicHobby:
		return "共同兴趣"
	case TopicVillage:
		return "山间近况"
	case TopicFood:
		return "饮食茶点"
	case TopicPersonalExperience:
		return "过往经历"
	case TopicFuturePlan:
		return "未来打算"
	case TopicConcern:
		return "彼此担忧"
	case TopicRequest:
		return "互相照应"
	case TopicDisagreement:
		return "不同看法"
	case TopicRelationship:
		return "彼此关系"
	default:
		return string(t)
	}
}

func toneLabel(t Tone) string {
	switch t {
	case ToneFriendly:
		return "友善"
	case ToneNeutral:
		return "平静"
	case ToneEnthusiastic:
		return "热情"
	case ToneAwkward:
		return "略显拘谨"
	case ToneDistant:
		return "略显疏离"
	case ToneSupportive:
		return "温和支持"
	case ToneImpatient:
		return "略微急躁"
	case ToneCritical:
		return "直言批评"
	case ToneAngry:
		return "生气"
	case ToneApologetic:
		return "带有歉意"
	default:
		return string(t)
	}
}
