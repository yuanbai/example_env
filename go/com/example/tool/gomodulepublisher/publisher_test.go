package main

import (
	"archive/zip"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func write(t *testing.T, path, body string) string {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0644); err != nil {
		t.Fatal(err)
	}
	return path
}

func contents(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func options(t *testing.T, name, version string) packOptions {
	t.Helper()
	p := packOptions{out: t.TempDir()}
	p.id.Path, p.id.Version = "example.com/schema/"+name, version
	p.root = write(t, filepath.Join(t.TempDir(), "go.mod"), `module example.com/build

go 1.27.5

require (
    google.golang.org/protobuf v1.36.12
    example.com/tool v1.0.0
)
`)
	return p
}

func build(t *testing.T, p packOptions, files ...string) string {
	t.Helper()
	if err := pack(p, files); err != nil {
		t.Fatal(err)
	}
	return p.out
}

func expectError(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("got %v, want error containing %q", err, want)
	}
}

func TestModuleBoundary(t *testing.T) {
	dir := t.TempDir()
	common := write(t, filepath.Join(dir, "common.pb.go"), `package commonpb
import "google.golang.org/protobuf/proto"`)
	a := write(t, filepath.Join(dir, "a.pb.go"), `package apb
import "example.com/schema/commonpb"`)
	extra := write(t, filepath.Join(dir, "extra.pb.go"), "package apb")
	c := options(t, "commonpb", "v1.2.0")
	p := options(t, "apb", "v1.4.0")
	expectError(t, pack(p, []string{a}), "undeclared module import")
	p.deps = paths{build(t, c, common)}
	expectError(t, pack(p, []string{extra}), "unused module dependency")
	build(t, p, extra, a)
	base := filepath.Join(p.out, p.id.Version)
	mod := contents(t, base+".mod")
	if !strings.Contains(mod, "example.com/schema/commonpb v1.2.0") ||
		!strings.Contains(mod, "google.golang.org/protobuf v1.36.12 // indirect") ||
		strings.Contains(mod, "example.com/tool") {
		t.Fatalf("unexpected manifest:\n%s", mod)
	}
	archive, err := zip.OpenReader(base + ".zip")
	if err != nil {
		t.Fatal(err)
	}
	defer archive.Close()
	var names []string
	for _, f := range archive.File {
		names = append(names, strings.TrimPrefix(f.Name, p.id.String()+"/"))
	}
	if !slices.Equal(names, []string{"a.pb.go", "extra.pb.go", "go.mod"}) {
		t.Fatalf("unexpected contents: %v", names)
	}
	// Changing the input order must preserve the archive, including metadata.
	p.out = t.TempDir()
	build(t, p, a, extra)
	if contents(t, base+".zip") != contents(t, filepath.Join(p.out, p.id.Version+".zip")) {
		t.Fatal("non-deterministic module zip")
	}
	write(t, base+".mod", mod+"\n")
	expectError(t, publish(t.TempDir(), []string{filepath.Dir(base)}), "archived go.mod differs")
}

func TestInvalidInput(t *testing.T) {
	p := options(t, "apb", "v1.0.0")
	a := write(t, filepath.Join(t.TempDir(), "a.pb.go"), "package apb")
	b := write(t, filepath.Join(t.TempDir(), "b.pb.go"), "package bpb")
	expectError(t, pack(p, nil), "missing generated sources")
	expectError(t, pack(p, []string{p.root}), "unexpected generated file")
	expectError(t, pack(p, []string{a, a}), "duplicate source")
	expectError(t, pack(p, []string{a, b}), "mixed packages")
	for _, version := range []string{"v1", "v1.0.0-rc.1", "1.2.3", "v2.0.0"} {
		p.id.Version = version
		if err := pack(p, []string{a}); err == nil {
			t.Errorf("accepted %q for %s", version, p.id.Path)
		}
	}
	expectError(t, checkMajors([]string{p.id.Path, p.id.Path + "/v2"}), "incompatible schema majors")
}

func TestImmutableLocalProxy(t *testing.T) {
	repo := t.TempDir()
	src := write(t, filepath.Join(t.TempDir(), "a.pb.go"), "package apb")
	p := options(t, "apb", "v1.10.0")
	dirs := []string{build(t, p, src), build(t, options(t, "apb", "v1.2.0"), src)}
	expectError(t, publish("https://example.com", dirs), "absolute local")
	expectError(t, publish(repo, []string{p.out, p.out}), "duplicate package ownership")
	if err := publish(repo, dirs); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(repo, p.id.Path, "@v")
	base := filepath.Join(dir, p.id.Version)
	before := contents(t, base+".info")
	var info metadata
	if err := json.Unmarshal([]byte(before), &info); err != nil || info.Version != p.id.Version || info.Time.IsZero() {
		t.Fatalf("bad release metadata: %s", before)
	}
	if err := publish(repo, dirs); err != nil {
		t.Fatal(err)
	}
	if contents(t, base+".info") != before || contents(t, filepath.Join(dir, "list")) != "v1.2.0\nv1.10.0\n" {
		t.Fatal("republishing changed metadata or version order")
	}
	changed := options(t, "apb", p.id.Version)
	write(t, src, "package apb\nconst Added = 1")
	expectError(t, publish(repo, []string{build(t, changed, src)}), "immutable release differs")
	if contents(t, base+".zip") != contents(t, filepath.Join(p.out, p.id.Version+".zip")) {
		t.Fatal("original release was overwritten")
	}
}
