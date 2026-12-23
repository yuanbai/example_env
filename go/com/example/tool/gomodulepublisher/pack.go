package main

import (
	"bytes"
	"fmt"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/mod/modfile"
	"golang.org/x/mod/module"
	"golang.org/x/mod/semver"
	modzip "golang.org/x/mod/zip"
)

type packOptions struct {
	id        module.Version
	root, out string
	deps      paths
}

func readMod(path string) (*modfile.File, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	f, err := modfile.Parse(path, data, nil)
	if err != nil {
		return nil, err
	}
	if f.Module == nil || f.Go == nil {
		return nil, fmt.Errorf("%s needs module and go directives", path)
	}
	return f, nil
}

// Only the declared package's generated sources go into the zip. Dependencies
// contribute version requirements through their manifests, never source files.
func stage(dir string, srcs []string) (map[string]bool, error) {
	imports := map[string]bool{}
	var pkg string
	for _, src := range srcs {
		name := filepath.Base(src)
		if !strings.HasSuffix(name, ".pb.go") {
			return nil, fmt.Errorf("unexpected generated file %s", name)
		}
		data, err := os.ReadFile(src)
		if err != nil {
			return nil, err
		}
		f, err := parser.ParseFile(token.NewFileSet(), src, data, parser.ImportsOnly)
		if err != nil {
			return nil, err
		}
		if pkg != "" && pkg != f.Name.Name {
			return nil, fmt.Errorf("mixed packages %s and %s", pkg, f.Name.Name)
		}
		pkg = f.Name.Name
		for _, imp := range f.Imports {
			path, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				return nil, err
			}
			domain, _, _ := strings.Cut(path, "/")
			if strings.Contains(domain, ".") {
				imports[path] = true
			}
		}
		dest := filepath.Join(dir, name)
		if _, err := os.Stat(dest); !os.IsNotExist(err) {
			return nil, fmt.Errorf("duplicate source %s", name)
		}
		if err := os.WriteFile(dest, data, 0644); err != nil {
			return nil, err
		}
	}
	if pkg == "" {
		return nil, fmt.Errorf("missing generated sources")
	}
	return imports, nil
}

func manifest(p packOptions, imports map[string]bool) ([]byte, error) {
	root, err := readMod(p.root)
	if err != nil {
		return nil, err
	}
	var f modfile.File
	if err := f.AddModuleStmt(p.id.Path); err != nil {
		return nil, err
	}
	if err := f.AddGoStmt(root.Go.Version); err != nil {
		return nil, err
	}

	versions := map[string]string{}
	direct := map[string]bool{}
	require := func(m module.Version) {
		if semver.Compare(m.Version, versions[m.Path]) > 0 {
			versions[m.Path] = m.Version
		}
	}
	for _, dir := range p.deps {
		dep, err := readRelease(dir)
		if err != nil {
			return nil, err
		}
		if direct[dep.id.Path] || !imports[dep.id.Path] {
			return nil, fmt.Errorf("%s: duplicate or unused module dependency %s", p.id.Path, dep.id.Path)
		}
		delete(imports, dep.id.Path)
		direct[dep.id.Path] = true
		require(dep.id)
		for _, r := range dep.manifest.Require {
			require(r.Mod)
		}
	}

	// Pin only the runtime modules used by generated code. Never copy tools
	// such as protoc-gen-go-grpc or the packaging library into consumer modules.
	const grpc = "google.golang.org/grpc"
	const protobuf = "google.golang.org/protobuf"
	pins := map[string]module.Version{}
	for _, r := range root.Require {
		pins[r.Mod.Path] = r.Mod
	}
	for path := range imports {
		switch {
		case strings.HasPrefix(path, protobuf+"/"):
			direct[protobuf] = true
		case path == grpc || strings.HasPrefix(path, grpc+"/"):
			direct[grpc] = true
		default:
			return nil, fmt.Errorf("%s: undeclared module import %s", p.id.Path, path)
		}
	}
	for _, runtime := range []string{protobuf, grpc} {
		if !direct[runtime] {
			continue
		}
		pin, ok := pins[runtime]
		if !ok {
			return nil, fmt.Errorf("missing runtime pin for %s", runtime)
		}
		require(pin)
	}
	if direct[grpc] {
		// The gRPC transport imports these packages transitively.
		for _, path := range []string{"golang.org/x/net", "golang.org/x/sys", "golang.org/x/text", "google.golang.org/genproto/googleapis/rpc"} {
			pin, ok := pins[path]
			if !ok {
				return nil, fmt.Errorf("missing indirect runtime pin for %s", path)
			}
			require(pin)
		}
	}

	var paths []string
	for path := range versions {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	if err := checkMajors(append(paths, p.id.Path)); err != nil {
		return nil, err
	}
	for _, path := range paths {
		f.AddNewRequire(path, versions[path], !direct[path])
	}
	return f.Format()
}

func pack(p packOptions, srcs []string) error {
	if err := validateVersion(p.id); err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "proto-module-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	imports, err := stage(dir, srcs)
	if err != nil {
		return err
	}
	data, err := manifest(p, imports)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), data, 0644); err != nil {
		return err
	}
	var archive bytes.Buffer
	if err := modzip.CreateFromDir(&archive, p.id, dir); err != nil {
		return err
	}
	if err := os.MkdirAll(p.out, 0755); err != nil {
		return err
	}
	base := filepath.Join(p.out, p.id.Version)
	if err := os.WriteFile(base+".mod", data, 0644); err != nil {
		return err
	}
	return os.WriteFile(base+".zip", archive.Bytes(), 0644)
}
