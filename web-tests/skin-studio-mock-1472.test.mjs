// The Skin studio mock (docs/design/mock/skin-studio/skin-studio.html, #1472) is a static page with its own script. It is a design document, but it carries the rules a build has to keep, so the real
// file runs in jsdom here: no script error, the controls exist, a skin file is read with known keys only and value ranges, a failed contrast check blocks Apply and Save, the standard look leaves the
// page clean, and no text is smaller than the editor's floor. No browser window is opened; nothing is fetched.
import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { JSDOM, VirtualConsole } from 'jsdom';

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const FILE = path.join(root, 'docs', 'design', 'mock', 'skin-studio', 'skin-studio.html');
const SRC = fs.readFileSync(FILE, 'utf8');
const wait = (w, ms = 40) => new Promise((r) => w.setTimeout(r, ms));
const open = [];
test.after(() => { while (open.length) open.pop().window.close(); });

function page(query = '') {
  const errors = [];
  const vc = new VirtualConsole();
  vc.on('jsdomError', (e) => errors.push(String(e && e.message || e)));
  vc.on('error', (e) => errors.push(String(e)));
  const dom = new JSDOM(SRC, { url: 'http://127.0.0.1:8090/skin-studio.html' + query, runScripts: 'dangerously', pretendToBeVisual: true, virtualConsole: vc });
  open.push(dom);
  const w = dom.window, d = w.document;
  const $ = (s) => d.querySelector(s), $$ = (s) => [...d.querySelectorAll(s)];
  const click = (el) => el.dispatchEvent(new w.MouseEvent('click', { bubbles: true, cancelable: true }));
  const type = (el, v) => { el.value = v; el.dispatchEvent(new w.Event('input', { bubbles: true })); };
  const change = (el, v) => { if (v !== undefined) el.value = v; el.dispatchEvent(new w.Event('change', { bubbles: true })); };
  const prop = (n) => w.document.documentElement.style.getPropertyValue(n);
  return { dom, w, d, $, $$, click, type, change, prop, errors, ss: w.__skinStudio };
}

test('the page runs without a script error and the studio controls exist', async () => {
  const p = page('?open=1');
  await wait(p.w);
  assert.deepEqual(p.errors, []);
  for (const id of ['studio', 'ss-name', 'ss-author', 'b-apply', 'b-save', 'b-dup', 'b-export', 'b-import', 'b-reset', 'jx-text', 'presets', 'saved', 'gate-sum', 't-scale', 's-radius', 't-body', 'pv-c', 'pv-t']) assert.ok(p.$('#' + id), id);
  assert.equal(p.$('#studio').getAttribute('aria-labelledby'), 'ss-title');
  assert.ok(p.$('#studio').hasAttribute('open'), 'opened by ?open=1');
  assert.equal(p.$$('[role=tab]').length, 6);
  assert.equal(p.$$('[role=tabpanel]').length, 6);
});

test('every control has a name a screen reader can read', async () => {
  const p = page('?open=1');
  await wait(p.w);
  const unnamed = [];
  for (const el of p.$$('#studio input, #studio select, #studio textarea, #studio button')) {
    if (el.type === 'hidden') continue;
    const id = el.id;
    const named = (id && p.$(`label[for="${id}"]`)) || el.closest('label') || el.getAttribute('aria-label') || el.getAttribute('aria-labelledby') || (el.textContent || '').trim();
    if (!named) unnamed.push(el.outerHTML.slice(0, 60));
  }
  assert.deepEqual(unnamed, []);
  assert.equal(p.$('#pv-c').getAttribute('aria-hidden'), 'true');
});

test('six presets with their own names, none of them the Console\'s, and every one passes the contrast checks', async () => {
  const p = page();
  await wait(p.w);
  const names = p.ss.PRESETS.map((x) => x.name);
  assert.equal(names.length, 6);
  const theirs = ['Standard Console', 'Arrakis Command Deck', 'Harkonnen Industrial', 'Imperial Archive', 'Caladan Daylight', 'Arrakis Tactical Amber', 'Giedi Prime Obsidian', 'Kaitain Imperial Glass'];
  for (const n of names) assert.ok(!theirs.some((t) => n.toLowerCase().includes(t.toLowerCase())), n);
  for (const sk of p.ss.PRESETS) { const r = p.ss.derive(sk); assert.equal(r.checks.filter((c) => !c.pass).length, 0, sk.name); assert.equal(r.checks.length, 9); }
  assert.equal(p.$$('#presets .pcard').length, 7, 'the standard card and six presets');
  for (const sk of p.ss.PRESETS) assert.ok(p.ss.validate(p.ss.exportText(sk)).ok, 'export of ' + sk.name + ' reads back');
});

test('Apply puts a preset on the page, marks it Applied, and Reset leaves the page clean', async () => {
  const p = page('?open=1');
  await wait(p.w);
  assert.equal(p.prop('--c-panel'), '', 'the standard look sets nothing on the root');
  const b = p.$('[data-apply="night-watch"]');
  p.click(b);
  await wait(p.w);
  assert.equal(p.prop('--c-panel'), '#161d26');
  assert.equal(p.prop('--r-3'), '2px');
  assert.equal(p.prop('--hit'), '28px');
  const card = p.$('.pcard[data-id="night-watch"]');
  assert.equal(card.getAttribute('data-applied'), 'true');
  assert.equal(p.$('[data-apply="night-watch"]').getAttribute('aria-disabled'), 'true');
  assert.match(p.$('[data-apply="night-watch"]').textContent, /^Applied/);
  assert.match(p.$('#ss-msg').textContent, /Night Watch is on the page/);
  p.click(p.$('#b-reset'));
  await wait(p.w);
  assert.equal(p.prop('--c-panel'), '');
  assert.equal(p.prop('--r-3'), '');
  assert.equal(p.$('.pcard[data-id="std"]').getAttribute('data-applied'), 'true');
  assert.match(p.$('#ss-msg').textContent, /saved profiles are kept/);
});

test('a skin whose colours are for Dayside does not recolour the page in Dark, and says so', async () => {
  const p = page('?applied=salt-flat&theme=dark');
  await wait(p.w);
  assert.equal(p.prop('--c-panel'), '');
  assert.match(p.$('#applied-line').textContent, /Dayside and do not show in Dark/);
  assert.equal(p.prop('--hit'), '38px', 'type and shape still apply');
  const q = page('?applied=salt-flat&theme=light');
  await wait(q.w);
  assert.equal(q.prop('--c-panel'), '#fbf9f4');
});

test('colours that fail the contrast checks cannot be applied or saved', async () => {
  const p = page('?open=1&tab=colours');
  await wait(p.w);
  p.click(p.$('#c-custom')); p.$('#c-custom').checked = true; p.change(p.$('#c-custom'));
  p.type(p.$('#c-background-hex'), '#808080');
  p.type(p.$('#c-panel-hex'), '#8a8a8a');
  assert.match(p.$('#gate-sum').textContent, /checks fail/);
  assert.equal(p.$('#b-apply').getAttribute('aria-disabled'), 'true');
  assert.equal(p.$('#b-save').getAttribute('aria-disabled'), 'true');
  assert.ok(!p.$('#ss-block').hidden);
  p.type(p.$('#ss-name'), 'Grey try');
  p.click(p.$('#b-save'));
  await wait(p.w);
  assert.match(p.$('#ss-msg').textContent, /Not saved/);
  assert.equal(p.ss.state.saved.length, 2);
  p.type(p.$('#c-background-hex'), '#10161c'); p.type(p.$('#c-panel-hex'), '#19212a');
  assert.match(p.$('#gate-sum').textContent, /^All 9 checks pass/);
  assert.notEqual(p.$('#b-save').getAttribute('aria-disabled'), 'true');
});

test('a hand-typed colour that fails its check is flagged, and clearing it restores Auto', async () => {
  const p = page('?open=1&tab=colours');
  await wait(p.w);
  p.$('#c-custom').checked = true; p.change(p.$('#c-custom'));
  p.type(p.$('#c-background-hex'), '#10161c'); p.type(p.$('#c-panel-hex'), '#19212a');
  p.type(p.$('#o-text'), '#555555');
  assert.equal(p.$('#o-text').getAttribute('aria-invalid'), 'true');
  assert.equal(p.$('#b-save').getAttribute('aria-disabled'), 'true');
  p.type(p.$('#o-text'), '');
  assert.notEqual(p.$('#b-save').getAttribute('aria-disabled'), 'true');
  p.type(p.$('#c-accent-hex'), 'red');
  assert.equal(p.$('#c-accent-hex').getAttribute('aria-invalid'), 'true');
  assert.match(p.$('#c-accent-err').textContent, /six hex digits/);
});

test('typography and shapes: the text size never goes below the standard, and the preview follows', async () => {
  const p = page('?open=1&tab=type');
  await wait(p.w);
  assert.equal(p.$('#t-scale').min, '100');
  p.type(p.$('#t-scale'), '125');
  assert.equal(p.$('#pv-t').style.getPropertyValue('--t-md'), '16.3px');
  assert.equal(p.$('#pv-t').style.getPropertyValue('--t-xs'), '13.8px');
  p.type(p.$('#s-radius'), '10');
  assert.equal(p.$('#pv-t').style.getPropertyValue('--r-3'), '10px');
  assert.equal(p.$('#s-radius').getAttribute('aria-valuetext'), '10 pixels');
  const den = p.$$('input[name=s-den]').find((r) => r.value === 'roomy'); den.checked = true; p.change(den);
  assert.equal(p.$('#pv-t').style.getPropertyValue('--hit'), '38px');
  assert.equal(p.prop('--hit'), '', 'only the preview changes until Apply');
  p.click(p.$('#b-apply'));
  assert.equal(p.prop('--hit'), '38px');
  assert.equal(p.prop('--t-md'), '16.3px');
});

test('a preview never inherits the skin that is on the page', async () => {
  const p = page('?applied=lantern-hall&open=1&tab=type');
  await wait(p.w);
  p.click(p.$('#b-reset'));
  p.click(p.$('[data-apply="lantern-hall"]'));
  assert.equal(p.prop('--e-3'), '0 24px 60px rgba(0,0,0,.7)');
  const doc = p.ss.state;
  doc.draft.shape.shadow = 'standard';
  p.type(p.$('#s-radius'), '3');
  assert.equal(p.$('#pv-t').style.getPropertyValue('--e-3'), '0 16px 40px rgba(0,0,0,.55)');
});

test('reading a skin file: known keys only, ranges, the size cap, no link or code', async () => {
  const p = page();
  await wait(p.w);
  const v = (o) => p.ss.validate(typeof o === 'string' ? o : JSON.stringify(o));
  const good = JSON.parse(p.ss.GOOD);
  assert.ok(v(good).ok);
  const bad = (mut, path, re) => { const o = JSON.parse(p.ss.GOOD); mut(o); const r = v(o); assert.equal(r.ok, false, path); assert.ok(r.errors.some((e) => e.path === path && re.test(e.msg)), path + ': ' + JSON.stringify(r.errors)); };
  bad((o) => { o.extra = 1; }, 'extra', /Unknown key/);
  bad((o) => { o.shell = {}; }, 'shell', /later slice/);
  bad((o) => { o.navigation = []; }, 'navigation', /later slice/);
  bad((o) => { o.colours.glow = '#fff000'; }, 'colours.glow', /Unknown key/);
  bad((o) => { o.colours.background = 'red'; }, 'colours.background', /six hex digits/);
  bad((o) => { o.colours.background = 'url(x)'; }, 'colours.background', /not a colour/);
  bad((o) => { o.colours.overrides = { text: '#ffffff', shadowColor: '#000000' }; }, 'colours.overrides.shadowColor', /Unknown key/);
  bad((o) => { o.type.textScale = 0.8; }, 'type.textScale', /outside 1 to 1.25/);
  bad((o) => { o.type.textScale = 1.07; }, 'type.textScale', /multiple of 0.05/);
  bad((o) => { o.type.bodyFont = 'Comic Sans'; }, 'type.bodyFont', /one of/);
  bad((o) => { o.shape.radius = 13; }, 'shape.radius', /outside 0 to 12/);
  bad((o) => { o.shape.radius = '4'; }, 'shape.radius', /number/);
  bad((o) => { o.type.headingUppercase = 'yes'; }, 'type.headingUppercase', /true or false/);
  bad((o) => { o.name = 'x'.repeat(41); }, 'name', /40 characters/);
  bad((o) => { o.name = '<img src=x onerror=alert(1)>'; }, 'name', /No link or code/);
  bad((o) => { o.author = 'https://example.invalid'; }, 'author', /No link or code/);
  bad((o) => { o.description = 'a; b { c }'; }, 'description', /No link or code/);
  bad((o) => { o.description = 'url(javascript)'; }, 'description', /No link or code/);
  bad((o) => { o.format = 'other'; }, 'format', /tau-skin/);
  bad((o) => { o.version = 2; }, 'version', /version 1/);
  bad((o) => { delete o.type; }, 'type', /Missing/);
  bad((o) => { o.colours.background = '#808080'; o.colours.panel = '#8a8a8a'; }, 'colours', /Text on the page/);
  const big = v('{"a":"' + 'x'.repeat(p.ss.MAX_BYTES) + '"}');
  assert.match(big.errors[0].msg, /limit is 16 KB/);
  assert.match(v('{not json').errors[0].msg, /not valid JSON/);
  assert.match(v('[]').errors[0].msg, /one object/);
  assert.match(v('').errors[0].msg, /empty/);
  const proto = v('{"__proto__":{"polluted":true},"format":"tau-skin"}');
  assert.equal(proto.ok, false);
  assert.equal({}.polluted, undefined);
});

test('Import JSON: a bad file lists its problems and changes nothing; a good file becomes a draft, not applied', async () => {
  const p = page('?open=1');
  await wait(p.w);
  p.click(p.$('#b-import'));
  assert.ok(!p.$('#jx').hidden);
  assert.equal(p.$('#b-import').getAttribute('aria-expanded'), 'true');
  assert.equal(p.d.activeElement.id, 'jx-text');
  p.click(p.$('#jx-bad')); p.click(p.$('#jx-run'));
  const errs = p.$('#jx-out .errs');
  assert.ok(errs, 'an error list');
  assert.match(errs.textContent, /Not imported\. \d+ problems found/);
  assert.ok(errs.querySelectorAll('li').length <= 9, 'eight shown and an "and N more" line');
  assert.match(errs.textContent, /and \d+ more/);
  assert.equal(p.$('#jx-out').getAttribute('role'), 'alert');
  assert.equal(p.$('#ss-name').value, 'Tau standard', 'the draft is untouched');
  p.click(p.$('#jx-good')); p.click(p.$('#jx-run'));
  assert.match(p.$('#jx-out .okmsg').textContent, /Harbour Dusk/);
  assert.equal(p.$('#ss-name').value, 'Harbour Dusk');
  assert.equal(p.ss.state.applied.name, 'Tau standard', 'not applied');
  assert.equal(p.prop('--c-panel'), '');
  p.$('#jx').dispatchEvent(new p.w.KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }));
  assert.ok(p.$('#jx').hidden);
  assert.equal(p.d.activeElement.id, 'b-import', 'focus goes back to the button that opened it');
});

test('Export JSON shows the file and the text reads back as the same skin', async () => {
  const p = page('?applied=copper-ledger&open=1');
  await wait(p.w);
  p.click(p.$('#b-export'));
  const text = p.$('#jx-text').value;
  assert.equal(p.$('#jx-text').readOnly, true);
  const r = p.ss.validate(text);
  assert.ok(r.ok);
  assert.equal(r.skin.name, 'Copper Ledger');
  assert.equal(JSON.parse(text).id, undefined, 'no local id in the file');
});

test('Save, Duplicate and Delete: a built-in name is refused, the list is capped, delete asks first', async () => {
  const p = page('?applied=night-watch&open=1');
  await wait(p.w);
  p.click(p.$('#b-save'));
  await wait(p.w);
  assert.match(p.$('#ss-msg').textContent, /built-in skin/);
  p.type(p.$('#ss-name'), 'Evening');
  p.click(p.$('#b-save'));
  await wait(p.w);
  assert.equal(p.ss.state.saved.length, 3);
  assert.equal(p.$$('#saved li').length, 3);
  p.click(p.$('#b-dup'));
  await wait(p.w);
  assert.equal(p.$('#ss-name').value, 'Evening (copy)');
  assert.equal(p.d.activeElement.id, 'ss-name');
  p.click(p.$('#b-save'));
  await wait(p.w);
  assert.equal(p.ss.state.saved.length, 4);
  while (p.ss.state.saved.length < 12) { p.click(p.$('#b-dup')); p.click(p.$('#b-save')); }
  p.click(p.$('#b-dup')); p.click(p.$('#b-save'));
  await wait(p.w);
  assert.match(p.$('#ss-msg').textContent, /list is full/);
  assert.equal(p.ss.state.saved.length, 12);
  const id = p.ss.state.saved[0].id;
  p.click(p.$(`[data-del="${id}"]`));
  assert.ok(p.$(`[data-del-yes="${id}"]`), 'asks first');
  assert.equal(p.d.activeElement.getAttribute('data-del-no'), id, 'focus lands on Keep');
  p.click(p.$(`[data-del-no="${id}"]`));
  assert.equal(p.ss.state.saved.length, 12);
  p.click(p.$(`[data-del="${id}"]`)); p.click(p.$(`[data-del-yes="${id}"]`));
  assert.equal(p.ss.state.saved.length, 11);
  assert.equal(p.d.activeElement.id, 'saved-h');
});

test('tabs: arrow keys move, a later slice is marked and says nothing works yet, focus returns on close', async () => {
  const p = page();
  await wait(p.w);
  p.click(p.$('#open-studio'));
  const key = (k) => p.$('#ss-tabs').dispatchEvent(new p.w.KeyboardEvent('keydown', { key: k, bubbles: true, cancelable: true }));
  key('ArrowRight');
  assert.equal(p.$('#tab-colours').getAttribute('aria-selected'), 'true');
  assert.equal(p.$('#tab-presets').tabIndex, -1);
  key('End');
  assert.equal(p.$('#tab-widgets').getAttribute('aria-selected'), 'true');
  assert.equal(p.d.activeElement.id, 'tab-widgets');
  for (const t of ['shell', 'nav', 'widgets']) {
    assert.match(p.$('#tab-' + t).textContent, /Later slice/);
    assert.match(p.$('#pan-' + t).textContent, /Later slice/);
    assert.match(p.$('#pan-' + t).textContent, /Nothing here works yet/);
  }
  assert.equal(p.$('#pan-colours').hidden, true);
  p.click(p.$('#ss-close'));
  assert.equal(p.d.activeElement.id, 'open-studio');
  assert.ok(!p.$('#studio').hasAttribute('open'));
});

test('the page makes no request, loads no font, stores nothing, and names no game texture', async () => {
  assert.doesNotMatch(SRC, /\bfetch\s*\(|XMLHttpRequest|WebSocket|sendBeacon|@import|@font-face|<link\b|<script[^>]+src=|<img\b/i);
  assert.doesNotMatch(SRC, /localStorage|sessionStorage|indexedDB|document\.cookie/);
  assert.doesNotMatch(SRC, /\bT_[A-Z][A-Za-z0-9]*_[A-Za-z0-9_]+/);
  const hrefs = [...SRC.matchAll(/\b(?:href|src)="([^"]*)"/g)].map((m) => m[1]).filter((h) => /^(https?:)?\/\//.test(h));
  assert.deepEqual(hrefs, []);
});

test('no text is smaller than the floor: 11 px for small print, 12 px for names', () => {
  const css = SRC.slice(SRC.indexOf('<style>'), SRC.indexOf('</style>'));
  const small = [];
  for (const m of css.matchAll(/font(?:-size)?\s*:[^;}]*?(\d+(?:\.\d+)?)px/g)) if (parseFloat(m[1]) < 11) small.push(m[0]);
  assert.deepEqual(small, []);
  const tokens = Object.fromEntries([...css.matchAll(/--t-(xs|sm|md):(\d+)px/g)].map((m) => [m[1], +m[2]]));
  assert.ok(tokens.xs >= 11 && tokens.sm >= 12 && tokens.md >= 12, JSON.stringify(tokens));
});
