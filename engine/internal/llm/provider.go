package llm

import (
	"context"
	"sync"
)

type GenerateRequest struct {
	AgentID     string
	WorldTime   int64
	Prompt      string
	MaxTokens   int
	Temperature float64
}

type ActionIntent struct {
	Action   string  `json:"action"`
	Target   string  `json:"target"`
	Emotion  string  `json:"emotion"`
	Reason   string  `json:"reason"`
	Dialogue *string `json:"dialogue"`
}

type GenerateResponse struct {
	Intent       ActionIntent
	InputTokens  int
	OutputTokens int
	Cost         float64
	Model        string
}

type LLMProvider interface {
	Generate(ctx context.Context, req GenerateRequest) (*GenerateResponse, error)
}

// MockProvider is used when LLM is disabled or no API key is configured.
type MockProvider struct{}

func (m *MockProvider) Generate(_ context.Context, _ GenerateRequest) (*GenerateResponse, error) {
	return &GenerateResponse{
		Intent: ActionIntent{
			Action:  "observe",
			Target:  "square",
			Emotion: "calm",
			Reason:  "mock provider fallback",
		},
		Model: "mock",
	}, nil
}

// BudgetTracker enforces real-time and world-time cost limits atomically (Phase 4).
type BudgetTracker struct {
	mu                     sync.Mutex
	Enabled                bool
	MaxCostPerRealDay      float64
	MaxCostPerRealMonth    float64
	MaxTokensPerWorldDay   int64
	MaxCallsPerAgentPerDay int

	RealDayCost     float64
	RealMonthCost   float64
	WorldDayTokens  int64
	ReservedCost    float64
	AgentCallsToday map[string]int
}

func NewBudgetTracker(enabled bool, realDay, realMonth float64, worldTokens int64, agentCalls int) *BudgetTracker {
	return &BudgetTracker{
		Enabled:                enabled,
		MaxCostPerRealDay:      realDay,
		MaxCostPerRealMonth:    realMonth,
		MaxTokensPerWorldDay:   worldTokens,
		MaxCallsPerAgentPerDay: agentCalls,
		AgentCallsToday:        make(map[string]int),
	}
}

func (b *BudgetTracker) Reserve(agentID string, estimatedMaxCost float64) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.Enabled {
		return true
	}
	if b.RealDayCost+b.ReservedCost+estimatedMaxCost > b.MaxCostPerRealDay {
		return false
	}
	if b.RealMonthCost+b.ReservedCost+estimatedMaxCost > b.MaxCostPerRealMonth {
		return false
	}
	if b.AgentCallsToday[agentID] >= b.MaxCallsPerAgentPerDay {
		return false
	}
	b.ReservedCost += estimatedMaxCost
	b.AgentCallsToday[agentID]++
	return true
}

func (b *BudgetTracker) Settle(reserved, actual float64, tokens int64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.ReservedCost -= reserved
	if b.ReservedCost < 0 {
		b.ReservedCost = 0
	}
	b.RealDayCost += actual
	b.RealMonthCost += actual
	b.WorldDayTokens += tokens
}
