package config

import (
	"bufio"
	"fmt"
	"strings"

	"github.com/samber/lo"
	"gopkg.in/yaml.v3"

	"urus.city/projects/hardware/common/go/errctx"
)

// FormatError makes a pretily formatted error message from an error returned by
// Parser (with error context and stuff).
// Normally, maxFrames=1 is enough.
func FormatError(err error, filename string, maxFrames int) string {
	if err == nil {
		return ""
	}

	res := ""
	spannedErrors := errctx.SpansByContext[*ErrorContext](err)
	descrs := []string{}

	ln := len(spannedErrors)
	takeItems := len(spannedErrors)
	if maxFrames > 0 {
		takeItems = lo.Min([]int{maxFrames, ln})
	}

	spannedErrors = spannedErrors[ln-takeItems:]

	for _, err := range spannedErrors {
		res += fmt.Sprintf("ERROR: %v\n", err.Error)
		if err.Context != nil {
			descrs = append(descrs, err.Context.ShortDescription)
			descrsStr := strings.Join(descrs, "/")

			nodeYaml := string(lo.Must(yaml.Marshal(err.Context.Node)))

			res += fmt.Sprintf("CONTEXT: '%v'; defined at %v:%v:%v\n", descrsStr, filename, err.Context.Node.Line, err.Context.Node.Column)
			res += fmt.Sprintln(strings.Repeat("-", 50))
			res += prettyLines(string(nodeYaml), err.Context.Node.Column/2)
			res += "\n"
			res += fmt.Sprintln(strings.Repeat("^", 50))
		}
	}
	return res
}

func prettyLines(s string, indent int) string {
	lines := splitLines(s)

	ll := lo.Map(lines, func(ls string, i int) string {
		lns := strings.Repeat(".", indent)

		return fmt.Sprintf("%v| %s", lns, ls)
	})

	return strings.Join(ll, "\n")
}

func splitLines(s string) []string {
	var lines []string
	sc := bufio.NewScanner(strings.NewReader(s))
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}
	return lines
}
