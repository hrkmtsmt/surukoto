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

func TestNormalizeTitle(t *testing.T) {
	if got, err := normalizeTitle("  Task A  "); got != "Task A" || err != nil {
		t.Fatalf("got %q, %v", got, err)
	}

	if _, err := normalizeTitle("  "); errText(err) != "title is empty" {
		t.Fatalf("got %q", errText(err))
	}
}
