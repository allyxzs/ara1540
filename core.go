// ARA 1540 Disability Rights Guide — core logic (stdlib only).
package main


import (
	"encoding/json"
	"fmt"
	"sort"
)

type Barrier struct {
	Label    string `json:"label"`
	Category string `json:"category"`
	Severity int    `json:"severity"`
}
type Input struct {
	ReferenceDate string    `json:"referenceDate"`
	Needs         []string  `json:"needs"`
	Barriers      []Barrier `json:"barriers"`
}

// Generic rights/benefit areas to investigate per need (not eligibility).
var RightsCatalog = map[string][]string{
	"mobility":  {"accessible transport & parking", "mobility aids / assistive tech", "priority service"},
	"transport": {"free/discounted public transport", "accessible boarding", "parking credential"},
	"work":      {"workplace accommodations", "quota / supported employment", "rehabilitation services"},
	"income":    {"income benefit (e.g. BPC)", "tax exemptions to check", "social tariff utilities"},
	"health":    {"rehabilitation & therapies", "orthoses/prostheses", "home care support"},
	"education": {"inclusive education support", "accessible materials", "exam accommodations"},
	"housing":   {"accessible housing programs", "home adaptation support"},
	"digital":   {"accessible digital services", "assistive technology"},
}

func DemoInput() Input {
	var in Input
	_ = json.Unmarshal([]byte(DEMO_JSON), &in)
	return in
}

func Analyze(in Input) (Summary, error) {
	if len(in.Needs) == 0 && len(in.Barriers) == 0 {
		return Summary{}, fmt.Errorf("provide needs and/or barriers")
	}
	rows := []Row{}
	rights := 0
	seen := map[string]bool{}
	for _, need := range in.Needs {
		areas, ok := RightsCatalog[need]
		if !ok {
			return Summary{}, fmt.Errorf("unknown need %q (mobility, transport, work, income, health, education, housing, digital)", need)
		}
		for _, r := range areas {
			if !seen[r] {
				seen[r] = true
				rights++
				rows = append(rows, Row{Name: r, Detail: "investigate · " + need, Status: "open", Value: 1})
			}
		}
	}
	penalty, worst := 0, 0
	barriers := append([]Barrier{}, in.Barriers...)
	sort.SliceStable(barriers, func(i, j int) bool { return barriers[i].Severity > barriers[j].Severity })
	for _, b := range barriers {
		if b.Label == "" || b.Severity < 1 || b.Severity > 5 {
			return Summary{}, fmt.Errorf("barrier severity must be 1-5 with a label")
		}
		penalty += b.Severity * 4
		if b.Severity > worst {
			worst = b.Severity
		}
		st := "watch"
		if b.Severity >= 4 {
			st = "critical"
		}
		rows = append(rows, Row{Name: b.Label, Detail: fmt.Sprintf("barrier · %s · severity %d/5", b.Category, b.Severity), Status: st, Value: float64(b.Severity)})
	}
	score := 100 - penalty
	if score < 0 {
		score = 0
	}
	status := "ok"
	if score < 50 {
		status = "critical"
	} else if score < 80 {
		status = "watch"
	}
	return Summary{
		Headline: fmt.Sprintf("%d/100", score), Status: status,
		Metrics: []Metric{
			{Label: "Rights areas to investigate", Value: fmt.Sprintf("%d", rights)},
			{Label: "Barriers mapped", Value: fmt.Sprintf("%d", len(in.Barriers))},
			{Label: "Worst severity", Value: fmt.Sprintf("%d/5", worst)},
			{Label: "Needs selected", Value: fmt.Sprintf("%d", len(in.Needs))},
		},
		Rows:    rows,
		Actions: []string{"collect_reports", "check_benefit", "request_accommodation", "report_barrier", "seek_legal_aid"},
	}, nil
}
