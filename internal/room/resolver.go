package room

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type LockedPackage struct {
	Name string
	Version string
	Source string
	Checksum string
}

type Lockfile struct {
	Version int
	Packages []LockedPackage
}

func versionParts(v string) ([3]int, error) {
	var out [3]int
	v = strings.TrimPrefix(v, "v")
	parts := strings.Split(v, ".")
	if len(parts) != 3 { return out, fmt.Errorf("version %q must use major.minor.patch", v) }
	for i, part := range parts {
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 { return out, fmt.Errorf("invalid semantic version %q", v) }
		out[i] = n
	}
	return out, nil
}

func matchesVersion(want, got string) bool {
	if want == "*" { return true }
	a, errA := versionParts(want)
	b, errB := versionParts(got)
	if errA != nil || errB != nil { return want == got }
	return a == b
}

func packageChecksum(root string) (string, error) {
	var paths []string
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil { return err }
		rel, _ := filepath.Rel(root, path)
		if info.IsDir() && (rel == ".git" || rel == ".room" || rel == "build") { return filepath.SkipDir }
		if info.Mode().IsRegular() { paths = append(paths, path) }
		return nil
	})
	if err != nil { return "", err }
	sort.Strings(paths)
	h := sha256.New()
	for _, path := range paths {
		rel, _ := filepath.Rel(root, path)
		_, _ = fmt.Fprintf(h, "%s\x00", filepath.ToSlash(rel))
		data, err := os.ReadFile(path)
		if err != nil { return "", err }
		_, _ = h.Write(data)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func findInstalled(name, projectRoot string) (string, string, error) {
	cwd, err := os.Getwd()
	if err != nil { return "", "", err }
	roots := []string{filepath.Join(projectRoot, ".room", "packages")}
	home, homeErr := os.UserHomeDir()
	if homeErr == nil { roots = append(roots, filepath.Join(home, ".room", "packages")) }
	for _, root := range roots {
		candidate := filepath.Join(root, filepath.Base(name))
		m, dir, loadErr := Load(candidate)
		if loadErr == nil && m.Name == name { return dir, m.Version, nil }
	}
	return "", "", fmt.Errorf("dependency %q is not installed; install it with room install <package-directory>", name)
}

func Resolve(dir string) (*Lockfile, error) {
	manifest, rootDir, err := Load(dir)
	if err != nil { return nil, err }
	lock := &Lockfile{Version: 1}
	seen := map[string]bool{}
	visiting := map[string]bool{}
	var visit func(string, string, string) error
	visit = func(name, constraint, path string) error {
		if visiting[name] { return fmt.Errorf("dependency cycle detected at %q", name) }
		if seen[name] {
			for _, item := range lock.Packages {
				if item.Name == name && !matchesVersion(constraint, item.Version) {
					return fmt.Errorf("dependency %s requires %s but %s is already locked", name, constraint, item.Version)
				}
			}
			return nil
		}
		m, packageDir, err := Load(path)
		if err != nil { return fmt.Errorf("load dependency %s: %w", name, err) }
		if m.Name != name { return fmt.Errorf("dependency directory %s contains package %q, expected %q", path, m.Name, name) }
		if !matchesVersion(constraint, m.Version) { return fmt.Errorf("dependency %s requires %s, installed version is %s", name, constraint, m.Version) }
		visiting[name] = true
		deps := make([]string, 0, len(m.Dependencies))
		for dep := range m.Dependencies { deps = append(deps, dep) }
		sort.Strings(deps)
		for _, dep := range deps {
			depPath, _, findErr := findInstalled(dep, rootDir)
			if findErr != nil { return findErr }
			if err := visit(dep, m.Dependencies[dep], depPath); err != nil { return err }
		}
		delete(visiting, name)
		seen[name] = true
		sum, err := packageChecksum(packageDir)
		if err != nil { return err }
		rel, err := filepath.Rel(rootDir, packageDir)
		source := filepath.ToSlash(rel)
		if err != nil || strings.HasPrefix(source, "../") { source = "global:" + name }
		lock.Packages = append(lock.Packages, LockedPackage{Name: name, Version: m.Version, Source: source, Checksum: sum})
		return nil
	}
	names := make([]string, 0, len(manifest.Dependencies))
	for name := range manifest.Dependencies { names = append(names, name) }
	sort.Strings(names)
	for _, name := range names {
		path, _, err := findInstalled(name, rootDir)
		if err != nil { return nil, err }
		if err := visit(name, manifest.Dependencies[name], path); err != nil { return nil, err }
	}
	sort.Slice(lock.Packages, func(i, j int) bool { return lock.Packages[i].Name < lock.Packages[j].Name })
	if err := writeLock(filepath.Join(rootDir, "room.lock"), lock); err != nil { return nil, err }
	return lock, nil
}

func writeLock(path string, lock *Lockfile) error {
	var b strings.Builder
	fmt.Fprintf(&b, "lock-version = %d\n", lock.Version)
	for _, p := range lock.Packages {
		b.WriteString("\n[[package]]\n")
		fmt.Fprintf(&b, "name = %q\nversion = %q\nsource = %q\nchecksum = %q\n", p.Name, p.Version, p.Source, p.Checksum)
	}
	return os.WriteFile(path, []byte(b.String()), 0644)
}

func ReadLock(path string) (*Lockfile, error) {
	f, err := os.Open(path)
	if err != nil { return nil, err }
	defer f.Close()
	lock := &Lockfile{Version: 1}
	var current *LockedPackage
	s := bufio.NewScanner(f)
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		if line == "" || strings.HasPrefix(line, "#") { continue }
		if line == "[[package]]" { lock.Packages = append(lock.Packages, LockedPackage{}); current = &lock.Packages[len(lock.Packages)-1]; continue }
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 { return nil, fmt.Errorf("invalid lockfile line %q", line) }
		key, raw := strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
		if key == "lock-version" { n, e := strconv.Atoi(raw); if e != nil { return nil, e }; lock.Version = n; continue }
		if current == nil { return nil, fmt.Errorf("lockfile package field outside [[package]]") }
		value, e := strconv.Unquote(raw); if e != nil { return nil, e }
		switch key { case "name": current.Name = value; case "version": current.Version = value; case "source": current.Source = value; case "checksum": current.Checksum = value }
	}
	if err := s.Err(); err != nil { return nil, err }
	if lock.Version != 1 { return nil, fmt.Errorf("unsupported lockfile version %d", lock.Version) }
	for _, p := range lock.Packages { if p.Name == "" || p.Version == "" || p.Checksum == "" { return nil, fmt.Errorf("incomplete package entry in room.lock") } }
	return lock, nil
}
