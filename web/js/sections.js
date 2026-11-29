// The page's sections fold from their titles, and stay as the viewer
// left them. A folded section's title shows its summary (foldSummary).

/** @import { Band } from './format.js' */

import { $in, mkEl } from './dom.js'
import { storageObject, storageSet } from './storage.js'

/**
 * A part of a summary: a word, or a value [text, band] in the colour of
 * its band, '' for none, as the section shows it.
 * @typedef {string | [string, Band | '']} SummaryPart
 */

// titleOf is the title of the section key, which the page has.
/**
 * @param {string} key
 * @returns {HTMLElement}
 */
function titleOf(key) {
    return $in(document, 'h2[data-section="' + key + '"]')
}

// summaryOf is the summary element of the section whose title is h,
// after the title, made the first time.
/**
 * @param {HTMLElement} h
 * @returns {HTMLElement}
 */
function summaryOf(h) {
    const next = h.nextElementSibling
    if (next instanceof HTMLElement && next.classList.contains('fold-summary'))
        return next
    const summary = mkEl('span', null, 'fold-summary')
    h.after(summary)
    return summary
}

// foldSummary sets what the title of the section key shows while it is
// folded: parts, words and values in order, each value in a span of
// class fold-value and of its band. It is hidden while the section is
// open.
/**
 * @param {string} key
 * @param {SummaryPart[]} parts
 */
export function foldSummary(key, parts) {
    summaryOf(titleOf(key)).replaceChildren(
        ...parts.map(function (part) {
            if (typeof part === 'string') return part
            return mkEl('span', part[0], ('fold-value ' + part[1]).trim())
        })
    )
}

// isFolded tells whether the section key is folded.
/**
 * @param {string} key
 * @returns {boolean}
 */
export function isFolded(key) {
    return titleOf(key).classList.contains('collapsed')
}

export function start() {
    // isMobile is a page-load snapshot — intentionally not reactive to resize.
    // It asks the stylesheet's own query, as network-state.js does.
    const isMobile = window.matchMedia('(max-width: 768px)').matches
    const storageKey = isMobile
        ? 'gnockpit-collapsed-mobile'
        : 'gnockpit-collapsed'
    const collapsed = storageObject(storageKey)

    const headers = document.querySelectorAll('h2[data-section]')
    for (const h of headers) {
        // The button in the title folds the section; the title
        // keeps the class the arrow and the section body follow.
        const button = $in(h, 'button')
        // The headers' selector names the attribute.
        const key = /** @type {string} */ (h.getAttribute('data-section'))
        /** @param {boolean} folded */
        const setFolded = function (folded) {
            h.classList.toggle('collapsed', folded)
            button.setAttribute('aria-expanded', String(!folded))
            // A section drawn differently folded (Recent Blocks) redraws.
            h.dispatchEvent(new Event('section-fold'))
        }
        setFolded(!!collapsed[key])
        button.addEventListener('click', function () {
            const folded = !h.classList.contains('collapsed')
            setFolded(folded)
            if (folded) collapsed[key] = true
            else delete collapsed[key]
            storageSet(storageKey, JSON.stringify(collapsed))
        })
    }
}
