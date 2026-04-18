package plan

import "fmt"

type Plan struct {
	Name         string
	TokenLimit   int
	CostLimitUSD float64
	MessageLimit int
}

var plans = map[string]*Plan{
	"pro": {
		Name:         "Pro",
		TokenLimit:   44_000,
		CostLimitUSD: 18.00,
		MessageLimit: 250,
	},
	"max5": {
		Name:         "Max5",
		TokenLimit:   88_000,
		CostLimitUSD: 35.00,
		MessageLimit: 1_000,
	},
	"max20": {
		Name:         "Max20",
		TokenLimit:   220_000,
		CostLimitUSD: 140.00,
		MessageLimit: 2_000,
	},
	"custom": {
		Name:         "Custom",
		TokenLimit:   19_000,
		CostLimitUSD: 50.00,
		MessageLimit: 250,
	},
}

func GetPlan(name string) (*Plan, error) {
	p, ok := plans[name]
	if !ok {
		return &Plan{}, fmt.Errorf("unknown plan %q: valid plans are pro, max5, max20, custom", name)
	}
	return p, nil
}

func CustomPlan(tokenLimit int, costLimitUSD float64, messageLimit int) *Plan {
	return &Plan{
		Name:         "Custom",
		TokenLimit:   tokenLimit,
		CostLimitUSD: costLimitUSD,
		MessageLimit: messageLimit,
	}
}
