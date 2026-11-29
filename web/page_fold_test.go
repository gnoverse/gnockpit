//go:build page

package web

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/mxschmitt/playwright-go"

	"github.com/gnoverse/gnockpit/node"
)

// foldSection folds or opens the section key from its title, and waits for
// its title to say so.
func foldSection(e *pageEnv, key string, folded bool) {
	e.T.Helper()
	e.press(e.Page.Locator(sectionToggle(key)))
	collapsed := e.expect(sectionTitle(key))
	if !folded {
		collapsed = collapsed.Not()
	}
	e.must(collapsed.ToHaveClass(regexp.MustCompile(`\bcollapsed\b`)))
}

// foldSummary is the selector of section key's folded summary.
func foldSummary(key string) string {
	return sectionTitle(key) + " ~ .fold-summary"
}

// trimmedText is the text of the element selector matches, at once,
// trimmed.
func trimmedText(e *pageEnv, selector string) string {
	e.T.Helper()
	return strings.TrimSpace(liveText(e, selector))
}

// rowsOf waits for the table body selector to hold the rows its title,
// "<name> (n)", counts, and returns n.
func rowsOf(e *pageEnv, title, body string) int {
	e.T.Helper()
	e.must(e.expect(title).ToHaveText(regexp.MustCompile(`\(\d+\)`)))
	m := regexp.MustCompile(`\((\d+)\)`).FindStringSubmatch(liveText(e, title))
	n, err := strconv.Atoi(m[1])
	e.must(err)
	e.must(e.expect(body + " tr[data-key]").ToHaveCount(n))
	return n
}

// TestPageFoldSummaries checks what a folded section's title shows: one line
// of the values the section shows, the values in the colours they take
// there, hidden while the section is open; and none of the title's controls,
// which act on the hidden body. Network State: the height, the pace, the
// active validators and their voting power; Network Map: the nodes, the
// countries and the three with most; Validators: how many sign, miss blocks
// or are inactive; Peers: how many, and how many with an open RPC.
func TestPageFoldSummaries(t *testing.T) {
	onProfiles(t, []profile{desktop, phone}, func(t *testing.T, p profile) {
		e := openPage(t, p, healthyNetwork(), withStorage(map[string]string{"ns-compact": "0"}))
		// Each value read is shown first: the summary is checked against it.
		e.must(e.expect("#d-block").ToHaveText(regexp.MustCompile(`^\d+$`)))
		e.must(e.expect("#ns-avgblock").ToHaveText(regexp.MustCompile(`^\d+\.\ds$`)))
		e.must(e.expect("#ns-active").ToHaveText(regexp.MustCompile(`\d`)))
		e.must(e.expect("#ns-active-vp").ToHaveText(regexp.MustCompile(`\(margin: `)))
		e.must(e.expect("#map-country-list .country-row >> nth=0").ToBeVisible())
		vals := rowsOf(e, "#validators-header", "#validators-body")
		peers := rowsOf(e, "#peers-header", "#peers-body")
		for _, key := range []string{"network-state", "map", "validators", "peers"} {
			e.must(e.expect(foldSummary(key)).ToBeHidden())
		}

		// Network State, as its rows show it.
		height, err := strconv.ParseInt(trimmedText(e, "#d-block"), 10, 64)
		e.must(err)
		avg := strings.TrimSuffix(trimmedText(e, "#ns-avgblock"), "s")
		active := trimmedText(e, "#ns-active")
		activeClass, err := e.Page.Locator("#ns-active").GetAttribute("class")
		e.must(err)
		vp := strings.Replace(trimmedText(e, "#ns-active-vp"), "(margin: ", "(margin ", 1)
		foldSection(e, "network-state", true)
		ns := foldSummary("network-state")
		e.must(e.expect(ns).ToBeVisible())
		e.must(e.expect(ns).ToHaveText("#" + thousands(height) + " · " + avg + " s/block · " + active + " validators · " + strings.Replace(vp, " (", " VP (", 1)))
		e.must(e.expect(ns + " .fold-value >> nth=2").ToHaveText(active))
		band := regexp.MustCompile(`\b(ok|warn|err)\b`).FindString(activeClass)
		if band == "" {
			t.Fatalf("#ns-active class %q has no band", activeClass)
		}
		e.must(e.expect(ns + " .fold-value >> nth=2").ToHaveClass(regexp.MustCompile(`\b` + band + `\b`)))
		e.must(e.expect("#ns-compact-label").ToBeHidden())

		// Network Map, as its side list counts.
		rows := "#map-country-list .country-row"
		total, known := 0, 0
		var top []string
		countries, err := e.Page.Locator(rows).Count()
		e.must(err)
		for i := range countries {
			row := rows + " >> nth=" + strconv.Itoa(i)
			name := trimmedText(e, row+" >> .country-name")
			n, err := strconv.Atoi(trimmedText(e, row+" >> .country-count"))
			e.must(err)
			total += n
			if name == "Unknown" {
				continue
			}
			known++
			if len(top) < 3 {
				top = append(top, name+" "+strconv.Itoa(n))
			}
		}
		foldSection(e, "map", true)
		e.must(e.expect(foldSummary("map")).ToHaveText(strconv.Itoa(total) + " nodes in " + strconv.Itoa(known) + " countries · " + strings.Join(top, " · ")))
		e.must(e.expect("#map-list-toggle").ToBeHidden())

		// Validators and Peers, as their tables show them.
		foldSection(e, "validators", true)
		e.must(e.expect(foldSummary("validators")).ToHaveText(regexp.MustCompile(`^\d+ signing( · \d+ missing blocks)?( · \d+ inactive)?$`)))
		got := trimmedText(e, foldSummary("validators"))
		sum := 0
		for _, n := range regexp.MustCompile(`\d+`).FindAllString(got, -1) {
			v, err := strconv.Atoi(n)
			e.must(err)
			sum += v
		}
		if sum != vals {
			t.Errorf("validators summary %q counts %d, want the table's %d", got, sum, vals)
		}
		e.must(e.expect("#validators-view").ToBeHidden())

		open, err := e.Page.Locator("#peers-body tr[data-key] td").Filter(playwright.LocatorFilterOptions{HasText: regexp.MustCompile(`^open$`)}).Count()
		e.must(err)
		foldSection(e, "peers", true)
		e.must(e.expect(foldSummary("peers")).ToHaveText(strconv.Itoa(peers) + " peers · " + strconv.Itoa(open) + " with RPC open"))

		// Opened again, the summary goes.
		foldSection(e, "network-state", false)
		e.must(e.expect(ns).ToBeHidden())
	})
}

// TestPageFoldSummariesNothingHealthy checks the Validators and Peers
// summaries where nothing is healthy: with every source down, "no
// validators" and "no peers", no value coloured; with every validator
// missing blocks, its 0 signing in no colour, green being healthy.
func TestPageFoldSummariesNothingHealthy(t *testing.T) {
	t.Run("sources down", func(t *testing.T) {
		e := openPage(t, desktop, &scenario{now: pageNow, snap: sourcesDown()})
		e.must(e.expect("#validators-body").ToHaveText("no validators"))
		foldSection(e, "validators", true)
		foldSection(e, "peers", true)
		e.must(e.expect(foldSummary("validators")).ToHaveText("no validators"))
		e.must(e.expect(foldSummary("peers")).ToHaveText("no peers"))
		e.must(e.expect(foldSummary("validators") + " .fold-value").ToHaveCount(0))
	})
	t.Run("every validator missing blocks", func(t *testing.T) {
		missing := node.ValSigning{Eligible: 100, Signed: 95, Missed: 5}
		e := openPage(t, desktop, specNetwork(valSpec{val: valAlpha, signing: missing}, valSpec{val: valBravo, signing: missing}))
		e.must(e.expect("#validators-header").ToHaveText("Validators (2)"))
		foldSection(e, "validators", true)
		e.must(e.expect(foldSummary("validators")).ToHaveText("0 signing · 2 missing blocks"))
		signing := e.expect(foldSummary("validators") + " .fold-value >> nth=0")
		e.must(signing.ToHaveText("0"))
		e.must(signing.Not().ToHaveClass(regexp.MustCompile(`\bok\b`)))
	})
}

// TestPageFoldHalt checks the halt card folded: its title shows the line
// its compact view shows, the countdown, the halt and its ETA, and none of
// its controls.
func TestPageFoldHalt(t *testing.T) {
	onProfiles(t, []profile{desktop, phone}, func(t *testing.T, p profile) {
		e, _ := openPushChainPage(t, p, haltedView(), "/")
		e.must(e.expect("#eta-halt-card .eta-count").Not().ToHaveText("--:--:--"))
		e.must(e.expect("#eta-halt-card .eta-inline").ToBeHidden())
		foldSection(e, "eta-halt", true)
		e.must(e.expect("#eta-halt-card .eta-inline").ToBeVisible())
		e.must(e.expect("#eta-halt-card .eta-inline").ToContainText("halt #" + thousands(haltHeight)))
		e.must(e.expect("#eta-halt-card .eta-actions").ToBeHidden())
	})
}

// TestPageFoldRecentBlocks checks Recent Blocks folded: its strip of blocks
// stays, compact, whatever its compact box says, and the box goes. On a
// wide screen the strip takes the rest of the title's row, to the card's
// edge, the card as high as another folded one; on a phone it goes under
// the title, across the card.
func TestPageFoldRecentBlocks(t *testing.T) {
	onProfiles(t, []profile{desktop, phone}, func(t *testing.T, p profile) {
		e := openPage(t, p, healthyNetwork(), withStorage(map[string]string{"rb-compact": "false"}))
		box := "#recent-blocks-body .info-btn >> nth=0"
		e.must(e.expect(box).ToContainText(regexp.MustCompile(`\d`)))
		foldSection(e, "recent-blocks", true)
		e.must(e.expect(box).ToBeVisible())
		e.must(e.expect(box).ToHaveText(""))
		e.must(e.expect("#rb-compact-label").ToBeHidden())

		title := boxOf(e, sectionTitle("recent-blocks"))
		strip := boxOf(e, "#recent-blocks-body")
		card := boxOf(e, "#recent-blocks")
		right := e.numberOf(e.Page.Locator("#recent-blocks"), `(el) => { const cs = getComputedStyle(el); return el.getBoundingClientRect().right - parseFloat(cs.paddingRight) - parseFloat(cs.borderRightWidth) }`)
		last := boxOf(e, "#recent-blocks-body .info-btn >> nth=-1")
		if math.Abs(last.X+last.Width-right) > 4 {
			t.Errorf("the strip's last block ends at %.0f px, want the card's edge at %.0f px", last.X+last.Width, right)
		}
		if p == phone {
			if strip.Y < title.Y+title.Height-1 {
				t.Errorf("strip at %+v, want under the title at %+v", *strip, *title)
			}
			return
		}
		if strip.X < title.X+title.Width || strip.Y > title.Y+title.Height || strip.Y+strip.Height < title.Y {
			t.Errorf("strip at %+v, want on the title's row after the title at %+v", *strip, *title)
		}
		foldSection(e, "network-state", true)
		if other := boxOf(e, sectionCard("network-state")); math.Abs(card.Height-other.Height) > 0.5 {
			t.Errorf("folded Recent Blocks card is %.1f px high, a folded Network State %.1f px", card.Height, other.Height)
		}
	})
}

// TestPageFoldLayout checks where a folded section's summary sits: on a wide
// screen, on its title's row, after the title; on a phone, under the title,
// two lines at most. Every folded card but Recent Blocks, whose strip of
// blocks stays, is one row high, the same height.
func TestPageFoldLayout(t *testing.T) {
	onProfiles(t, []profile{desktop, phone}, func(t *testing.T, p profile) {
		e := openPage(t, p, healthyNetwork())
		e.must(e.expect("#validators-header").ToContainText("Validators ("))
		e.must(e.expect("#map-country-list .country-row >> nth=0").ToBeVisible())
		keys := []string{"network-state", "map", "validators", "peers"}
		for _, key := range keys {
			foldSection(e, key, true)
		}
		heights := map[string]float64{}
		for _, key := range keys {
			title := boxOf(e, sectionTitle(key))
			summary := boxOf(e, foldSummary(key))
			card := boxOf(e, sectionCard(key))
			heights[key] = card.Height
			if p == desktop {
				end := title.X + title.Width
				if summary.X < end || summary.X > end+20 || summary.Y > title.Y+title.Height || summary.Y+summary.Height < title.Y {
					t.Errorf("%s: summary at %+v, want on the title's row right after the title at %+v", key, *summary, *title)
				}
				continue
			}
			if summary.Y < title.Y+title.Height-1 {
				t.Errorf("%s: summary at %+v, want under the title at %+v", key, *summary, *title)
			}
			lh := e.numberOf(e.Page.Locator(foldSummary(key)), `(el) => parseFloat(getComputedStyle(el).lineHeight) || parseFloat(getComputedStyle(el).fontSize) * 1.2`)
			if summary.Height > 2*lh+1 {
				t.Errorf("%s: summary %.0f px high, want two lines of %.0f px at most", key, summary.Height, lh)
			}
		}
		if p == desktop {
			for _, key := range keys[1:] {
				if math.Abs(heights[key]-heights[keys[0]]) > 0.5 {
					t.Errorf("folded %s card is %.1f px high, %s %.1f px", key, heights[key], keys[0], heights[keys[0]])
				}
			}
		}
	})
}
