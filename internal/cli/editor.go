package cli

import (
	"os"
	"os/exec"
	"strings"
)

const (
	addTemplate  = "\n# Enter task titles, one per line.\n# Lines starting with '# ' are ignored. An empty file aborts.\n"
	editTemplate = "\n\n# Enter the new title on the first line.\n# Lines starting with '# ' are ignored. An empty file aborts.\n"
)

func OpenEditor(initial string) (string, error) {
	f, err := os.CreateTemp("", "surukoto-*.txt")

	if err != nil {
		return "", err
	}

	defer os.Remove(f.Name())

	if _, err := f.WriteString(initial); err != nil {
		f.Close()
		return "", err
	}

	if err := f.Close(); err != nil {
		return "", err
	}

	cmd := exec.Command("sh", "-c", editorCommand(os.Getenv)+` "$1"`, "sh", f.Name())
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr

	if err := cmd.Run(); err != nil {
		return "", err
	}

	b, err := os.ReadFile(f.Name())
	return string(b), err
}

func editorCommand(getenv func(string) string) string {
	if e := strings.TrimSpace(getenv("EDITOR")); e != "" {
		return e
	}

	return "vim"
}

func parseLines(text string) []string {
	var lines []string

	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)

		if line == "" || line == "#" || strings.HasPrefix(line, "# ") {
			continue
		}

		lines = append(lines, line)
	}

	return lines
}
