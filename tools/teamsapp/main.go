// Command teamsapp builds the Microsoft Teams app package (deploy/teams):
// the manifest with the public hostname filled in, plus the two icons, zipped
// for sideloading.
//
//	go run ./tools/teamsapp -host scrumjam.example.com -out bin/scrumjam-teams.zip
//
// With -icons DIR it only (re)draws color.png and outline.png into DIR.
package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "teamsapp:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("teamsapp", flag.ContinueOnError)
	host := fs.String("host", "", "public hostname, e.g. scrumjam.example.com")
	src := fs.String("src", "deploy/teams", "folder holding manifest.json")
	out := fs.String("out", "bin/scrumjam-teams.zip", "package to write")
	icons := fs.String("icons", "", "only write the icons into this folder")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *icons != "" {
		files, err := iconFiles()
		if err != nil {
			return err
		}
		for name, b := range files {
			if err := os.WriteFile(filepath.Join(*icons, name), b, 0o644); err != nil {
				return err
			}
		}
		return nil
	}
	manifest, err := os.ReadFile(filepath.Join(*src, "manifest.json"))
	if err != nil {
		return err
	}
	pkg, err := build(manifest, *host)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(*out, pkg, 0o644); err != nil {
		return err
	}
	fmt.Println("wrote", *out)
	return nil
}

// hostname is a public DNS name: lower-case labels of letters, digits and
// inner hyphens, at least two of them. No scheme, port, path or wildcard.
var hostname = regexp.MustCompile(`^([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z][a-z0-9-]{0,61}[a-z0-9]$`)

const placeholder = "{{HOST}}"

// fill puts host into the manifest and checks the result is JSON.
func fill(manifest []byte, host string) ([]byte, error) {
	if !hostname.MatchString(host) || len(host) > 253 {
		return nil, errors.New("-host must be a public hostname such as scrumjam.example.com (no https://, port or path)")
	}
	if !bytes.Contains(manifest, []byte(placeholder)) {
		return nil, errors.New("manifest has no " + placeholder + " placeholder")
	}
	filled := bytes.ReplaceAll(manifest, []byte(placeholder), []byte(host))
	if bytes.Contains(filled, []byte("{{")) {
		return nil, errors.New("manifest has an unknown placeholder")
	}
	var m map[string]any
	if err := json.Unmarshal(filled, &m); err != nil {
		return nil, fmt.Errorf("manifest: %w", err)
	}
	return filled, nil
}

// build returns the zipped package: manifest.json, color.png, outline.png at
// the root, as Teams expects.
func build(manifest []byte, host string) ([]byte, error) {
	filled, err := fill(manifest, host)
	if err != nil {
		return nil, err
	}
	files, err := iconFiles()
	if err != nil {
		return nil, err
	}
	files["manifest.json"] = filled
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	stamp := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC) // same bytes every build
	for _, name := range []string{"manifest.json", "color.png", "outline.png"} {
		w, err := zw.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate, Modified: stamp})
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(files[name]); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// iconFiles draws both icons as PNG files.
func iconFiles() (map[string][]byte, error) {
	files := map[string][]byte{}
	for name, img := range map[string]func() []byte{"color.png": colorIcon, "outline.png": outlineIcon} {
		b := img()
		if len(b) == 0 {
			return nil, errors.New("could not draw " + strings.TrimSuffix(name, ".png"))
		}
		files[name] = b
	}
	return files, nil
}
