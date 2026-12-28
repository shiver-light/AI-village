package agentlib

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"between-mountains/engine/internal/config"
)

// AgentLibrary stores reusable initial AgentProfiles independently of any running world.
type AgentLibrary struct {
	mu        sync.RWMutex
	agentsDir string
	profiles  map[string]AgentProfile
}

func NewAgentLibrary(agentsDir, configRoot string) (*AgentLibrary, error) {
	lib := &AgentLibrary{
		agentsDir: agentsDir,
		profiles:  make(map[string]AgentProfile),
	}
	if agentsDir != "" {
		if err := os.MkdirAll(agentsDir, 0o755); err != nil {
			return nil, fmt.Errorf("create agentsDir: %w", err)
		}
		entries, err := os.ReadDir(agentsDir)
		if err == nil {
			for _, e := range entries {
				if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
					continue
				}
				raw, err := os.ReadFile(filepath.Join(agentsDir, e.Name()))
				if err != nil {
					continue
				}
				var p AgentProfile
				if json.Unmarshal(raw, &p) == nil && ValidateAgentProfile(p) == nil {
					lib.profiles[p.ID] = p
				}
			}
		}
	}
	// Seed from configs/characters.yaml on first boot if empty
	if len(lib.profiles) == 0 && configRoot != "" {
		if bundle, err := config.LoadAll(configRoot); err == nil {
			for _, ch := range bundle.Characters {
				p := AgentProfile{CharacterConfig: ch, PresetID: "balanced", AvatarID: ch.ID}
				if ValidateAgentProfile(p) == nil {
					lib.profiles[p.ID] = p
					_ = lib.persistLocked(p)
				}
			}
		}
	}
	return lib, nil
}

func (l *AgentLibrary) persistLocked(p AgentProfile) error {
	if l.agentsDir == "" {
		return nil
	}
	raw, err := ExportAgentJSON(p)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(l.agentsDir, p.ID+".json"), raw, 0o644)
}

func (l *AgentLibrary) List(query string) []AgentProfile {
	l.mu.RLock()
	defer l.mu.RUnlock()
	q := strings.ToLower(strings.TrimSpace(query))
	out := make([]AgentProfile, 0, len(l.profiles))
	for _, p := range l.profiles {
		if q != "" {
			if !strings.Contains(strings.ToLower(p.Name), q) &&
				!strings.Contains(strings.ToLower(p.ID), q) &&
				!strings.Contains(strings.ToLower(p.Occupation), q) {
				continue
			}
		}
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (l *AgentLibrary) Get(id string) (AgentProfile, bool) {
	l.mu.RLock()
	defer l.mu.RUnlock()
	p, ok := l.profiles[id]
	return p, ok
}

func (l *AgentLibrary) Save(p AgentProfile) error {
	if err := ValidateAgentProfile(p); err != nil {
		return err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if existing, ok := l.profiles[p.ID]; ok {
		if p.ProfileVersion <= existing.ProfileVersion {
			p.ProfileVersion = existing.ProfileVersion + 1
		}
	} else if p.ProfileVersion <= 0 {
		p.ProfileVersion = 1
	}
	if err := l.persistLocked(p); err != nil {
		return err
	}
	l.profiles[p.ID] = p
	return nil
}

func (l *AgentLibrary) Clone(srcID, newID, newName string) (AgentProfile, error) {
	if newID == "" {
		return AgentProfile{}, errors.New("newID must not be empty")
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	src, ok := l.profiles[srcID]
	if !ok {
		return AgentProfile{}, fmt.Errorf("agent %q not found", srcID)
	}
	cp := src
	cp.ID = newID
	if newName != "" {
		cp.Name = newName
	} else {
		cp.Name = src.Name + " 副本"
	}
	if err := l.persistLocked(cp); err != nil {
		return AgentProfile{}, err
	}
	l.profiles[cp.ID] = cp
	return cp, nil
}

func (l *AgentLibrary) Delete(id string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, ok := l.profiles[id]; !ok {
		return fmt.Errorf("agent %q not found", id)
	}
	if l.agentsDir != "" {
		_ = os.Remove(filepath.Join(l.agentsDir, id+".json"))
	}
	delete(l.profiles, id)
	return nil
}

type BatchGenerateRequest struct {
	Count     int            `json:"count"`
	MinAge    int            `json:"min_age"`
	MaxAge    int            `json:"max_age"`
	PresetID  string         `json:"preset_id"`
	Diversity float64        `json:"diversity"` // 0.05..0.35
	Seed      int64          `json:"seed"`
	Partial   []AgentProfile `json:"partial,omitempty"`
}

func GenerateBatch(req BatchGenerateRequest) ([]AgentProfile, error) {
	if req.Count < 1 || req.Count > 24 {
		return nil, fmt.Errorf("count must be in [1, 24], got %d", req.Count)
	}
	if req.MinAge < 18 {
		req.MinAge = 18
	}
	if req.MaxAge < req.MinAge {
		req.MaxAge = req.MinAge + 15
	}
	if req.Diversity <= 0 {
		req.Diversity = 0.18
	}
	basePreset := BuiltInPresets()[0]
	for _, pr := range BuiltInPresets() {
		if pr.ID == req.PresetID {
			basePreset = pr
			break
		}
	}

	rng := rand.New(rand.NewSource(req.Seed))
	surnames := []string{"林", "陈", "沈", "苏", "周", "许", "李", "白", "江", "夏", "方", "叶", "谢", "唐", "顾", "陆"}
	givens := []string{"川", "雨", "安", "晴", "然", "言", "默", "露", "野", "禾", "远", "青", "清", "叙", "知", "宁"}
	occupations := []string{"设计师", "工程师", "教师", "插画师", "摄影师", "研究员", "咖啡师", "记者"}
	genders := []string{"Female", "Male", "Non-binary"}

	out := make([]AgentProfile, 0, req.Count)
	for i := 0; i < len(req.Partial) && len(out) < req.Count; i++ {
		p := req.Partial[i]
		if err := ValidateAgentProfile(p); err != nil {
			return nil, err
		}
		out = append(out, p)
	}

	jitter := func(v float64) float64 {
		nv := v + (rng.Float64()*2-1)*req.Diversity
		if nv < 0.10 {
			nv = 0.10
		}
		if nv > 0.92 {
			nv = 0.92
		}
		return float64(int(nv*100)) / 100.0
	}

	for len(out) < req.Count {
		idx := len(out)
		p := AgentProfile{
			CharacterConfig: config.CharacterConfig{
				ID:         fmt.Sprintf("gen_%d_%02d", req.Seed%10000, idx+1),
				Name:       surnames[(idx+rng.Intn(len(surnames)))%len(surnames)] + givens[(idx*3+rng.Intn(len(givens)))%len(givens)],
				Gender:     genders[rng.Intn(len(genders))],
				Age:        req.MinAge + rng.Intn(req.MaxAge-req.MinAge+1),
				Occupation: occupations[rng.Intn(len(occupations))],
				Schedule:   config.CharacterSchedule{WakeHour: 6 + rng.Intn(3), SleepHour: 22 + rng.Intn(2), WorkStart: 8 + rng.Intn(2), WorkEnd: 17 + rng.Intn(2)},
				Personality: config.CharacterPersonality{
					Openness:          jitter(basePreset.Personality.Openness),
					Conscientiousness: jitter(basePreset.Personality.Conscientiousness),
					Extraversion:      jitter(basePreset.Personality.Extraversion),
					Agreeableness:     jitter(basePreset.Personality.Agreeableness),
					Neuroticism:       jitter(basePreset.Personality.Neuroticism),
					Empathy:           jitter(basePreset.Personality.Empathy),
					Jealousy:          jitter(basePreset.Personality.Jealousy),
					Honesty:           jitter(basePreset.Personality.Honesty),
					Ambition:          jitter(basePreset.Personality.Ambition),
					SelfEsteem:        jitter(basePreset.Personality.SelfEsteem),
					Curiosity:         jitter(basePreset.Personality.Curiosity),
					Independence:      jitter(basePreset.Personality.Independence),
				},
				Likes:    []string{"散步", "阅读"},
				Dislikes: []string{"喧闹"},
			},
			PresetID: basePreset.ID,
		}
		out = append(out, p)
	}
	return out, nil
}
