package runbook

import (
	"sort"

	"cp-atten/internal/io"
)

func (b *Book) AverageProtectLength() (float64, int) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	sum := 0.0
	n := 0
	for _, e := range b.items {
		if e.Whole {
			sum += e.Doc.Length
		} else {
			sum += e.ProtectLength
		}
		n++
	}
	if n == 0 {
		return 0, 0
	}
	return sum / float64(n), n
}

func (b *Book) LongestProtect() (float64, string) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	best := 0.0
	id := ""
	for _, e := range b.items {
		v := e.ProtectLength
		if e.Whole {
			v = e.Doc.Length
		}
		if v > best {
			best = v
			id = e.ID
		}
	}
	return best, id
}

func (b *Book) WholeCount() int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	n := 0
	for _, e := range b.items {
		if e.Whole {
			n++
		}
	}
	return n
}

func (b *Book) NoneCount() int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	n := 0
	for _, e := range b.items {
		if e.None {
			n++
		}
	}
	return n
}

func (b *Book) OverCount() int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	n := 0
	for _, e := range b.items {
		if e.Over {
			n++
		}
	}
	return n
}

func (b *Book) ByBoundary() map[string]int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	out := make(map[string]int)
	for _, e := range b.items {
		out[e.Doc.Boundary]++
	}
	return out
}

func (b *Book) Similar(target io.Document, tol float64) []Entry {
	b.mu.RLock()
	defer b.mu.RUnlock()
	out := make([]Entry, 0)
	for _, e := range b.items {
		if e.Doc.Boundary != target.Boundary {
			continue
		}
		dR := relDiff(e.Doc.Resistance, target.Resistance)
		dG := relDiff(e.Doc.Conductance, target.Conductance)
		if dR <= tol && dG <= tol {
			out = append(out, e)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Seq < out[j].Seq
	})
	return out
}

func relDiff(a, b float64) float64 {
	if b == 0 {
		return 1
	}
	d := a - b
	if d < 0 {
		d = -d
	}
	return d / b
}
