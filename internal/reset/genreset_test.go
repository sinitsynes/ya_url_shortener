package reset_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sinitsynes/ya_url_shortener/internal/reset"
)

func TestGenerate(t *testing.T) {
	dir := t.TempDir()

	if err := os.WriteFile(
		filepath.Join(dir, "go.mod"),
		[]byte("module example.com/demo\n\ngo 1.22\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	src := `package demo

// generate:reset
type Sample struct {
	Name   string
	Age    int
	Active bool
	Tags   []string
	Meta   map[string]int
	Child  *Child
	Nested Child
}

// generate:reset
type Child struct {
	Value int
}
`
	if err := os.WriteFile(filepath.Join(dir, "sample.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Chdir(dir)

	if errGenerate := reset.Generate("."); errGenerate != nil {
		t.Fatal(errGenerate)
	}

	data, err := os.ReadFile(filepath.Join(dir, "reset.gen.go"))
	if err != nil {
		t.Fatal(err)
	}
	got := string(data)

	checks := []string{
		"func (s *Sample) Reset()",
		`s.Name = ""`,
		"s.Age = 0",
		"s.Active = false",
		"s.Tags = s.Tags[:0]",
		"clear(s.Meta)",
		"if s.Child != nil",
		"s.Child.Reset()",
		"s.Nested.Reset()",
		"func (c *Child) Reset()",
		"c.Value = 0",
	}
	for _, want := range checks {
		if !strings.Contains(got, want) {
			t.Fatalf("generated code missing %q:\n%s", want, got)
		}
	}
}
