package cli

import "testing"

func TestListEmpty(t *testing.T) {
	h := newHarness(t)
	h.wantList("No tasks.\n")
}
