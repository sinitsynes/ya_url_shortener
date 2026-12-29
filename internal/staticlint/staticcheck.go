package staticlint

import (
	"strings"

	"golang.org/x/tools/go/analysis"
	"honnef.co/go/tools/staticcheck"
)

func StaticCheck() []*analysis.Analyzer {
	checks := make([]*analysis.Analyzer, 0, len(staticcheck.Analyzers))
	for _, a := range staticcheck.Analyzers {
		if strings.HasPrefix(a.Analyzer.Name, "SA") || strings.HasPrefix(a.Analyzer.Name, "ST") {
			checks = append(checks, a.Analyzer)
		}
	}
	return checks
}
