package komence_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	maxFileLines     = 200
	maxFunctionLines = 20
)

// Files and functions stay small, without exception.
func TestFilesAndFunctionsStaySmall(t *testing.T) {
	err := filepath.WalkDir(".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || filepath.Ext(path) != ".go" {
			return err
		}
		if strings.HasSuffix(path, "_test.go") || strings.HasSuffix(path, ".gen.go") {
			return nil
		}
		checkSize(t, path)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func checkSize(t *testing.T, path string) {
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if lines := strings.Count(string(content), "\n"); lines > maxFileLines {
		t.Errorf("%s has %d lines, %d at most", path, lines, maxFileLines)
	}
	files := token.NewFileSet()
	parsed, err := parser.ParseFile(files, path, content, 0)
	if err != nil {
		t.Fatal(err)
	}
	ast.Inspect(parsed, func(node ast.Node) bool {
		if function, ok := node.(*ast.FuncDecl); ok && function.Body != nil {
			lines := files.Position(function.Body.End()).Line - files.Position(function.Body.Pos()).Line - 1
			if lines > maxFunctionLines {
				t.Errorf("%s: %s has %d lines, %d at most", path, function.Name.Name, lines, maxFunctionLines)
			}
		}
		return true
	})
}
