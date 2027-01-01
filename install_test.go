package main

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const fakeSuru = "#!/bin/sh\necho installed\n"

// installer runs install.sh against a release on disk, with curl and uname replaced.
type installer struct {
	t       *testing.T
	home    string
	release string
	tools   string
	env     []string
}

func newInstaller(t *testing.T, system, machine string) *installer {
	t.Helper()
	i := &installer{t: t, home: t.TempDir(), release: t.TempDir(), tools: t.TempDir()}
	i.tool("uname", fmt.Sprintf(`case "$1" in -s) echo %s ;; -m) echo %s ;; esac`, system, machine))
	i.tool("curl", fmt.Sprintf(`[ "$1 $2" = "-fsSL -o" ] || exit 2
echo "$4" >> %[1]s/urls
cp "%[1]s/${4##*/}" "$3"`, i.release))
	return i
}

func (i *installer) tool(name, script string) {
	i.t.Helper()
	i.write(filepath.Join(i.tools, name), "#!/bin/sh\n"+script+"\n", 0o755)
}

func (i *installer) write(path, content string, mode os.FileMode) {
	i.t.Helper()

	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		i.t.Fatal(err)
	}
}

func (i *installer) publish(archive string) {
	i.t.Helper()
	path := filepath.Join(i.release, archive)
	f, err := os.Create(path)

	if err != nil {
		i.t.Fatal(err)
	}

	zipped := gzip.NewWriter(f)
	files := tar.NewWriter(zipped)
	files.WriteHeader(&tar.Header{Name: "suru", Mode: 0o755, Size: int64(len(fakeSuru))})
	files.Write([]byte(fakeSuru))
	files.Close()
	zipped.Close()
	f.Close()
	content, err := os.ReadFile(path)

	if err != nil {
		i.t.Fatal(err)
	}

	i.write(filepath.Join(i.release, "checksums.txt"), fmt.Sprintf("%064d  other.tar.gz\n%x  %s\n", 0, sha256.Sum256(content), archive), 0o644)
}

func (i *installer) run() (string, error) {
	i.t.Helper()
	cmd := exec.Command("sh", "install.sh")
	cmd.Env = append([]string{"HOME=" + i.home, "TMPDIR=" + i.t.TempDir(), "PATH=" + i.tools + ":" + os.Getenv("PATH")}, i.env...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func (i *installer) wantInstalled(path string) {
	i.t.Helper()
	out, err := exec.Command(path).Output()

	if err != nil || string(out) != "installed\n" {
		i.t.Fatalf("%s: got %q, %v", path, out, err)
	}
}

func (i *installer) wantFailure(want string) {
	i.t.Helper()
	out, err := i.run()

	if err == nil || !strings.Contains(out, want) {
		i.t.Fatalf("got %q, %v, want a failure with %q", out, err, want)
	}

	if _, err := os.Stat(filepath.Join(i.home, ".local", "bin", "suru")); err == nil {
		i.t.Fatal("suru was installed after a failure")
	}
}

func TestInstallPicksTheArchiveForThePlatform(t *testing.T) {
	tests := []struct{ system, machine, archive string }{
		{"Darwin", "arm64", "surukoto_darwin_arm64.tar.gz"},
		{"Darwin", "x86_64", "surukoto_darwin_amd64.tar.gz"},
		{"Linux", "aarch64", "surukoto_linux_arm64.tar.gz"},
		{"Linux", "x86_64", "surukoto_linux_amd64.tar.gz"},
	}

	for _, tt := range tests {
		t.Run(tt.system+" "+tt.machine, func(t *testing.T) {
			i := newInstaller(t, tt.system, tt.machine)
			i.publish(tt.archive)

			if out, err := i.run(); err != nil {
				t.Fatalf("%v: %s", err, out)
			}

			i.wantInstalled(filepath.Join(i.home, ".local", "bin", "suru"))
			urls, _ := os.ReadFile(filepath.Join(i.release, "urls"))

			if want := "https://github.com/hrkmtsmt/surukoto/releases/latest/download/" + tt.archive + "\n"; !strings.Contains(string(urls), want) {
				t.Fatalf("downloaded %q, want %q", urls, want)
			}
		})
	}
}

func TestInstallReplacesAnOldVersionInAChosenDirectory(t *testing.T) {
	i := newInstaller(t, "Linux", "x86_64")
	i.publish("surukoto_linux_amd64.tar.gz")
	dir := filepath.Join(t.TempDir(), "my tools")
	os.Mkdir(dir, 0o755)
	i.write(filepath.Join(dir, "suru"), "old", 0o755)
	i.env = []string{"SURUKOTO_INSTALL_DIR=" + dir}

	if out, err := i.run(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}

	i.wantInstalled(filepath.Join(dir, "suru"))
}

func TestInstallTellsWhenTheDirectoryIsNotInPath(t *testing.T) {
	const notice = "is not in your PATH"
	i := newInstaller(t, "Linux", "x86_64")
	i.publish("surukoto_linux_amd64.tar.gz")

	if out, err := i.run(); err != nil || !strings.Contains(out, notice) {
		t.Fatalf("got %q, %v, want the PATH notice", out, err)
	}

	i.env = []string{"SURUKOTO_INSTALL_DIR=" + i.tools}

	if out, err := i.run(); err != nil || strings.Contains(out, notice) {
		t.Fatalf("got %q, %v, want no PATH notice", out, err)
	}
}

func TestInstallRejectsABadDownload(t *testing.T) {
	i := newInstaller(t, "Linux", "x86_64")
	i.publish("surukoto_linux_amd64.tar.gz")
	i.write(filepath.Join(i.release, "surukoto_linux_amd64.tar.gz"), "tampered", 0o644)
	i.wantFailure("checksum does not match")
	i.write(filepath.Join(i.release, "checksums.txt"), "", 0o644)
	i.wantFailure("checksum does not match")
}

func TestInstallFailsWithoutARelease(t *testing.T) {
	newInstaller(t, "Linux", "x86_64").wantFailure("could not download")
}

func TestInstallRejectsAnUnsupportedPlatform(t *testing.T) {
	newInstaller(t, "MINGW64_NT", "x86_64").wantFailure("unsupported OS: MINGW64_NT")
	newInstaller(t, "Linux", "riscv64").wantFailure("unsupported CPU: riscv64")
}
