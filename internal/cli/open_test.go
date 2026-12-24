package cli

import (
	"slices"
	"testing"
	"time"

	"github.com/hrkmtsmt/surukoto/internal/model"
)

var (
	created  = time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC)
	promoted = time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	at       = time.Date(2026, 12, 15, 11, 0, 0, 0, time.UTC)
)

var sample = Open{
	Focus:   []model.Focus{{ID: "f1", Title: "A", CreatedAt: created, PromotedAt: promoted}},
	Backlog: []model.Backlog{{ID: "b1", Title: "B", CreatedAt: created}, {ID: "b2", Title: "C", CreatedAt: created}},
}

func ids(values ...string) func() string {
	next := 0

	return func() string {
		id := values[next]
		next++
		return id
	}
}

func errText(err error) string {
	if err == nil {
		return ""
	}

	return err.Error()
}

func TestTitlesInListOrder(t *testing.T) {
	if got, want := sample.titles(), []string{"A", "B", "C"}; !slices.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestPick(t *testing.T) {
	tests := []struct {
		name    string
		numbers []string
		wantIDs []string
		wantErr string
	}{
		{"one", []string{"2"}, []string{"b1"}, ""},
		{"both sections in list order", []string{"3", "1"}, []string{"f1", "b2"}, ""},
		{"repeats count once", []string{"2", "2"}, []string{"b1"}, ""},
		{"not a number", []string{"x"}, nil, "invalid number: x"},
		{"zero", []string{"0"}, nil, "no such task: 0"},
		{"past the end", []string{"2", "9"}, nil, "no such task: 9"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := sample.pick(tt.numbers)

			if errText(err) != tt.wantErr {
				t.Fatalf("error %q, want %q", errText(err), tt.wantErr)
			}

			if !slices.Equal(got.ids(), tt.wantIDs) {
				t.Fatalf("ids %v, want %v", got.ids(), tt.wantIDs)
			}
		})
	}
}

func TestPickFocusOnly(t *testing.T) {
	got, err := sample.pickFocus([]string{"1"})

	if err != nil || len(got) != 1 || got[0].ID != "f1" {
		t.Fatalf("got %v, %v", got, err)
	}

	if _, err := sample.pickFocus([]string{"1", "2"}); errText(err) != "not in FOCUS: 2" {
		t.Fatalf("got %q", errText(err))
	}

	if _, err := sample.pickFocus([]string{"9"}); errText(err) != "no such task: 9" {
		t.Fatalf("got %q", errText(err))
	}
}

func TestPickBacklogOnly(t *testing.T) {
	got, err := sample.pickBacklog([]string{"3", "2"})

	if err != nil || len(got) != 2 || got[0].ID != "b1" || got[1].ID != "b2" {
		t.Fatalf("got %v, %v", got, err)
	}

	if _, err := sample.pickBacklog([]string{"2", "1"}); errText(err) != "not in BACKLOG: 1" {
		t.Fatalf("got %q", errText(err))
	}
}

func TestFindByID(t *testing.T) {
	tests := []struct {
		name    string
		ids     []string
		wantIDs []string
		wantErr string
	}{
		{"one", []string{"b1"}, []string{"b1"}, ""},
		{"both sections in list order", []string{"b2", "f1"}, []string{"f1", "b2"}, ""},
		{"repeats count once", []string{"b1", "b1"}, []string{"b1"}, ""},
		{"none", nil, nil, "no tasks given"},
		{"unknown", []string{"b1", "x"}, nil, "no such task: x"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := sample.find(tt.ids)

			if errText(err) != tt.wantErr {
				t.Fatalf("error %q, want %q", errText(err), tt.wantErr)
			}

			if !slices.Equal(got.ids(), tt.wantIDs) {
				t.Fatalf("ids %v, want %v", got.ids(), tt.wantIDs)
			}
		})
	}
}

func TestFindInOneSection(t *testing.T) {
	if got, err := sample.findFocus([]string{"f1"}); err != nil || !slices.Equal(got, sample.Focus) {
		t.Fatalf("got %v, %v", got, err)
	}

	if _, err := sample.findFocus([]string{"f1", "b1"}); errText(err) != "not in FOCUS: B" {
		t.Fatalf("got %q", errText(err))
	}

	if got, err := sample.findBacklog([]string{"b2", "b1"}); err != nil || !slices.Equal(got, sample.Backlog) {
		t.Fatalf("got %v, %v", got, err)
	}

	if _, err := sample.findBacklog([]string{"b1", "f1"}); errText(err) != "not in BACKLOG: A" {
		t.Fatalf("got %q", errText(err))
	}
}

func TestNormalizeTitle(t *testing.T) {
	if got, err := normalizeTitle("  Task A  "); got != "Task A" || err != nil {
		t.Fatalf("got %q, %v", got, err)
	}

	if _, err := normalizeTitle("  "); errText(err) != "title is empty" {
		t.Fatalf("got %q", errText(err))
	}

	for _, raw := range []string{"two\nlines", "two\rlines"} {
		if _, err := normalizeTitle(raw); errText(err) != "title has a line break" {
			t.Fatalf("%q: got %q", raw, errText(err))
		}
	}
}

func TestCurrent(t *testing.T) {
	moved := Open{Focus: []model.Focus{{ID: "b1", Title: "B2"}}, Backlog: sample.Backlog[1:]}
	got, err := moved.current(Open{Backlog: sample.Backlog})

	if err != nil || !slices.Equal(got.ids(), []string{"b1", "b2"}) || got.titles()[0] != "B2" {
		t.Fatalf("got %+v, %v", got, err)
	}

	if _, err := moved.current(sample); errText(err) != "no longer open: A" {
		t.Fatalf("got %q", errText(err))
	}
}
