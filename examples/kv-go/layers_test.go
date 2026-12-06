// The layer rules, checked by every `go test ./...`: which packages each layer may import, and that only
// cmd/kv does I/O. Go already rejects import cycles; this also rejects a skip or a sideways import.
package kv_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const module = "example.com/kv"

var mayImport = map[string][]string{
	"codec":   {},
	"store":   {},
	"session": {"codec", "store"},
	"cmd/kv":  {"codec", "session", "store"},
}

// Packages that touch the outside world; only cmd/kv may import them. Best effort: an import cannot show
// whether fmt is used to format a string or to print one, so fmt.Print below cmd/kv is left to review.
var ioPackages = []string{
	"bufio", "io", "io/fs", "os", "os/exec", "os/signal", "syscall", "log", "log/slog",
	"net", "net/http", "database/sql", "time", "math/rand", "math/rand/v2", "crypto/rand",
}

func TestLayers(t *testing.T) {
	for dir, allowed := range mayImport {
		for _, imp := range imports(t, dir) {
			if layer, ours := strings.CutPrefix(imp, module+"/"); ours && !slices.Contains(allowed, layer) {
				t.Errorf("%s imports %s; it may import only %v", dir, layer, allowed)
			}
			if dir != "cmd/kv" && slices.Contains(ioPackages, imp) {
				t.Errorf("%s imports %s; only cmd/kv does I/O", dir, imp)
			}
		}
	}
}

func TestEveryPackageHasALayerRule(t *testing.T) {
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		if dir := filepath.ToSlash(filepath.Dir(path)); mayImport[dir] == nil {
			t.Errorf("%s has no entry in mayImport; add its layer rule", dir)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func imports(t *testing.T, dir string) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, spec := range parsed.Imports {
			path, _ := strconv.Unquote(spec.Path.Value) // a parsed import path is always a valid literal
			out = append(out, path)
		}
	}
	return out
}
