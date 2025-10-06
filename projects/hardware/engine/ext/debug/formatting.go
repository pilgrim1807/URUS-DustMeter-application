package debug

import (
	"bytes"
	"time"

	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/jedib0t/go-pretty/v6/text"
	"github.com/samber/lo"
	"golang.org/x/exp/slices"

	tsms "urus.city/projects/hardware/common/go/types/timestamp_ms"
	"urus.city/projects/hardware/engine/data"
)

func renderPeekingProcessorDataTable(d data.Data) string {
	return wrapWithNewLines(
		renderDataTable(
			"[DEBUG: PEEKING PROCESSOR] GOT DATA",
			d,
			defaultStyle(text.BgHiCyan),
		),
	)
}

func renderPeekingSinkDataTable(d data.Data) string {
	return wrapWithNewLines(
		renderDataTable(
			"[DEBUG: PEEKING SINK] GOT DATA",
			d,
			defaultStyle(text.BgHiYellow),
		),
	)
}

func defaultStyle(headerBg text.Color) table.Style {
	base := table.StyleColoredBlackOnYellowWhite
	base.Color.Header = text.Colors{headerBg, text.FgBlack}
	return base
}

type valEntry = lo.Entry[string, float64]

func renderDataTable(name string, d data.Data, style table.Style) string {
	return renderTable(
		name,
		[]table.Row{timeRow(d.TimestampMS)},
		valuesRows(d.Values),
		table.Row{},
		style,
	)
}

func renderValuesTable(name string, vals data.Values, style table.Style) string {
	return renderTable(
		name,
		nil,
		valuesRows(vals),
		table.Row{},
		style,
	)
}

func renderTable(
	name string,
	specialRows []table.Row,
	rows []table.Row,
	footer table.Row,
	style table.Style,
) string {
	header := table.Row{"channel", "value"}

	buf := bytes.Buffer{}

	t := table.NewWriter()
	t.SetOutputMirror(&buf)

	t.AppendHeader(table.Row{name}, table.RowConfig{
		AutoMerge: true,
	})
	t.AppendHeader(header)
	t.AppendRows(specialRows)
	t.AppendSeparator()
	t.AppendRows(rows)
	t.AppendSeparator()
	t.AppendFooter(footer)

	t.SetStyle(style)

	t.Render()

	return buf.String()
}

func wrapWithNewLines(s string) string {
	return "\n" + s + "\n"
}

func timeRow(ts tsms.TimestampMS) table.Row {
	return table.Row{"TIME", formatTS(ts)}
}

func valuesRows(vals data.Values) []table.Row {
	entries, _, _ := sortedEntries(vals)

	return lo.Map(entries, func(e valEntry, _ int) table.Row {
		return table.Row{e.Key, e.Value}
	})
}

func formatTS(ts tsms.TimestampMS) string {
	tm := ts.Time().Local()

	if isToday(tm) {
		return tm.Format("15:04:05")
	}

	return tm.Format(time.Stamp)
}

func sortedEntries(vals data.Values) ([]valEntry, []any, []any) {
	entries := lo.Entries(vals)
	slices.SortFunc(entries, func(a, b valEntry) bool {
		return a.Key < b.Key
	})

	keys := lo.Map(entries, func(item valEntry, _ int) any {
		return item.Key
	})

	values := lo.Map(entries, func(item valEntry, _ int) any {
		return item.Value
	})

	return entries, keys, values
}

func isToday(date time.Time) bool {
	return dateEqual(time.Now(), date)
}

func dateEqual(date1, date2 time.Time) bool {
	y1, m1, d1 := date1.Date()
	y2, m2, d2 := date2.Date()
	return y1 == y2 && m1 == m2 && d1 == d2
}
