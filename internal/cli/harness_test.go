package cli

import (
	"bytes"
	"database/sql"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hrkmtsmt/surukoto/internal/view"
)

type harness struct {
	t               *testing.T
	dbPath          string
	clock           time.Time
	ticking         sync.Mutex
	stdin           string
	stdinIsTTY      bool
	stdoutIsTTY     bool
	editorOut       string
	editorIn        []string
	celebrated      int
	burned          int
	whileEditing    func()
	whileConfirming func()
}

// answer runs before the first byte is read, like another suru finishing while the prompt waits.
type answer struct {
	io.Reader
	before func()
}

func (a *answer) Read(p []byte) (int, error) {
	if a.before != nil {
		before := a.before
		a.before = nil
		before()
	}

	return a.Reader.Read(p)
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	return &harness{
		t:          t,
		dbPath:     filepath.Join(t.TempDir(), "data", "surukoto", "surukoto.db"),
		clock:      time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC),
		stdinIsTTY: true,
	}
}

func (h *harness) env(stdin io.Reader, stdout io.Writer) Env {
	return Env{
		Version:     "1.2.3",
		DBPath:      h.dbPath,
		Stdin:       stdin,
		Stdout:      stdout,
		StdinIsTTY:  h.stdinIsTTY,
		StdoutIsTTY: h.stdoutIsTTY,
		Now: func() time.Time {
			h.ticking.Lock()
			defer h.ticking.Unlock()
			h.clock = h.clock.Add(time.Minute)
			return h.clock
		},
		Editor: func(initial string) (string, error) {
			h.editorIn = append(h.editorIn, initial)

			if h.whileEditing != nil {
				h.whileEditing()
			}

			return h.editorOut, nil
		},
		Celebrate: func(io.Writer) { h.celebrated++ },
		Burn:      func(io.Writer, view.HandsFullError) { h.burned++ },
	}
}

func (h *harness) run(commandLine ...string) (string, error) {
	h.t.Helper()
	var out bytes.Buffer
	err := Run(commandLine, h.env(&answer{strings.NewReader(h.stdin), h.whileConfirming}, &out))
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

func (h *harness) list() string {
	h.t.Helper()
	return h.mustRun("list")
}

func (h *harness) wantList(want string) {
	h.t.Helper()

	if got := h.list(); got != want {
		h.t.Fatalf("list output:\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func (h *harness) seed(focus int, titles ...string) {
	h.t.Helper()

	for _, title := range titles {
		h.mustRun("add", title)
	}

	for i := 0; i < focus; i++ {
		h.mustRun("promote", fmt.Sprint(i+1))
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

func (h *harness) titles(table string) []string {
	h.t.Helper()
	rows, err := h.db().Query("SELECT title FROM " + table + " ORDER BY id")

	if err != nil {
		h.t.Fatal(err)
	}

	defer rows.Close()
	var titles []string

	for rows.Next() {
		var title string
		rows.Scan(&title)
		titles = append(titles, title)
	}

	return titles
}

func (h *harness) id(table, title string) string {
	h.t.Helper()
	var id string

	if err := h.db().QueryRow("SELECT id FROM "+table+" WHERE title = ?", title).Scan(&id); err != nil {
		h.t.Fatal(err)
	}

	return id
}

func (h *harness) wantTitles(table string, want ...string) {
	h.t.Helper()

	if got := h.titles(table); !slices.Equal(got, want) {
		h.t.Fatalf("%s holds %q, want %q", table, got, want)
	}
}
