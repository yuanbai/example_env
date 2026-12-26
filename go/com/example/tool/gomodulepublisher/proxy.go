package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"golang.org/x/mod/modfile"
	"golang.org/x/mod/module"
	"golang.org/x/mod/semver"
	modzip "golang.org/x/mod/zip"
)

type release struct {
	id       module.Version
	manifest *modfile.File
	base     string
}

func validateVersion(m module.Version) error {
	if err := module.Check(m.Path, m.Version); err != nil {
		return err
	}
	if semver.Canonical(m.Version) != m.Version || semver.Prerelease(m.Version) != "" {
		return fmt.Errorf("%s: expected a canonical stable version", m)
	}
	return nil
}

// Different Go import paths do not isolate duplicate Protobuf registrations.
// Apply this check to a consumer's selected modules, not the entire proxy.
func checkMajors(paths []string) error {
	seen := map[string]string{}
	for _, path := range paths {
		base, _, ok := module.SplitPathVersion(path)
		if !ok {
			return fmt.Errorf("invalid module path: %s", path)
		}
		if prev, ok := seen[base]; ok && prev != path {
			return fmt.Errorf("incompatible schema majors: %s and %s", prev, path)
		}
		seen[base] = path
	}
	return nil
}

func readRelease(dir string) (release, error) {
	var r release
	files, err := os.ReadDir(dir)
	if err != nil {
		return r, err
	}
	if len(files) != 2 || !strings.HasSuffix(files[0].Name(), ".mod") ||
		files[1].Name() != strings.TrimSuffix(files[0].Name(), ".mod")+".zip" {
		return r, fmt.Errorf("%s: expected a single .mod and .zip pair", dir)
	}
	version := strings.TrimSuffix(files[0].Name(), ".mod")
	r.base = filepath.Join(dir, version)
	r.manifest, err = readMod(r.base + ".mod")
	if err != nil {
		return r, err
	}
	r.id = module.Version{Path: r.manifest.Module.Mod.Path, Version: version}
	return r, validateVersion(r.id)
}

func (r release) validateZip() error {
	path := r.base + ".zip"
	if _, err := modzip.CheckZip(r.id, path); err != nil {
		return err
	}
	reader, err := zip.OpenReader(path)
	if err != nil {
		return err
	}
	defer reader.Close()
	f, err := reader.Open(r.id.String() + "/go.mod")
	if err != nil {
		return err
	}
	defer f.Close()
	zipped, err := io.ReadAll(f)
	if err != nil {
		return err
	}
	mod, err := os.ReadFile(r.base + ".mod")
	if err != nil {
		return err
	}
	if !bytes.Equal(zipped, mod) {
		return fmt.Errorf("%s: archived go.mod differs from .mod", r.id.String())
	}
	return nil
}

func writeAtomic(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".publishing-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, writeErr := f.Write(data)
	closeErr := f.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}

type metadata struct {
	Version string
	Time    time.Time
}

type installation struct {
	release
	dir     string
	missing []string
}

// Check every immutable file in the batch under the proxy lock before any
// release becomes visible. Keep only paths in memory between the two passes.
func (r release) prepare(repo string) (installation, error) {
	escaped, err := module.EscapePath(r.id.Path)
	if err != nil {
		return installation{}, err
	}
	plan := installation{release: r, dir: filepath.Join(repo, filepath.FromSlash(escaped), "@v")}
	dest := filepath.Join(plan.dir, r.id.Version)
	for _, suffix := range []string{".mod", ".zip"} {
		existing, err := os.ReadFile(dest + suffix)
		if os.IsNotExist(err) {
			plan.missing = append(plan.missing, suffix)
			continue
		}
		if err != nil {
			return installation{}, err
		}
		content, err := os.ReadFile(r.base + suffix)
		if err != nil {
			return installation{}, err
		}
		if !bytes.Equal(existing, content) {
			return installation{}, fmt.Errorf("%s: immutable release differs, bump the version", r.id.String())
		}
	}
	return plan, nil
}

func (p installation) install() error {
	if err := os.MkdirAll(p.dir, 0755); err != nil {
		return err
	}
	version := p.id.Version
	dest := filepath.Join(p.dir, version)
	for _, suffix := range p.missing {
		content, err := os.ReadFile(p.base + suffix)
		if err != nil {
			return err
		}
		if err := writeAtomic(dest+suffix, content); err != nil {
			return err
		}
	}
	if _, err := os.Stat(dest + ".info"); os.IsNotExist(err) {
		data, err := json.Marshal(metadata{version, time.Now().UTC()})
		if err != nil {
			return err
		}
		if err := writeAtomic(dest+".info", data); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}
	// Advertise the release only after all three files exist.
	list := filepath.Join(p.dir, "list")
	data, err := os.ReadFile(list)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	versions := strings.Fields(string(data))
	if !slices.Contains(versions, version) {
		versions = append(versions, version)
		semver.Sort(versions)
		if err := writeAtomic(list, []byte(strings.Join(versions, "\n")+"\n")); err != nil {
			return err
		}
	}
	fmt.Println(p.id.String())
	return nil
}

func publish(repo string, dirs []string) error {
	if !filepath.IsAbs(repo) {
		return fmt.Errorf("expected an absolute local proxy directory")
	}
	if err := os.MkdirAll(repo, 0755); err != nil {
		return err
	}
	lock := filepath.Join(repo, ".publish-lock")
	if err := os.Mkdir(lock, 0700); err != nil {
		return fmt.Errorf("locking local proxy: %w", err)
	}
	defer os.Remove(lock)

	seen := map[module.Version]bool{}
	var plans []installation
	for _, dir := range dirs {
		r, err := readRelease(dir)
		if err != nil {
			return err
		}
		if seen[r.id] {
			return fmt.Errorf("duplicate package ownership: %s", r.id.String())
		}
		seen[r.id] = true
		if err := r.validateZip(); err != nil {
			return err
		}
		plan, err := r.prepare(repo)
		if err != nil {
			return err
		}
		plans = append(plans, plan)
	}
	for _, plan := range plans {
		if err := plan.install(); err != nil {
			return err
		}
	}
	return nil
}
