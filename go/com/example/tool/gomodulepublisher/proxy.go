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

func (r release) install(repo string) error {
	escaped, err := module.EscapePath(r.id.Path)
	if err != nil {
		return err
	}
	dir := filepath.Join(repo, filepath.FromSlash(escaped), "@v")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	version := r.id.Version
	dest := filepath.Join(dir, version)
	for _, suffix := range []string{".mod", ".zip"} {
		content, err := os.ReadFile(r.base + suffix)
		if err != nil {
			return err
		}
		existing, err := os.ReadFile(dest + suffix)
		switch {
		case os.IsNotExist(err):
			if err := writeAtomic(dest+suffix, content); err != nil {
				return err
			}
		case err != nil:
			return err
		case !bytes.Equal(existing, content):
			return fmt.Errorf("%s: immutable release differs, bump the version", r.id.String())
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
	list := filepath.Join(dir, "list")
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
	fmt.Println(r.id.String())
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
	var releases []release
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
		releases = append(releases, r)
	}
	for _, r := range releases {
		if err := r.install(repo); err != nil {
			return err
		}
	}
	return nil
}
