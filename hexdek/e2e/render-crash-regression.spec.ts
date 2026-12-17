import { test, expect, type Page } from '@playwright/test'

// Render-crash regression spec (r61) — pins the bug class behind the
// `pls` ReferenceError (commit 55386105 removed the plays_like binding
// but left four live reads in DeckArchive + SharePreview, killing both
// pages at render) and the earlier cardSearchOpen TDZ (44550a26).
//
// Stricter than smoke.spec.ts BY DESIGN: the smoke suite treats the
// error-boundary fallback ("SOMETHING BROKE") as a successful mount and
// allowlists "cannot access before initialization" console noise — which
// is exactly how both crashes shipped. Here the fallback IS the failure,
// and any ReferenceError / TDZ pageerror fails the test.
//
// Hermetic: uses a deliberately nonexistent owner/deck so no backend
// data is required. Both screens render their full page shell from the
// URL slug when every fetch fails — which is precisely the path that
// evaluated `pls` and crashed. The 404 is the POINT, not an accident.
//
// r179 — the DeckArchive assertions were stale and the test had been
// structurally unable to pass since 2026-06-19.
//
// This spec landed 2026-06-11 (6fcd833b) asserting on `POWER LEVEL`, a
// label in DeckArchive's legacy single-page render. Eight days later
// c9c10a66 set `const isStaging = true`, promoting the 3-tab page to the
// prod default and leaving the legacy render as unreachable dead code
// "for one cycle" — six months ago. `POWER LEVEL` has not been rendered
// since.
//
// The failure was then masked: from 2026-10-28 the job could not even
// install chromium (ubuntu-latest moved to 26.04, which Playwright 1.60
// does not support), so it failed at 16 seconds with an opaque install
// error and nothing downstream ran. Fixing the runner revealed the stale
// assertion underneath.
//
// Two lessons are baked into the selectors below:
//
//   - `.deck-archive-page` matched BOTH renders, because the staging
//     container is `deck-archive-page deck-archive-page--staging`. The
//     container assertion therefore passed against the live page while
//     the content assertion checked the dead one, which is why the
//     failure read as "the page renders but is empty" rather than "this
//     element no longer exists". Assert on a data-testid that identifies
//     ONE render.
//
//   - The replacement surface is chosen to still exercise the original
//     bug class: the bracket tag reads `wbs`, the sibling binding of the
//     `pls` read this spec exists to pin, on the same all-fetches-failed
//     path.

function collectCrashErrors(page: Page): string[] {
  const crashes: string[] = []
  page.on('pageerror', (err: Error) => {
    const msg = String(err?.message || err)
    if (/is not defined|before initialization|ReferenceError/i.test(msg)) {
      crashes.push(msg)
    }
  })
  return crashes
}

test('DeckArchive renders its page shell without a render crash', async ({ page }) => {
  const crashes = collectCrashErrors(page)
  await page.goto('/decks/regression-owner/regression_deck_b3')
  // The real container must mount — the error-boundary fallback is a FAIL.
  // data-testid, not `.deck-archive-page`: that class is carried by the
  // legacy render AND the live one, so it cannot tell them apart.
  await expect(page.locator('[data-testid="staging-landing"]')).toBeVisible({ timeout: 20_000 })
  await expect(page.locator('text=SOMETHING BROKE')).toHaveCount(0)
  // The bracket tag is the live page's surface that reads `wbs` — the
  // sibling binding of the `pls` read this spec pins. With every fetch
  // failing it renders the pending copy rather than a B-number, and that
  // it renders AT ALL is the assertion: a TDZ/ReferenceError on this path
  // takes the whole subtree out.
  await expect(page.locator('text=BRACKET PENDING')).toBeVisible()
  // The three-tab chrome is the other thing the rebuild made load-bearing;
  // if the tabs are gone the page did not really mount.
  await expect(page.locator('[data-testid="tab-freya"]')).toBeVisible()
  expect(crashes, `ReferenceError/TDZ page errors on DeckArchive`).toEqual([])
})

test('SharePreview renders its page shell without a render crash', async ({ page }) => {
  const crashes = collectCrashErrors(page)
  await page.goto('/share/regression-owner/regression_deck_b3')
  await expect(page.locator('.deck-archive-page')).toBeVisible({ timeout: 20_000 })
  await expect(page.locator('text=SOMETHING BROKE')).toHaveCount(0)
  // SharePreview's hero meta row + POWER LEVEL cell both read `pls`.
  await expect(page.locator('text=POWER LEVEL')).toBeVisible()
  expect(crashes, `ReferenceError/TDZ page errors on SharePreview`).toEqual([])
})
