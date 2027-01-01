package scripts

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// history is a throwaway repository for next-version to read.
type history struct {
	t   *testing.T
	dir string
}

func newHistory(t *testing.T) *history {
	t.Helper()
	h := &history{t: t, dir: t.TempDir()}
	h.git("init", "--quiet", "--initial-branch=main")
	return h
}

func (h *history) git(args ...string) {
	h.t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = h.dir
	cmd.Env = append(os.Environ(),
		"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=test@example.com",
	)

	if out, err := cmd.CombinedOutput(); err != nil {
		h.t.Fatalf("git %v: %v: %s", args, err, out)
	}
}

func (h *history) commit(file, message string) {
	h.t.Helper()
	path := filepath.Join(h.dir, file)

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		h.t.Fatal(err)
	}

	if err := os.WriteFile(path, []byte(message), 0o644); err != nil {
		h.t.Fatal(err)
	}

	h.git("add", "--all")
	h.git("commit", "--quiet", "--message", message)
}

func (h *history) wantNext(want string) {
	h.t.Helper()
	script, err := filepath.Abs("next-version")

	if err != nil {
		h.t.Fatal(err)
	}

	cmd := exec.Command("bash", script)
	cmd.Dir = h.dir
	out, err := cmd.CombinedOutput()

	if got := strings.TrimSpace(string(out)); err != nil || got != want {
		h.t.Fatalf("got %q, %v, want %q", got, err, want)
	}
}

func TestNextVersion(t *testing.T) {
	sinceTheLastRelease := []struct {
		name     string
		messages []string
		want     string
	}{
		{"given only chores and docs then nothing is released", []string{"chore: a", "docs: b\n\nfeat: c"}, ""},
		{"given several fixes then the patch goes up once", []string{"fix: a", "fix: b"}, "1.2.4"},
		{"given a security fix then the patch goes up", []string{"security: a"}, "1.2.4"},
		{"given a feature before a fix then the minor goes up", []string{"feat(mcp): a", "fix: b"}, "1.3.0"},
		{"given a type marked as breaking then the major goes up", []string{"refactor(mcp)!: a", "feat: b"}, "2.0.0"},
		{"given a breaking change footer then the major goes up", []string{"fix: a\n\nWhy.\n\nBREAKING CHANGE: b"}, "2.0.0"},
		{"given a release commit then the major goes up", []string{"release: a"}, "2.0.0"},
	}

	for _, tt := range sinceTheLastRelease {
		t.Run(tt.name, func(t *testing.T) {
			h := newHistory(t)
			h.commit("main.go", "feat: released already")
			h.git("tag", "v1.2.3")

			for _, message := range tt.messages {
				h.commit("main.go", message)
			}

			h.wantNext(tt.want)
		})
	}

	t.Run("given no release yet then counting starts from zero", func(t *testing.T) {
		h := newHistory(t)
		h.commit("main.go", "feat: a")
		h.wantNext("0.1.0")
	})

	t.Run("given a fix to files that do not ship then nothing is released", func(t *testing.T) {
		h := newHistory(t)
		h.commit(".github/workflows/ci.yml", "fix: a")
		h.wantNext("")
	})

	t.Run("given a merged pull request then its own commits count", func(t *testing.T) {
		h := newHistory(t)
		h.commit("main.go", "feat: a")
		h.git("tag", "v0.1.0")
		h.git("switch", "--quiet", "--create", "feature/b")
		h.commit("internal/cli/b.go", "feat: b")
		h.git("switch", "--quiet", "main")
		h.git("merge", "--quiet", "--no-ff", "--message", "Merge pull request #1 from hrkmtsmt/feature/b", "feature/b")
		h.wantNext("0.2.0")
	})

	t.Run("given two digit and prerelease tags then the highest full release is the base", func(t *testing.T) {
		h := newHistory(t)
		h.commit("main.go", "feat: a")
		h.git("tag", "v0.9.0")
		h.git("tag", "v0.10.0")
		h.git("tag", "v0.11.0-rc1")
		h.commit("main.go", "fix: b")
		h.wantNext("0.10.1")
	})
}
