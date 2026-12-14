package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func readManifest(t *testing.T) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "deploy", "teams", "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestHostValidated(t *testing.T) {
	m := readManifest(t)
	for _, bad := range []string{"", "localhost", "https://jam.example.com", "jam.example.com/", "jam.example.com:8443",
		"*.example.com", "Jam.Example.com", "jam..example.com", "-jam.example.com", "jam.example.com\"", "jam example.com", "jam.example.1"} {
		if _, err := build(m, bad); err == nil {
			t.Errorf("%q: accepted", bad)
		}
	}
}

func TestPackage(t *testing.T) {
	pkg, err := build(readManifest(t), "jam.example.com")
	if err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(pkg), int64(len(pkg)))
	if err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{}
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		files[f.Name], _ = io.ReadAll(rc)
		rc.Close()
	}
	if len(files) != 3 {
		t.Fatalf("files = %d", len(files))
	}
	var m struct {
		ManifestVersion string   `json:"manifestVersion"`
		ValidDomains    []string `json:"validDomains"`
		Icons           struct{ Color, Outline string }
		StaticTabs      []struct {
			ContentURL string   `json:"contentUrl"`
			Scopes     []string `json:"scopes"`
		} `json:"staticTabs"`
	}
	if err := json.Unmarshal(files["manifest.json"], &m); err != nil {
		t.Fatal(err)
	}
	if len(m.ValidDomains) != 1 || m.ValidDomains[0] != "jam.example.com" {
		t.Errorf("validDomains = %v", m.ValidDomains)
	}
	if len(m.StaticTabs) == 0 {
		t.Fatal("no static tabs")
	}
	for _, tab := range m.StaticTabs {
		if tab.ContentURL != "https://jam.example.com/" {
			t.Errorf("contentUrl = %q", tab.ContentURL)
		}
	}
	sizes := map[string]int{m.Icons.Color: 192, m.Icons.Outline: 32}
	for name, size := range sizes {
		img, err := png.Decode(bytes.NewReader(files[name]))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if b := img.Bounds(); b.Dx() != size || b.Dy() != size {
			t.Errorf("%s is %v, want %dx%d", name, b, size, size)
		}
	}
	// The outline icon is white on transparency only.
	img, _ := png.Decode(bytes.NewReader(files[m.Icons.Outline]))
	for y := 0; y < 32; y++ {
		for x := 0; x < 32; x++ {
			r, g, b, a := img.At(x, y).RGBA()
			if a != 0 && (r != 0xffff || g != 0xffff || b != 0xffff || a != 0xffff) {
				t.Fatalf("outline pixel %d,%d not white or clear", x, y)
			}
		}
	}
}

// TestCommittedIcons keeps deploy/teams/*.png equal to what the tool draws
// (make teams-icons rewrites them).
func TestCommittedIcons(t *testing.T) {
	files, err := iconFiles()
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range files {
		got, err := os.ReadFile(filepath.Join("..", "..", "deploy", "teams", name))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s differs from the drawn icon; run make teams-icons", name)
		}
	}
}
