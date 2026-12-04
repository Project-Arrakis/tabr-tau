// #1535: the Skills tab is quiet. The accent colour marks only the unspent number in the sticky bar and the control being acted on (hover, focus); full rank pips, the bar under a tree
// heading, the chosen school tab and the active All filter use the ochre token, the ring on the current rank is the dim text colour, type tags are neutral and TOP SKILL is the one filled tag.
// The three bulk buttons are plain buttons, not the primary (filled accent) look. Display only: the rules are read as text and the buttons are found by data-act, as the page's other tests do.
// What a layout engine paints (and the contrast numbers) is in the pictures and the table of the pull request.
import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { boot, closeAll } from './boot.mjs';

test.afterEach(() => closeAll());

const here = path.dirname(fileURLToPath(import.meta.url));
const css = fs.readFileSync(path.join(here, '..', 'internal', 'web', 'static', 'app.css'), 'utf8').replace(/\r\n/g, '\n').replace(/\/\*[\s\S]*?\*\//g, '');
// the declarations of every rule whose selector list names exactly this selector
const decl = (sel) => {
  const out = [];
  for (const m of css.matchAll(/([^{}]+)\{([^{}]*)\}/g)) if (m[1].split(',').map((s) => s.trim()).includes(sel)) out.push(m[2]);
  return out.join(';');
};

const m = (o) => ({ id: 'Skills.Ability.X', name: 'X', school: 'Trooper', kind: 'Ability', type: 'Ability', rank: 0, max: 3, spent: 0, ladder: [1, 4, 8], known: true, tree: 0, order: 1, top: false, ...o });
const data = { total: 100, unspent: 20, spent: 15, schools: [{ key: 'Trooper', label: 'Trooper' }], trees: { Trooper: ['Gunnery', 'Suspensor Training', 'Tactical Tech', 'School keys'] }, resetCount: 0,
  modules: [m({ id: 'Skills.Ability.A', name: 'A', top: true, max: 1, ladder: [2], order: 0 }), m({ id: 'Skills.Attribute.B', name: 'B', kind: 'Attribute', type: 'Passive', rank: 2, spent: 4, order: 1 })] };

async function open() {
  const ui = await boot({ get: { '/api/player/skills': data, '/skill-pictures/map.json': { icons: [], skills: {}, schools: {} } } });
  ui.freeze();
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:skills"]'); await ui.settle();
  await ui.settle();
  return ui;
}

test('the two Max all buttons and Set unspent points are plain buttons, not the primary fill', async () => {
  const ui = await open();
  const btn = (s) => ui.doc.querySelector(s);
  const found = [btn('[data-act="skMax"][data-school="Trooper"]'), btn('[data-act="skMax"][data-school="all"]'), btn('[data-act="skPoints"]')];
  assert.ok(found.every(Boolean), 'all three buttons are on the page');
  for (const b of found) {
    assert.ok(b.classList.contains('d-btn'), b.dataset.act + ' keeps the button look');
    assert.equal(b.classList.contains('primary'), false, b.dataset.act + ' has no primary class');
  }
});

test('the source has no primary class on the three buttons', () => {
  const js = fs.readFileSync(path.join(here, '..', 'internal', 'web', 'static', 'app.js'), 'utf8');
  for (const act of ['skMax', 'skPoints']) {
    const tags = [...js.matchAll(new RegExp('<button[^>]*data-act="' + act + '"[^>]*>', 'g'))].map((x) => x[0]);
    assert.ok(tags.length >= 1, act + ' button is in the source');
    for (const t of tags) assert.ok(!/\bprimary\b/.test(t), 'no primary on ' + t.slice(0, 80));
  }
});

test('pips, bars, the chosen tab and the active filter use the ochre token; the accent stays out of them', () => {
  assert.match(decl('.sk-pip.on::before'), /background:var\(--c-bronze\)/);
  assert.match(decl('.sk-pip.on::before'), /border-color:var\(--c-bronze\)/);
  assert.match(decl('.sk-pip.on::before'), /box-shadow:none/);
  assert.match(decl('.sk-pip::before'), /border:2px solid var\(--c-rule\)/);
  assert.match(decl('.sk-pip[aria-checked=true]:not(.z)::before'), /outline:2px solid var\(--c-dim\)/);
  assert.match(decl('.sk-pip.z[aria-checked=true]::before'), /border-color:var\(--c-dim\)/);
  assert.match(decl('.sk-meter::-webkit-progress-value'), /var\(--c-bronze\)/);
  assert.match(decl('.sk-meter::-moz-progress-bar'), /var\(--c-bronze\)/);
  assert.match(decl('.sk-tab[aria-selected=true]'), /var\(--c-bronze\)/);
  assert.match(decl('.sk-seg button[aria-pressed=true]'), /var\(--c-bronze\)/);
  assert.match(decl('.sk-row.sk-top'), /var\(--c-bronze\)/);
  for (const s of ['.sk-pip.on::before', '.sk-pip.z[aria-checked=true]::before', '.sk-meter::-webkit-progress-value', '.sk-meter::-moz-progress-bar', '.sk-tab[aria-selected=true]', '.sk-seg button[aria-pressed=true]', '.sk-row.sk-top', '.sk-chip.k-top']) {
    assert.ok(!/var\(--acc\)/.test(decl(s)), s + ' does not use the accent');
  }
});

test('the unspent number keeps the accent in the sticky bar only; the stats row uses the text colour', () => {
  assert.match(decl('.sk-balnum b'), /color:var\(--acc\)/);
  assert.match(decl('.sk-stat.sk-hot b'), /color:var\(--fg\)/);
  assert.ok(decl('.sk-pip:hover:not([aria-disabled=true])::before').includes('var(--acc)'), 'the control being acted on still takes the accent');
  assert.ok(decl('.sk-tab:hover').includes('var(--acc)'));
});

test('type tags are neutral and TOP SKILL is the one filled tag', () => {
  const neutral = decl('.sk-chip.k-ab');
  assert.match(neutral, /color:var\(--mut\)/);
  assert.match(neutral, /border-color:var\(--line\)/);
  for (const k of ['.sk-chip.k-pa', '.sk-chip.k-te', '.sk-chip.k-sp']) assert.equal(decl(k), neutral, k + ' is the same neutral rule');
  const top = decl('.sk-chip.k-top');
  assert.match(top, /color:var\(--fg\)/);
  assert.match(top, /border-color:var\(--c-bronze\)/);
  assert.match(top, /background:color-mix\(in srgb,var\(--c-bronze\) 22%,transparent\)/);
});

test('forced colours keep the chosen tab and the active filter visible', () => {
  const m = css.match(/@media \(forced-colors:active\)\{\.sk-pip[^\n]*/);
  assert.ok(m, 'the Skills forced-colors rule is there');
  assert.ok(m[0].includes('.sk-seg button[aria-pressed=true],.sk-tab[aria-selected=true]{border-bottom:3px solid Highlight}'));
});
