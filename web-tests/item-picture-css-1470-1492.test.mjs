// The look of the row pictures (#1470, #1492, #1533), read from the style sheet (jsdom lays nothing out): in forced-colors mode the art keeps its plate (a dark picture must not sit on a black Canvas),
// the other cells of a row with a picture line up with the name, and the neutral tile reads as an empty slot (dashed, stronger line colour). No page is booted; nothing is sent.
import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';

const css = fs.readFileSync(new URL('../internal/web/static/app.css', import.meta.url), 'utf8');
const forced = () => {
  const out = [];
  for (const m of css.matchAll(/@media \(forced-colors:active\)\{/g)) {
    let depth = 1, i = m.index + m[0].length;
    const start = i;
    while (depth > 0 && i < css.length) { if (css[i] === '{') depth++; else if (css[i] === '}') depth--; i++; }
    out.push(css.slice(start, i - 1));
  }
  return out.filter((b) => /\.rowpic/.test(b)).join('\n');
};
// The body of the rule whose selector is exactly `sel`: the text after `sel{` up to the next `}`, where `sel` starts the sheet or follows a `}` or a comment's `/` (plain string search, no
// regular expression built from the selector).
const ruleBody = (src, sel) => {
  const needle = sel + '{';
  let from = 0;
  for (;;) {
    const at = src.indexOf(needle, from);
    if (at < 0) return null;
    let j = at - 1;
    while (j >= 0 && /\s/.test(src[j])) j--;
    if (j < 0 || src[j] === '}' || src[j] === '/') {
      const end = src.indexOf('}', at + needle.length);
      return end < 0 ? null : src.slice(at + needle.length, end);
    }
    from = at + 1;
  }
};

test('forced-colors: the row picture keeps its plate (no Canvas background on the plate), the border is a system colour, only the neutral tile is plain Canvas', () => {
  const f = forced();
  assert.ok(f, 'a forced-colors rule for the row pictures');
  const plate = ruleBody(f, '.rowpic');
  assert.ok(plate, 'a forced-colors rule for .rowpic');
  assert.match(plate, /forced-color-adjust:none/, 'the plate colours are kept');
  assert.match(plate, /border-color:CanvasText/);
  assert.ok(!/background/.test(plate), 'the plate is not replaced by Canvas');
  const none = ruleBody(f, '.rowpic.rowpic-none');
  assert.ok(none, 'a forced-colors rule for the neutral tile');
  assert.match(none, /background:Canvas/);
  assert.match(none, /border-color:CanvasText/);
});

test('the cells beside a row picture are centred on the name line, in every list that has the slot', () => {
  assert.ok(ruleBody(css, 'tr:has(.rowcell)>td'), 'a rule for the cells of a row with a picture cell');
  assert.match(ruleBody(css, 'tr:has(.rowcell)>td'), /vertical-align:middle/);
});

test('the neutral tile is a dashed outline in the stronger line colour, with no text or picture', () => {
  const none = ruleBody(css, '.rowpic.rowpic-none');
  assert.ok(none, 'a rule for the neutral tile');
  assert.match(none, /border-style:dashed/);
  assert.match(none, /border-color:var\(--line-strong\)/);
  assert.ok(!/content\s*:|visibility\s*:\s*hidden|display\s*:\s*none/.test(none), 'no glyph, not hidden');
});

// One plate behind every picture (#1533): the style sheet has one colour for it, mid-dark and warm, with a white glyph and a black glyph both at 3.5:1 or more against it; the row slot and the Give item
// picture slot take their background from it, no light/dark plate class is left, and the Give item picture slot keeps the plate in forced-colors mode too.
const lum = (hex) => {
  const v = [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16) / 255).map((c) => (c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4));
  return 0.2126 * v[0] + 0.7152 * v[1] + 0.0722 * v[2];
};
const contrast = (a, b) => (Math.max(a, b) + 0.05) / (Math.min(a, b) + 0.05);
const js = fs.readFileSync(new URL('../internal/web/static/app.js', import.meta.url), 'utf8');

test('the plate is one warm mid-dark colour that keeps a white and a black glyph readable', () => {
  const m = [...css.matchAll(/--pic-plate:(#[0-9a-fA-F]{6});/g)];
  assert.equal(m.length, 1, 'the plate colour is declared once');
  const [r, g, b] = [1, 3, 5].map((i) => parseInt(m[0][1].slice(i, i + 2), 16));
  assert.ok(r > g && g > b, 'warm: red above green above blue');
  const l = lum(m[0][1]);
  assert.ok(l > 0.05 && l < 0.25, 'mid-dark, not near black and not light: ' + l);
  assert.ok(contrast(1, l) >= 3.5, 'a white glyph: ' + contrast(1, l));
  assert.ok(contrast(0, l) >= 3.5, 'a black glyph: ' + contrast(0, l));
});

test('the row slot and the Give item picture slot take the one plate; no light or dark plate class or gradient is left', () => {
  assert.match(ruleBody(css, '.rowpic'), /background:var\(--pic-plate\)/);
  assert.match(ruleBody(css, '.ib-pic'), /background:var\(--pic-plate\)/);
  assert.ok(!/rowpic-dark/.test(css) && !/rowpic-dark/.test(js), 'no dark plate class');
  assert.ok(!/gradient/.test(ruleBody(css, '.rowpic')), 'no plate gradient in the row slot');
  assert.match(ruleBody(css, '.ib-nopic'), /background:var\(--panel\)/, 'a Give item card with no picture is not on the plate');
});

test('forced-colors: the Give item picture slot keeps its plate unless it has no picture', () => {
  let found = '';
  for (const m of css.matchAll(/@media \(forced-colors:active\)\{/g)) {
    let depth = 1, i = m.index + m[0].length;
    const start = i;
    while (depth > 0 && i < css.length) { if (css[i] === '{') depth++; else if (css[i] === '}') depth--; i++; }
    const block = css.slice(start, i - 1);
    if (/\.ib-pic/.test(block)) found += block;
  }
  assert.match(ruleBody(found, '.ib-pic'), /forced-color-adjust:none/);
  assert.match(ruleBody(found, '.ib-pic.ib-nopic'), /forced-color-adjust:auto/);
});
