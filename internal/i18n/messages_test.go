package i18n

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

func TestT(t *testing.T) {
	defer func(c map[string]map[string]string) { catalogs = c }(catalogs)
	catalogs = map[string]map[string]string{Serbian: {"%d images": "%d slika", "Close": "Zatvori"}}
	for _, c := range []struct {
		lang, msg string
		args      []any
		want      string
	}{
		{Serbian, "Close", nil, "Zatvori"},
		{English, "Close", nil, "Close"},
		{Serbian, "%d images", []any{5}, "5 slika"},
		{Serbian, "Not translated", nil, "Not translated"},
		{"", "Close", nil, "Close"},
	} {
		if got := T(c.lang, c.msg, c.args...); got != c.want {
			t.Errorf("T(%q, %q) = %q, want %q", c.lang, c.msg, got, c.want)
		}
	}
}

// messageCalls are the calls whose argument at the index is a message to
// translate: by package name and function, or by function alone within
// its own package.
var messageCalls = map[string]int{
	"i18n.T":           1,
	"i18n.Mark":        0,
	"apperr.New":       1,
	"apperr.Newf":      2,
	"apperr:New":       1,
	"apperr:Newf":      2,
	"onscreen:problem": 0,
	// Helpers that pass a message on to apperr.New.
	"main:collectionError":  1,
	"main:savedSearchError": 1,
	"main:pageText":         0,
	"main:trayText":         0,
}

// passOn are the calls that pass a message on, in a variable, to a call
// above; theirs is checked where it is written.
var passOn = map[string]bool{
	"apperr.go:i18n.T":                 true,
	"app_collections.go:apperr.New":    true,
	"app_saved_searches.go:apperr.New": true,
	"newer_database.go:i18n.T":         true,
	"tray.go:i18n.T":                   true,
	"onscreen.go:i18n.T":               true, // the names in the date
	"season.go:i18n.T":                 true, // the names of the seasons
}

// sourceMessages returns the messages the Go code passes to messageCalls,
// by message, with where they are used.
func sourceMessages(t *testing.T) map[string][]string {
	t.Helper()
	root := filepath.Join("..", "..")
	fset := token.NewFileSet()
	var files []*ast.File
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case "frontend", "node_modules", "build", ".git", "testdata":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}
		files = append(files, f)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	// String constants, by name, so a message may be a named constant.
	consts := map[string][]string{}
	for _, f := range files {
		for _, decl := range f.Decls {
			g, ok := decl.(*ast.GenDecl)
			if !ok || g.Tok != token.CONST {
				continue
			}
			for _, spec := range g.Specs {
				vs := spec.(*ast.ValueSpec)
				for i, name := range vs.Names {
					if i < len(vs.Values) {
						if s, ok := stringValue(vs.Values[i], nil); ok {
							consts[name.Name] = append(consts[name.Name], s)
						}
					}
				}
			}
		}
	}

	found := map[string][]string{}
	for _, f := range files {
		pkg := f.Name.Name
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			var name string
			switch fun := call.Fun.(type) {
			case *ast.SelectorExpr:
				if x, ok := fun.X.(*ast.Ident); ok {
					name = x.Name + "." + fun.Sel.Name
				}
			case *ast.Ident:
				name = pkg + ":" + fun.Name
			}
			index, ok := messageCalls[name]
			if !ok || index >= len(call.Args) {
				return true
			}
			pos := fset.Position(call.Pos()).String()
			values, ok := stringValues(call.Args[index], consts)
			if !ok && passOn[filepath.Base(fset.Position(call.Pos()).Filename)+":"+name] {
				return true
			}
			if !ok {
				t.Errorf("%s: the message of %s is not a constant string", pos, name)
				return true
			}
			for _, v := range values {
				found[v] = append(found[v], pos)
			}
			return true
		})
	}
	return found
}

// stringValues returns the possible values of a constant string
// expression.
func stringValues(e ast.Expr, consts map[string][]string) ([]string, bool) {
	if id, ok := e.(*ast.Ident); ok {
		v, ok := consts[id.Name]
		return v, ok
	}
	s, ok := stringValue(e, consts)
	return []string{s}, ok
}

func stringValue(e ast.Expr, consts map[string][]string) (string, bool) {
	switch e := e.(type) {
	case *ast.BasicLit:
		if e.Kind != token.STRING {
			return "", false
		}
		s, err := strconv.Unquote(e.Value)
		return s, err == nil
	case *ast.BinaryExpr:
		if e.Op != token.ADD {
			return "", false
		}
		a, ok1 := stringValue(e.X, consts)
		b, ok2 := stringValue(e.Y, consts)
		return a + b, ok1 && ok2
	case *ast.ParenExpr:
		return stringValue(e.X, consts)
	case *ast.Ident:
		if v := consts[e.Name]; len(v) == 1 {
			return v[0], true
		}
	}
	return "", false
}

func TestCatalogsCoverTheCode(t *testing.T) {
	found := sourceMessages(t)
	if len(found) < 50 {
		t.Fatalf("only %d messages found; is the source scanned?", len(found))
	}
	for lang, catalog := range catalogs {
		var missing []string
		for msg, where := range found {
			if _, ok := catalog[msg]; !ok {
				missing = append(missing, where[0]+": "+strconv.Quote(msg))
			}
		}
		sort.Strings(missing)
		for _, m := range missing {
			t.Errorf("%s: no translation for %s", lang, m)
		}
		for msg := range catalog {
			if _, ok := found[msg]; !ok {
				t.Errorf("%s: %q is translated but no longer used", lang, msg)
			}
		}
	}
}

func TestTranslationsKeepTheVerbs(t *testing.T) {
	for lang, catalog := range catalogs {
		for msg, tr := range catalog {
			if verbs(msg) != verbs(tr) {
				t.Errorf("%s: %q has the verbs %q, its translation %q", lang, msg, verbs(msg), verbs(tr))
			}
		}
	}
}

// verbs lists the fmt verbs of a message, such as "%d %s".
func verbs(s string) string {
	var out []string
	for i := 0; i < len(s)-1; i++ {
		if s[i] == '%' {
			out = append(out, s[i:i+2])
			i++
		}
	}
	return strings.Join(out, " ")
}
