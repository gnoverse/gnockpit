//go:build page

package web

import (
	"encoding/json"
	"maps"
	"math"
	"slices"
	"strings"
	"testing"
)

// styleViolations lists the visible texts of the page whose size is off the
// type scale or whose weight is neither normal nor the one bold: 11 px for
// labels and meta, 12 px for controls and popovers, 13 px for the data read,
// 14 px for card titles, and the display sizes, 18 px for the page's and
// the dialogs' titles and the genesis countdown, 28 px for the halt's
// countdown; 16 px for a phone's form fields, which iOS zooms into below
// it. A field holds text, a checkbox none. A glyph standing for
// an icon (a sort arrow, ↗, ⓘ, ⚠, ×, a timeline event's mark) keeps its own
// size, and a map cluster's count the size of its dot.
func styleViolations(e *pageEnv) []string {
	e.T.Helper()
	got, err := e.Page.Evaluate(`() => {
		const sizes = new Set(['11px', '12px', '13px', '14px', '18px', '28px'])
		const fields = new Set(['INPUT', 'SELECT', 'TEXTAREA'])
		const out = []
		for (const el of document.querySelectorAll('body *')) {
			const own = [...el.childNodes].filter((n) => n.nodeType === 3).map((n) => n.textContent).join('').trim()
			const field = fields.has(el.tagName) && el.type !== 'checkbox' && el.type !== 'radio'
			if (!own && !field) continue
			if (!el.getClientRects().length) continue
			// A map cluster's count sizes to its dot.
			if (el.closest('svg.world-map')) continue
			const cs = getComputedStyle(el)
			if (cs.visibility === 'hidden') continue
			const glyph = /^[▲▼↗ⓘ⚠×↻■↕⇄◆]$/u.test(own)
			const fieldOnPhone = field && cs.fontSize === '16px'
			const name = el.tagName.toLowerCase() + (el.id ? '#' + el.id : '') + (el.className && typeof el.className === 'string' ? '.' + el.className.trim().split(/\s+/).join('.') : '')
			if (!glyph && !fieldOnPhone && !sizes.has(cs.fontSize)) out.push(name + ' "' + own.slice(0, 24) + '": size ' + cs.fontSize)
			if (!glyph && cs.fontWeight !== '400' && cs.fontWeight !== '700') out.push(name + ' "' + own.slice(0, 24) + '": weight ' + cs.fontWeight)
		}
		return JSON.stringify(out)
	}`)
	e.must(err)
	var out []string
	e.must(json.Unmarshal([]byte(got.(string)), &out))
	return out
}

// titleTextOffsets is, for each card title shown, how far its text starts
// after the title's left edge, its fold arrow before it.
func titleTextOffsets(e *pageEnv) map[string]float64 {
	e.T.Helper()
	got, err := e.Page.Evaluate(`() => {
		const out = {}
		for (const b of document.querySelectorAll('.card h2 > button')) {
			if (!b.getClientRects().length) continue
			const text = [...b.childNodes].find((n) => n.nodeType === 3 && n.textContent.trim())
			if (!text) continue
			const r = document.createRange()
			const start = text.textContent.search(/\S/)
			r.setStart(text, start)
			r.setEnd(text, start + 1)
			out[text.textContent.trim()] = r.getBoundingClientRect().left - b.getBoundingClientRect().left
		}
		return JSON.stringify(out)
	}`)
	e.must(err)
	var out map[string]float64
	e.must(json.Unmarshal([]byte(got.(string)), &out))
	return out
}

// TestPageHaltTypeScale checks the dashboard's type with a halt scheduled,
// so that its card shows: every text on the scale, in one of two weights.
func TestPageHaltTypeScale(t *testing.T) {
	onProfiles(t, []profile{desktop, phone}, func(t *testing.T, p profile) {
		e, _ := openPushChainPage(t, p, haltedView(), "/")
		e.must(e.expect("#eta-halt-card").ToBeVisible())
		if v := styleViolations(e); len(v) > 0 {
			t.Errorf("%d texts off the type scale:\n%s", len(v), strings.Join(v, "\n"))
		}
	})
}

// TestPageTypeScale checks the dashboard's type on the healthy network, its
// tables, map and blocks filled: every text on the scale, in one of two
// weights, and every card title's text at the same distance after its fold
// arrow. The apphash, which has no state, takes the colour of a value.
func TestPageTypeScale(t *testing.T) {
	onProfiles(t, []profile{desktop, phone}, func(t *testing.T, p profile) {
		e := openPage(t, p, healthyNetwork())
		e.must(e.expect("#validators-header").ToContainText("Validators ("))
		// The apphash shows once the first status came: class v hash,
		// none of the bands' classes.
		e.must(e.expect("#d-apphash-last").ToHaveClass("v hash"))
		if v := styleViolations(e); len(v) > 0 {
			t.Errorf("healthy network: %d texts off the type scale:\n%s", len(v), strings.Join(v, "\n"))
		}
		e.must(e.expect("#d-apphash-last").ToHaveCSS("color", fgColor))
		offsets := titleTextOffsets(e)
		if len(offsets) < 2 {
			t.Fatalf("card titles shown: %v, want two at least", offsets)
		}
		names := slices.Sorted(maps.Keys(offsets))
		first := offsets[names[0]]
		for _, name := range names[1:] {
			if off := offsets[name]; math.Abs(off-first) > 0.5 {
				t.Errorf("title %q starts %.1f px after its edge, %q %.1f px", name, off, names[0], first)
			}
		}
	})
}

// TestPageFoldArrows checks the arrow before each card title, open and
// folded, large enough to read as an arrow; expectSectionFolded checks its
// glyph.
func TestPageFoldArrows(t *testing.T) {
	e := openPage(t, desktop, healthyNetwork())
	e.must(e.expect("#validators-header").ToContainText("Validators ("))
	for _, folded := range []bool{false, true} {
		if folded {
			e.press(e.Page.Locator(sectionToggle("validators")))
		}
		expectSectionFolded(e, "validators", folded)
		if got := pseudoStyle(e, sectionToggle("validators"), "::before", "font-size"); got != "11px" {
			t.Errorf("arrow (folded %v) is %s, want 11px", folded, got)
		}
	}
}

// TestPageHeaderControlsAlike checks the header's controls, the configured
// links and the buttons (Block ETA, Alerts): one size and one height, as
// the controls they are.
func TestPageHeaderControlsAlike(t *testing.T) {
	sc := healthyNetwork()
	status := NewStatusLink(Link{Title: "Status", URL: "https://status.example.org"})
	status.setState("operational")
	sc.statusLinks = []*StatusLink{status}
	sc.push = true
	e := openPage(t, desktop, sc)
	e.must(e.expect(".header-link").ToHaveText("Status"))
	e.must(e.expect("#eta-btn").ToBeVisible())
	e.must(e.expect("#push-btn").ToBeVisible())
	got, err := e.Page.Evaluate(`() => [...document.querySelectorAll('.header-link, #eta-btn, #push-btn')]
		.map((el) => ({ name: el.id || el.className, size: getComputedStyle(el).fontSize, height: Math.round(el.getBoundingClientRect().height) }))`)
	e.must(err)
	type control struct {
		Name   string
		Size   string
		Height int
	}
	controls := decodeValue[[]control](t, got)
	if len(controls) != 3 {
		t.Fatalf("header controls: %+v, want the link and both buttons", controls)
	}
	for _, c := range controls[1:] {
		if c.Size != controls[0].Size || c.Height != controls[0].Height {
			t.Errorf("header controls differ in size or height: %+v", controls)
			break
		}
	}
}

// TestPageValidatorTypeScale checks the validator page's type, as the
// dashboard's.
func TestPageValidatorTypeScale(t *testing.T) {
	onProfiles(t, []profile{desktop, phone}, func(t *testing.T, p profile) {
		e := openPage(t, p, setChangesNetwork(t, 1), withURL("/?val="+opBravo))
		e.expectValidatorReport("bravo")
		if v := styleViolations(e); len(v) > 0 {
			t.Errorf("%d texts off the type scale:\n%s", len(v), strings.Join(v, "\n"))
		}
	})
}

// TestPageValidatorsHeaderClearsTheTable checks the room between the
// Validators card's header, its title and view switch, and the table under
// it: the 8 px every card leaves under its header, in the Live view as in
// the Ranking view.
func TestPageValidatorsHeaderClearsTheTable(t *testing.T) {
	e := openPage(t, desktop, rankingNetwork(t))
	e.must(e.expect("#validators-header").ToContainText("Validators ("))
	gap := func(table string) float64 {
		header := boxOf(e, "#validators-card > .card-header-row")
		top := boxOf(e, table)
		return top.Y - (header.Y + header.Height)
	}
	if g := gap("#validators-card .table-wrap"); g < 8-0.5 {
		t.Errorf("Live view: the table starts %.1f px under the header, want 8 px or more", g)
	}
	e.press(e.Page.Locator(`#validators-view button[data-view="ranking"]`))
	e.must(e.expect("#validators-ranking .rk-wrap").ToBeVisible())
	if g := gap("#validators-ranking .rk-wrap"); g < 8-0.5 {
		t.Errorf("Ranking view: the table starts %.1f px under the header, want 8 px or more", g)
	}
}
