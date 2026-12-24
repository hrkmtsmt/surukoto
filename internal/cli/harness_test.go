package cli

import (
	"bytes"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
)

type harness struct {
	t      *testing.T
	dbPath string
	stdin  string
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	return &harness{
		t:      t,
		dbPath: filepath.Join(t.TempDir(), "data", "surukoto", "surukoto.db"),
	}
}

func (h *harness) run(commandLine ...string) (string, error) {
	h.t.Helper()
	var out bytes.Buffer
	e := Env{
		DBPath: h.dbPath,
		Stdin:  strings.NewReader(h.stdin),
		Stdout: &out,
	}
	err := Run(commandLine, e)
	return out.String(), err
}

func (h *harness) mustRun(commandLine ...string) string {
	h.t.Helper()
	out, err := h.run(commandLine...)

	if err != nil {
		h.t.Fatalf("suru %s: unexpected error: %v", strings.Join(commandLine, " "), err)
	}

	return out
}

func (h *harness) wantErr(want string, commandLine ...string) {
	h.t.Helper()
	_, err := h.run(commandLine...)

	if err == nil {
		h.t.Fatalf("suru %s: expected error %q, got nil", strings.Join(commandLine, " "), want)
	}

	if err.Error() != want {
		h.t.Fatalf("suru %s: got error %q, want %q", strings.Join(commandLine, " "), err.Error(), want)
	}
}

func (h *harness) db() *sql.DB {
	h.t.Helper()
	db, err := sql.Open("sqlite", h.dbPath)

	if err != nil {
		h.t.Fatal(err)
	}

	h.t.Cleanup(func() { db.Close() })
	return db
}
