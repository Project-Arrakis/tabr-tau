// The look of the row pictures (#1470, #1492), read from the style sheet (jsdom lays nothing out): in forced-colors mode the art keeps its plate (a dark picture must not sit on a black Canvas),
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
const ruleBody = (src, sel) => {
  const esc = sel.replace(/[.*+?^${}()|[\]\\>]/g, '\\$&');
  const m = new RegExp('(?:^|[}/]\\s*)' + esc + '\\{([^}]*)\\}').exec(src);
  return m ? m[1] : null;
};

test('forced-colors: the row picture keeps its plate (no Canvas background on the plate), the border is a system colour, only the neutral tile is plain Canvas', () => {
  const f = forced();
  assert.ok(f, 'a forced-colors rule for the row pictures');
  const plate = ruleBody(f, '.rowpic');
  assert.ok(plate, 'a forced-colors rule for .rowpic');
  assert.match(plate, /forced-color-adjust:none/, 'the plate colours are kept');
  assert.match(plate, /border-color:CanvasText/);
  assert.ok(!/background/.test(plate), 'the plate is not replaced by Canvas');
  assert.ok(!/\.rowpic\.rowpic-dark\{[^}]*background:Canvas/.test(f), 'the dark plate is not replaced by Canvas either');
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
