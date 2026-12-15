package room

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writePackage(t *testing.T, root, name, version, deps string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(root, "src"), 0755); err != nil { t.Fatal(err) }
	manifest := "[package]\nname = \"" + name + "\"\nversion = \"" + version + "\"\n\n[build]\nentry = \"src/main.dor\"\n\n[dependencies]\n" + deps
	if err := os.WriteFile(filepath.Join(root, "room.toml"), []byte(manifest), 0644); err != nil { t.Fatal(err) }
	if err := os.WriteFile(filepath.Join(root, "src", "main.dor"), []byte("behavior Test { state idle }\n"), 0644); err != nil { t.Fatal(err) }
}

func TestResolveWritesDeterministicLockfile(t *testing.T) {
	project := t.TempDir()
	deps := filepath.Join(project, ".room", "packages")
	writePackage(t, filepath.Join(deps, "base"), "base", "1.2.3", "")
	writePackage(t, project, "app", "0.1.0", "base = \"1.2.3\"\n")
	lock, err := Resolve(project)
	if err != nil { t.Fatal(err) }
	if len(lock.Packages) != 1 || lock.Packages[0].Name != "base" { t.Fatalf("unexpected lock entries: %#v", lock.Packages) }
	read, err := ReadLock(filepath.Join(project, "room.lock"))
	if err != nil { t.Fatal(err) }
	if read.Packages[0].Checksum == "" { t.Fatal("expected checksum in lockfile") }
	first, _ := os.ReadFile(filepath.Join(project, "room.lock"))
	if _, err := Resolve(project); err != nil { t.Fatal(err) }
	second, _ := os.ReadFile(filepath.Join(project, "room.lock"))
	if string(first) != string(second) { t.Fatal("lockfile output is not deterministic") }
}

func TestResolveRejectsMissingDependency(t *testing.T) {
	project := t.TempDir()
	writePackage(t, project, "app", "0.1.0", "missing = \"1.0.0\"\n")
	_, err := Resolve(project)
	if err == nil || !strings.Contains(err.Error(), "not installed") { t.Fatalf("expected missing dependency error, got %v", err) }
}

func TestResolveRejectsVersionMismatch(t *testing.T) {
	project := t.TempDir()
	writePackage(t, filepath.Join(project, ".room", "packages", "base"), "base", "1.2.3", "")
	writePackage(t, project, "app", "0.1.0", "base = \"2.0.0\"\n")
	_, err := Resolve(project)
	if err == nil || !strings.Contains(err.Error(), "installed version is 1.2.3") { t.Fatalf("expected version mismatch, got %v", err) }
}

func TestResolveDetectsDependencyCycle(t *testing.T) {
	project := t.TempDir()
	packages := filepath.Join(project, ".room", "packages")
	writePackage(t, filepath.Join(packages, "alpha"), "alpha", "1.0.0", "beta = \"1.0.0\"\n")
	writePackage(t, filepath.Join(packages, "beta"), "beta", "1.0.0", "alpha = \"1.0.0\"\n")
	writePackage(t, project, "app", "0.1.0", "alpha = \"1.0.0\"\n")
	_, err := Resolve(project)
	if err == nil || !strings.Contains(err.Error(), "cycle detected") { t.Fatalf("expected dependency cycle error, got %v", err) }
}
