package web

import (
	"slices"
	"strconv"
	"testing"
)

// outagesPopover runs the Ranking view's outages popover in node for an
// entry with n outages, the i-th starting at 00:00 UTC Nov 1 plus i hours,
// each 10 blocks and 40 s long, and returns its title and its rows' labels
// and values.
func outagesPopover(t *testing.T, n int) (title string, rows [][2]string) {
	t.Helper()
	stdout, stderr := runNode(t, `// The modules the help imports watch the page when loaded: stubs.
globalThis.MutationObserver = class {
    observe() {}
    disconnect() {}
}
globalThis.document = {
    addEventListener() {},
    getElementById: () => null,
    querySelector: () => null,
}
globalThis.window = {
    addEventListener() {},
    matchMedia: () => ({ matches: false, addEventListener() {} }),
}
const attrs = {}
const el = {
    removeAttribute: (k) => delete attrs[k],
    setAttribute: (k, v) => (attrs[k] = v),
}
const { partHelp } = await import(`+moduleURL(t, "ranking-help.js")+`)
const run = (i) => {
    const first = Date.UTC(2026, 10, 1, i)
    return {
        first: 100 * i,
        last: 100 * i + 9,
        first_time: new Date(first).toISOString(),
        end_time: new Date(first + 40000).toISOString(),
    }
}
const entry = {
    inputs: { outages: Array.from({ length: `+strconv.Itoa(n)+` }, (_, i) => run(i)), longest_absence: 10 },
    outages: { sub: 0, points: 0, weight: 20 },
}
partHelp(el, 'outages', entry, { first_day: '2026-10-30', last_day: '2026-11-28' })
console.log(attrs['data-pop-rows'])
`)
	if stderr != "" {
		t.Errorf("node wrote to stderr: %s", stderr)
	}
	var got struct {
		T string  `json:"t"`
		R [][]any `json:"r"`
	}
	decodeNode(t, stdout, &got)
	for _, r := range got.R {
		if len(r) != 3 {
			t.Fatalf("row %v is not [kind, label, value]", r)
		}
		label, okLabel := r[1].(string)
		value, okValue := r[2].(string)
		if !okLabel || !okValue {
			t.Fatalf("row %v: label and value are not strings", r)
		}
		rows = append(rows, [2]string{label, value})
	}
	return got.T, rows
}

// TestOutagesPopoverShowsTheLatestTen checks the outages popover: its title
// totals the outages, their blocks and their time; it lists the ten latest,
// newest first, then one line for the earlier ones, their count, blocks and
// time; and ends with the longest absence and the sub-score. Ten or fewer
// list whole; none says so, the title then without a total.
func TestOutagesPopoverShowsTheLatestTen(t *testing.T) {
	tail := [][2]string{
		{"Longest absence", "10 blocks"},
		{"Sub-score (0 → 1, 10 → 0)", "0.000"},
		{"Points", "0.0 of 20.0"},
	}
	outage := func(hour string) [2]string { return [2]string{"Nov 1, " + hour + ":00 UTC", "10 blocks · 40 s"} }
	for _, tc := range []struct {
		name  string
		n     int
		title string
		rows  [][2]string
	}{
		{
			name:  "twelve",
			n:     12,
			title: "Outages, Oct 30 – Nov 28 UTC: 12 outages · 120 blocks · 8 min 00 s",
			rows: append([][2]string{
				outage("11"), outage("10"), outage("09"), outage("08"), outage("07"),
				outage("06"), outage("05"), outage("04"), outage("03"), outage("02"),
				{"2 earlier outages", "20 blocks · 1 min 20 s"},
			}, tail...),
		},
		{
			name:  "three",
			n:     3,
			title: "Outages, Oct 30 – Nov 28 UTC: 3 outages · 30 blocks · 2 min 00 s",
			rows:  append([][2]string{outage("02"), outage("01"), outage("00")}, tail...),
		},
		{
			name:  "one",
			n:     1,
			title: "Outages, Oct 30 – Nov 28 UTC: 1 outage · 10 blocks · 40 s",
			rows:  append([][2]string{outage("00")}, tail...),
		},
		{
			name:  "none",
			n:     0,
			title: "Outages, Oct 30 – Nov 28 UTC",
			rows:  append([][2]string{{"Runs of 10 or more missed blocks", "none"}}, tail...),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			title, rows := outagesPopover(t, tc.n)
			if title != tc.title {
				t.Errorf("title = %q, want %q", title, tc.title)
			}
			if !slices.Equal(rows, tc.rows) {
				t.Errorf("rows =\n%q\nwant\n%q", rows, tc.rows)
			}
		})
	}
}
