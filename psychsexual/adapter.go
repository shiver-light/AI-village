package psychsexual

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
