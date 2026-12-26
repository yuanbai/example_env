// Command gomodulepublisher builds Go module archives and publishes them to a file proxy.
package main

import (
	"flag"
	"fmt"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

type paths []string

func (p *paths) String() string { return fmt.Sprint(*p) }

func (p *paths) Set(s string) error {
	*p = append(*p, s)
	return nil
}

func proxyURL(path string) string {
	u := url.URL{Scheme: "file", Path: filepath.ToSlash(path)}
	// Commas are valid URL path characters but separate entries in GOPROXY.
	return strings.ReplaceAll(u.String(), ",", "%2C")
}

func main() {
	log.SetFlags(0)
	if len(os.Args) < 2 {
		log.Fatal("expected pack, publish or check")
	}
	var err error
	switch os.Args[1] {
	case "pack":
		var p packOptions
		flags := flag.NewFlagSet("pack", flag.ExitOnError)
		flags.StringVar(&p.id.Path, "path", "", "Go package import path")
		flags.StringVar(&p.id.Version, "version", "", "canonical release version")
		flags.StringVar(&p.root, "root", "", "repository go.mod")
		flags.StringVar(&p.out, "out", "", "output directory")
		flags.Var(&p.deps, "dep", "direct module release directory")
		flags.Parse(os.Args[2:])
		err = pack(p, flags.Args())
	case "publish":
		if len(os.Args) < 4 {
			log.Fatal("usage: publish LOCAL_DIRECTORY RELEASE...")
		}
		err = publish(os.Args[2], os.Args[3:])
		if err == nil {
			fmt.Println("Local Go proxy:", proxyURL(os.Args[2]))
		}
	case "check":
		err = checkMajors(os.Args[2:])
	default:
		log.Fatalf("unknown command %q", os.Args[1])
	}
	if err != nil {
		log.Fatal(err)
	}
}
