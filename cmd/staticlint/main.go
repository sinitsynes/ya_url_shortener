package main

import (
	"github.com/kisielk/errcheck/errcheck"
	"github.com/sinitsynes/ya_url_shortener/internal/staticlint"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/multichecker"
)

func main() {
	checks := make([]*analysis.Analyzer, 0)
	checks = append(checks, staticlint.Multichecker()...)
	checks = append(checks, staticlint.StaticCheck()...)
	checks = append(checks, staticlint.ExitAnalyzer)
	checks = append(checks, errcheck.Analyzer)
	multichecker.Main(checks...)
}
