package staticlint

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"
)

var ExitAnalyzer = &analysis.Analyzer{ //nolint:gochecknoglobals
	Name: "exitinmain",
	Doc:  "forbids direct os.Exit calls in main of package main",
	Run:  runExit,
}

func runExit(pass *analysis.Pass) (any, error) { //nolint:gocognit
	if pass.Pkg.Name() != "main" {
		return nil, nil //nolint:nilnil
	}

	for _, file := range pass.Files {
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || fn.Name.Name != "main" {
				continue
			}

			ast.Inspect(fn.Body, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr) //nolint:govet
				if !ok {
					return true
				}
				sel, ok := call.Fun.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				pkg, ok := sel.X.(*ast.Ident)
				if !ok || pkg.Name != "os" || sel.Sel.Name != "Exit" {
					return true
				}

				pass.Reportf(call.Pos(), "os.Exit must not be called in main")
				return true
			})
		}
	}
	return nil, nil //nolint:nilnil
}
