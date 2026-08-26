package batch

import "pharmacipsip/internal/cip"

type PlanStep struct {
	Name       string  `json:"name"`
	Phase      string  `json:"phase"`
	ValveID    string  `json:"valve_id"`
	TargetTemp float64 `json:"target_temp"`
	Drain      bool    `json:"drain"`
}

type Plan struct {
	BatchID string     `json:"batch_id"`
	Tank    string     `json:"tank"`
	Recipe  string     `json:"recipe"`
	Steps   []PlanStep `json:"steps"`
	Total   int        `json:"total"`
	Done    int        `json:"done"`
}

func BuildPlan(b *Batch, recipe cip.Recipe) *Plan {
	plan := &Plan{
		BatchID: b.ID,
		Tank:    b.Tank,
		Recipe:  recipe.Name,
		Steps:   make([]PlanStep, 0, len(recipe.Steps)),
	}
	for _, step := range recipe.Steps {
		plan.Steps = append(plan.Steps, PlanStep{
			Name:       step.Name,
			Phase:      string(step.Phase),
			ValveID:    step.ValveID,
			TargetTemp: step.TargetTemp,
			Drain:      step.DrainAfter,
		})
	}
	b.mu.RLock()
	defer b.mu.RUnlock()
	for _, step := range plan.Steps {
		if b.Executed[step.Name] {
			plan.Done++
		}
	}
	plan.Total = len(plan.Steps)
	return plan
}

func (f *Flow) Plan(id string) *Plan {
	b, ok := f.Registry.Get(id)
	if !ok {
		return nil
	}
	recipe := cip.RecipeFor(b.RecipeName, b.Tank)
	return BuildPlan(b, recipe)
}
