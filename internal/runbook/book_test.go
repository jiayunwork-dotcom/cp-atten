package runbook

import (
	"errors"
	"testing"

	"cp-atten/internal/io"
)

func TestBookAddGetRemove(t *testing.T) {
	b := NewBook(4)
	e := Entry{
		ID: "run-1",
		Doc: io.Document{
			Resistance: 5e-4, Conductance: 2e-3, Current: 1, Length: 5000,
			Boundary: "insulated",
		},
		Alpha:         0.001,
		ProtectLength: 1200,
	}
	if err := b.Add(e); err != nil {
		t.Fatal(err)
	}
	if b.Len() != 1 || b.NextSeq() != 1 {
		t.Fatalf("len=%d seq=%d", b.Len(), b.NextSeq())
	}
	got, ok := b.Get("run-1")
	if !ok || got.Doc.Length != 5000 {
		t.Fatalf("get failed: %+v", got)
	}
	if err := b.Add(e); !errors.Is(err, ErrExists) {
		t.Fatalf("duplicate err=%v", err)
	}
	if !b.Remove("run-1") {
		t.Fatal("remove failed")
	}
}

func TestBookRenameFreezeSetNote(t *testing.T) {
	b := NewBook(8)
	if err := b.Add(Entry{
		ID: "a",
		Doc: io.Document{
			Resistance: 1e-3, Conductance: 1e-3, Current: 1, Length: 2000,
			Boundary: "infinite",
		},
		Alpha: 0.001, ProtectLength: 800,
	}); err != nil {
		t.Fatal(err)
	}
	if err := b.Rename("a", "b"); err != nil {
		t.Fatal(err)
	}
	if err := b.Freeze("b"); err != nil {
		t.Fatal(err)
	}
	if err := b.SetNote("b", "changed"); !errors.Is(err, ErrFrozen) {
		t.Fatalf("frozen set note err=%v", err)
	}
}

func TestValidateRejectsBadEntries(t *testing.T) {
	bad := []Entry{
		{ID: "", Doc: io.Document{Resistance: 1, Conductance: 0, Current: 1, Length: 1}},
		{ID: "x", Doc: io.Document{Resistance: 0, Conductance: 0, Current: 1, Length: 1}},
		{ID: "x", Doc: io.Document{Resistance: 1, Conductance: -1, Current: 1, Length: 1}},
		{ID: "x", Doc: io.Document{Resistance: 1, Conductance: 0, Current: 0, Length: 1}},
		{ID: "x", Doc: io.Document{Resistance: 1, Conductance: 0, Current: 1, Length: 0}},
		{ID: "x", Doc: io.Document{Resistance: 1, Conductance: 0, Current: 1, Length: 1}, ProtectLength: -1},
	}
	for i, e := range bad {
		if err := e.Validate(); err == nil {
			t.Fatalf("entry %d should fail", i)
		}
	}
}

func TestDerivedStats(t *testing.T) {
	b := NewBook(16)
	for _, e := range []Entry{
		{ID: "a", Doc: io.Document{Resistance: 5e-4, Conductance: 2e-3, Current: 1, Length: 5000, Boundary: "insulated"}, Alpha: 0.001, ProtectLength: 1200},
		{ID: "b", Doc: io.Document{Resistance: 5e-4, Conductance: 2e-3, Current: 1, Length: 500, Boundary: "insulated"}, Alpha: 0.001, ProtectLength: 500, Whole: true},
		{ID: "c", Doc: io.Document{Resistance: 5e-4, Conductance: 2e-3, Current: 1, Length: 5000, Boundary: "infinite"}, Alpha: 0.001, ProtectLength: 0, None: true},
	} {
		if err := b.Add(e); err != nil {
			t.Fatal(err)
		}
	}
	avg, n := b.AverageProtectLength()
	if n != 3 || avg != 566.6666666666666 {
		t.Fatalf("avg=%v n=%d", avg, n)
	}
	longest, id := b.LongestProtect()
	if id != "a" || longest != 1200 {
		t.Fatalf("longest=%v id=%s", longest, id)
	}
	if b.WholeCount() != 1 || b.NoneCount() != 1 {
		t.Fatalf("whole=%d none=%d", b.WholeCount(), b.NoneCount())
	}
	by := b.ByBoundary()
	if by["insulated"] != 2 || by["infinite"] != 1 {
		t.Fatalf("by boundary=%v", by)
	}
	sim := b.Similar(io.Document{Resistance: 5e-4, Conductance: 2e-3, Boundary: "insulated"}, 0.05)
	if len(sim) != 2 {
		t.Fatalf("similar=%+v", sim)
	}
}
