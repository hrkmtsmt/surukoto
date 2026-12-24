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

func TestTitlesInListOrder(t *testing.T) {
	if got, want := sample.titles(), []string{"A", "B", "C"}; !slices.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}
