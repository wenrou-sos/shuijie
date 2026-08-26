package domain

import (
	"errors"
	"sort"
)

type Zone struct {
	ID, Name        string
	Capacity, Depth int
	Exits           []string
}
type Passage struct {
	From, To             string
	TravelMin, FloodRisk int
	Blocked              bool
}
type MineMap struct {
	Zones    map[string]Zone
	Passages []Passage
}
type EvacuationRoute struct {
	Origin, Exit    string
	Zones           []string
	TravelMin, Risk int
	Reachable       bool
}

func (m MineMap) Validate() error {
	if len(m.Zones) == 0 {
		return errors.New("mine map requires zones")
	}
	for id, z := range m.Zones {
		if id == "" || z.ID != id || z.Capacity < 0 {
			return errors.New("invalid zone")
		}
	}
	for _, p := range m.Passages {
		if _, ok := m.Zones[p.From]; !ok {
			return errors.New("passage source missing")
		}
		if _, ok := m.Zones[p.To]; !ok || p.TravelMin <= 0 || p.FloodRisk < 0 {
			return errors.New("invalid passage")
		}
	}
	return nil
}
func (m MineMap) Route(origin string, closed map[string]bool) (EvacuationRoute, error) {
	if e := m.Validate(); e != nil {
		return EvacuationRoute{}, e
	}
	if _, ok := m.Zones[origin]; !ok {
		return EvacuationRoute{}, errors.New("origin missing")
	}
	type st struct {
		z    string
		c, r int
		p    []string
	}
	q := []st{{z: origin, p: []string{origin}}}
	best := map[string]int{origin: 0}
	for len(q) > 0 {
		sort.Slice(q, func(i, j int) bool { return q[i].c+q[i].r < q[j].c+q[j].r })
		x := q[0]
		q = q[1:]
		if len(m.Zones[x.z].Exits) > 0 && !closed[x.z] {
			return EvacuationRoute{Origin: origin, Exit: x.z, Zones: x.p, TravelMin: x.c, Risk: x.r, Reachable: true}, nil
		}
		for _, e := range m.Passages {
			if e.From != x.z || e.Blocked || closed[e.To] {
				continue
			}
			cost := x.c + e.TravelMin + e.FloodRisk
			if old, ok := best[e.To]; ok && old <= cost {
				continue
			}
			best[e.To] = cost
			p := append(append([]string{}, x.p...), e.To)
			q = append(q, st{e.To, x.c + e.TravelMin, x.r + e.FloodRisk, p})
		}
	}
	return EvacuationRoute{Origin: origin, Zones: []string{origin}}, nil
}
func (m MineMap) AffectedZones(source string, severity Severity) []string {
	seen := map[string]bool{source: true}
	front := []string{source}
	for i := 0; i < severity.Rank() && len(front) > 0; i++ {
		next := []string{}
		for _, z := range front {
			for _, e := range m.Passages {
				if e.From == z && !seen[e.To] && !e.Blocked {
					seen[e.To] = true
					next = append(next, e.To)
				}
			}
		}
		front = next
	}
	out := make([]string, 0, len(seen))
	for id := range seen {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}
