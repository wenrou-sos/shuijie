package domain

import (
	"errors"
	"time"
)

type Operator string

const (
	OperatorAbove Operator = "above"
	OperatorBelow Operator = "below"
	OperatorRise  Operator = "rise_rate"
)

type Condition struct {
	Metric             Metric
	Operator           Operator
	Threshold          float64
	MinSamples, Weight int
	Description        string
}
type Rule struct {
	ID, Name, SiteID string
	Conditions       []Condition
	MinimumScore     int
	Severity         Severity
	Enabled          bool
	Cooldown         time.Duration
}
type ConditionResult struct {
	Condition Condition
	Matched   bool
	Observed  float64
	Reason    string
}
type RuleDecision struct {
	RuleID    string
	Matched   bool
	Score     int
	Severity  Severity
	Results   []ConditionResult
	Evaluated time.Time
}

func (r Rule) Validate() error {
	if r.ID == "" || r.Name == "" || r.SiteID == "" || len(r.Conditions) == 0 || r.MinimumScore <= 0 {
		return errors.New("invalid rule")
	}
	if r.Severity.Rank() <= 0 {
		return errors.New("rule severity must be actionable")
	}
	for _, c := range r.Conditions {
		if c.Weight <= 0 || c.MinSamples <= 0 {
			return errors.New("invalid condition")
		}
		if c.Operator != OperatorAbove && c.Operator != OperatorBelow && c.Operator != OperatorRise {
			return errors.New("unsupported operator")
		}
	}
	return nil
}
func EvaluateRule(r Rule, windows map[Metric]WaterWindow, at time.Time) (RuleDecision, error) {
	if e := r.Validate(); e != nil {
		return RuleDecision{}, e
	}
	d := RuleDecision{RuleID: r.ID, Severity: r.Severity, Evaluated: at}
	if !r.Enabled {
		return d, nil
	}
	for _, c := range r.Conditions {
		w, ok := windows[c.Metric]
		x := ConditionResult{Condition: c}
		if !ok || !w.Complete(c.MinSamples) {
			x.Reason = "insufficient samples"
			d.Results = append(d.Results, x)
			continue
		}
		switch c.Operator {
		case OperatorAbove:
			x.Observed = w.Max
			x.Matched = w.Max >= c.Threshold
		case OperatorBelow:
			x.Observed = w.Min
			x.Matched = w.Min <= c.Threshold
		case OperatorRise:
			x.Observed = w.Rate
			x.Matched = w.Rate >= c.Threshold
		}
		if x.Matched {
			d.Score += c.Weight
			x.Reason = "condition matched"
		} else {
			x.Reason = "condition did not match"
		}
		d.Results = append(d.Results, x)
	}
	d.Matched = d.Score >= r.MinimumScore
	return d, nil
}
func DefaultWaterRule(site string) Rule {
	return Rule{ID: "water-composite", Name: "多传感器突水判定", SiteID: site, Enabled: true, MinimumScore: 5, Severity: SeverityCritical, Cooldown: 10 * time.Minute, Conditions: []Condition{{Metric: MetricWaterLevel, Operator: OperatorAbove, Threshold: 18, MinSamples: 3, Weight: 3}, {Metric: MetricInflow, Operator: OperatorAbove, Threshold: 100, MinSamples: 3, Weight: 3}, {Metric: MetricBorehole, Operator: OperatorRise, Threshold: .03, MinSamples: 2, Weight: 2}}}
}
