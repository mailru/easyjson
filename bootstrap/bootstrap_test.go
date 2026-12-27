package bootstrap

import (
	"bytes"
	"io/ioutil"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/tools/imports"
)

func TestGeneratorRunFormattedWithGoimports(t *testing.T) {
	dir, err := os.MkdirTemp(".", "easyjson-goimports-test-*")
	if err != nil {
		t.Fatalf("os.MkdirTemp() error: %v", err)
	}
	t.Cleanup(func() {
		_ = os.RemoveAll(dir)
	})

	src := `package sample

import "time"

type Sample struct {
	Name string
	When *time.Time
}
`
	if err := ioutil.WriteFile(filepath.Join(dir, "sample.go"), []byte(src), 0644); err != nil {
		t.Fatalf("WriteFile(sample.go) error: %v", err)
	}

	outName := filepath.Join(dir, "sample_easyjson.go")
	g := &Generator{
		PkgPath: "github.com/mailru/easyjson/bootstrap/" + filepath.Base(dir),
		PkgName: "sample",
		Types:   []string{"Sample"},
		OutName: outName,
	}
	if err := g.Run(); err != nil {
		t.Fatalf("Generator.Run() error: %v", err)
	}

	got, err := ioutil.ReadFile(outName)
	if err != nil {
		t.Fatalf("ReadFile(%s) error: %v", outName, err)
	}

	want, err := imports.Process(outName, got, &imports.Options{
		FormatOnly: true,
		Comments:   true,
		TabIndent:  true,
		TabWidth:   8,
	})
	if err != nil {
		t.Fatalf("imports.Process() error: %v", err)
	}

	if !bytes.Equal(got, want) {
		t.Errorf("generated output differs from goimports output:\ngot:\n%s\nwant:\n%s", got, want)
	}

	wantImportBlock := "import (\n\tjson \"encoding/json\"\n\ttime \"time\"\n\n\teasyjson \"github.com/mailru/easyjson\"\n\tjlexer \"github.com/mailru/easyjson/jlexer\"\n\tjwriter \"github.com/mailru/easyjson/jwriter\"\n)"
	if !bytes.Contains(got, []byte(wantImportBlock)) {
		t.Errorf("expected imports to be grouped by goimports:\n%s", got)
	}
}
