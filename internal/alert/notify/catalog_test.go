package notify

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// messageTexts collects the texts that are translated: arguments of T and F, labels that helpers translate, and tables of texts.
func messageTexts(t *testing.T) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, dir := range []string{".", "..", "../../security", "../../telegrambot"} {
		files, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range files {
			if !strings.HasSuffix(f.Name(), ".go") || strings.HasSuffix(f.Name(), "_test.go") {
				continue
			}
			path := filepath.Join(dir, f.Name())
			file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			text := func(e ast.Expr) {
				if l, ok := e.(*ast.BasicLit); ok && l.Kind == token.STRING {
					if s, err := strconv.Unquote(l.Value); err == nil && s != "" {
						out[s] = path
					}
				}
			}
			ast.Inspect(file, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.CallExpr:
					switch f := x.Fun.(type) {
					case *ast.SelectorExpr:
						if (f.Sel.Name == "T" || f.Sel.Name == "F") && len(x.Args) > 0 {
							text(x.Args[0])
						}
						if f.Sel.Name == "farewell" {
							text(x.Args[4])
						}
					case *ast.Ident: // the lines of a message
						if f.Name == "add" && len(x.Args) == 2 && slices.Contains([]string{"telegram.go", "email.go", "notices.go"}, filepath.Base(path)) {
							text(x.Args[0])
						}
					}
				case *ast.ValueSpec:
					if len(x.Names) == 1 && slices.Contains([]string{"protectionTexts", "raisedTexts"}, x.Names[0].Name) {
						for _, e := range x.Values[0].(*ast.CompositeLit).Elts {
							text(e.(*ast.KeyValueExpr).Value)
						}
					}
				case *ast.CompositeLit:
					if s, ok := x.Type.(*ast.SelectorExpr); ok && s.Sel.Name == "MessageButton" {
						for _, e := range x.Elts {
							if kv, ok := e.(*ast.KeyValueExpr); ok && kv.Key.(*ast.Ident).Name == "Label" {
								text(kv.Value)
							}
						}
					}
				case *ast.AssignStmt: // texts that are chosen first and translated after
					for i, l := range x.Lhs {
						if id, ok := l.(*ast.Ident); ok && i < len(x.Rhs) && slices.Contains([]string{"format", "none", "some"}, id.Name) {
							text(x.Rhs[i])
						}
					}
				}
				return true
			})
		}
	}
	return out
}

var verbs = regexp.MustCompile(`%(\[\d\])?[sdq%]`)

// Every text has a translation that fills in the same things, and no translation is left of a text that is gone.
func TestCatalog(t *testing.T) {
	texts := messageTexts(t)
	if len(texts) < 100 {
		t.Fatalf("only %d texts found", len(texts))
	}
	// Names and abbreviations that are the same in both.
	same := []string{"SSH", "%s (%s)"}
	for s, path := range texts {
		tr, ok := turkish[s]
		if !ok {
			if !slices.Contains(same, s) {
				t.Errorf("%s: no translation of %q", path, s)
			}
			continue
		}
		a, b := verbs.FindAllString(s, -1), verbs.FindAllString(tr, -1)
		if strings.Contains(tr, "%[") { // in another order
			slices.Sort(b)
			if b = slices.Compact(b); len(a) != len(b) {
				t.Errorf("%q fills in %v and %q %v", s, a, tr, b)
			}
		} else if !slices.Equal(a, b) {
			t.Errorf("%q fills in %v and %q %v", s, a, tr, b)
		}
	}
	for s := range turkish {
		if _, ok := texts[s]; !ok {
			t.Errorf("%q is translated and nobody says it", s)
		}
	}
}
