package domain

import "sort"

type WaterWindow struct {
	SiteID                  string
	Metric                  Metric
	StartUnix, EndUnix      int64
	Samples                 []Reading
	Min, Max, Average, Rate float64
}

func BuildWindow(site string, metric Metric, readings []Reading, start, end int64) WaterWindow {
	w := WaterWindow{SiteID: site, Metric: metric, StartUnix: start, EndUnix: end}
	for _, r := range readings {
		if r.SiteID == site && r.Metric == metric && r.CollectedAt.Unix() >= start && r.CollectedAt.Unix() <= end {
			w.Samples = append(w.Samples, r)
		}
	}
	sort.Slice(w.Samples, func(i, j int) bool { return w.Samples[i].CollectedAt.Before(w.Samples[j].CollectedAt) })
	if len(w.Samples) == 0 {
		return w
	}
	w.Min, w.Max = w.Samples[0].Value, w.Samples[0].Value
	var sum float64
	for _, r := range w.Samples {
		if r.Value < w.Min {
			w.Min = r.Value
		}
		if r.Value > w.Max {
			w.Max = r.Value
		}
		sum += r.Value
	}
	w.Average = sum / float64(len(w.Samples))
	if len(w.Samples) > 1 {
		first, last := w.Samples[0], w.Samples[len(w.Samples)-1]
		d := last.CollectedAt.Sub(first.CollectedAt).Seconds()
		if d > 0 {
			w.Rate = (last.Value - first.Value) / d
		}
	}
	return w
}
func (w WaterWindow) Complete(minSamples int) bool { return len(w.Samples) >= minSamples }
