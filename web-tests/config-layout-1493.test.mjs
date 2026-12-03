// Config tab layout (issue 1493): the page scrolls, not the table card; the table sits at its natural height with a sticky header; the columns are fixed widths that fit a 1280 px window; Delete and Reset
// keep to one line; a setting already at its default shows a disabled Reset button with a title instead of a note. Display only: no request is made. jsdom lays nothing out, so the rules are read from the
// style sheet (as config-reset-nowrap-1469.test.mjs does) and the markup from the page.
import test, { afterEach } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { boot, closeAll } from './boot.mjs';

afterEach(closeAll);

const here = path.dirname(fileURLToPath(import.meta.url));
const CSS = fs.readFileSync(path.join(here, '..', 'internal', 'web', 'static', 'app.css'), 'utf8');
const S = '/Script/DuneSandbox.UserServerCustomSettings', S2 = '/Script/DuneSandbox.UserEngineSettings';
const FILE = {
  name: 'ServerCustomSettings.ini', text: '', gameRunning: false,
  entries: [
    { line: 1, section: S, key: 'DifficultyLevel', value: 'Custom' },
    { line: 2, section: S, key: 'GatheringAmount', value: '4.000000' },
    { line: 3, section: S, key: 'LootRespawnSpeed', value: '1.000000' },
    { line: 4, section: S2, key: 'MaxPlayers', value: '40' },
  ],
  defaults: [
    { line: 1, key: 'DifficultyLevel', known: false, atDefault: false },
    { line: 2, key: 'GatheringAmount', known: true, default: '1.000000', atDefault: false, min: 0.1, max: 10 },
    { line: 3, key: 'LootRespawnSpeed', known: true, default: '1.000000', atDefault: true, min: 0.1, max: 10 },
    { line: 4, key: 'MaxPlayers', known: false, atDefault: false },
  ],
  resetCounts: { change: 1, atDefault: 1, noDefault: 2, otherParts: 0 },
};
const open = async () => {
  const ui = await boot({ get: { '/api/config/files': [{ name: FILE.name, empty: false }], '/api/config/file': FILE, '/api/config/backups': [] } });
  ui.click('[data-tab="config"]'); await ui.settle();
  return ui;
};
// the declarations of every rule whose selector list names `sel` (a substring of one selector), joined
const SHEET = CSS.replace(/\/\*[\s\S]*?\*\//g, '').replace(/@media[^{]*\{(?:[^{}]*\{[^{}]*\})*[^{}]*\}/g, ''); // without comments and the small-screen block
const decl = (sel) => [...SHEET.matchAll(/([^{}]+)\{([^{}]*)\}/g)].filter((m) => m[1].split(',').some((s) => s.trim() === sel)).map((m) => m[2]).join(';');
const has = (sel, re) => assert.match(decl(sel), re, sel + ' needs ' + re);

test('1493: the table card does not scroll and the table is not inside a scroller', async () => {
  const ui = await open();
  const card = ui.doc.querySelector('table.cfgt').parentElement;
  assert.ok(card.classList.contains('cfgtbl'));
  assert.ok(!card.classList.contains('scroll'), 'the generic scroller (max-height, overflow auto) is not used here');
  for (const sel of ['.cfgtbl', '.cfgt']) assert.doesNotMatch(decl(sel), /overflow(-x|-y)?\s*:\s*(auto|scroll)/, sel);
  assert.doesNotMatch(decl('.cfgtbl'), /max-height/);
  assert.equal(ui.doc.querySelectorAll('.cfgtbl .scroll, .cfgtbl [class*="scroll"]').length, 0);
});

test('1493: the header row is sticky (below the page header) and the table keeps its borders', () => {
  has('.cfgt th', /top:\s*var\(--hdr-h/);
  assert.match(decl('th'), /position:\s*sticky/, 'the sticky header rule');
  assert.match(decl('.cfgt'), /border-collapse:\s*separate/, 'a collapsed border would scroll away from a sticky header');
  assert.match(CSS, /html:has\(#gamewarn\.warn\) \.cfgt th\{[^}]*--warn-h/, 'under the sticky warning bar when one is shown');
});

test('1493: fixed column widths that fit a 1280 px window with no sideways scroll', async () => {
  const ui = await open();
  assert.match(decl('.cfgt'), /table-layout:\s*fixed/);
  const rem = (cls) => { const m = CSS.match(new RegExp('\\.cfgt \\.' + cls + '\\{width:([\\d.]+)rem\\}')); assert.ok(m, 'a width for ' + cls); return +m[1] * 16; };
  const widths = ['c-sec', 'c-key', 'c-val', 'c-rst', 'c-del'].map(rem);
  const min = +decl('.cfgt').match(/min-width:\s*(\d+)px/)[1];
  // 1280 window - 15 scrollbar - 2 x 20 main padding - 2 x 18 card padding - 2 border = 1187 px of table at most
  assert.ok(min <= 1187, 'the table minimum ' + min + ' fits');
  const fixed = widths.reduce((a, b) => a + b, 0);
  assert.ok(1187 - fixed >= 280, 'the Default column keeps at least 280 px at 1280, left ' + (1187 - fixed));
  const heads = [...ui.doc.querySelectorAll('table.cfgt thead th')].map((th) => th.className);
  assert.deepEqual(heads, ['c-sec', 'c-key', 'c-val', 'c-def', 'c-rst', 'c-del']);
  for (const tr of ui.doc.querySelectorAll('table.cfgt tbody tr')) assert.deepEqual([...tr.children].map((td) => td.className.replace(/\b(mut|mono)\b\s*/g, '').trim()), heads);
  assert.match(decl('.cfgt input.cfgv'), /min-width:\s*0/, 'the Value box does not force the column wider');
  assert.match(decl('.cfgt .c-sec'), /overflow-wrap:\s*anywhere/, 'a long section path breaks inside the narrow column');
});

test('1493: the Section is shown once per group, with the full name on hover', async () => {
  const ui = await open();
  const secs = [...ui.doc.querySelectorAll('table.cfgt tbody tr td.c-sec')];
  assert.deepEqual(secs.map((td) => td.textContent.trim()), [S, '', '', S2]);
  assert.deepEqual(secs.map((td) => td.title), [S, S, S, S2]);
});

test('1493: Value, Default, Reset and Delete keep to one line; Delete and Reset are never cut off', async () => {
  const ui = await open();
  has('.cfgt .c-rst', /white-space:\s*nowrap/); has('.cfgt .c-del', /white-space:\s*nowrap/); has('.cfgt .c-val', /white-space:\s*nowrap/);
  has('.cfgt .c-del a', /white-space:\s*nowrap/);
  has('button.cfg-rst', /white-space:\s*nowrap/); has('button[data-act="cfgReset"]', /white-space:\s*nowrap/);
  assert.doesNotMatch(decl('.cfgt .c-rst'), /overflow/); assert.doesNotMatch(decl('.cfgt .c-del'), /overflow/);
  assert.match(decl('.cfgt .c-def'), /overflow-wrap:\s*break-word/, 'the Default text wraps between words only');
  assert.doesNotMatch(decl('.cfgt .c-def'), /anywhere|break-all|nowrap/);
  const del = ui.doc.querySelector('table.cfgt tbody td.c-del a[data-act="cfgdel"]');
  assert.ok(del && del.textContent.trim() === 'delete');
  assert.equal(ui.doc.querySelectorAll('table.cfgt tbody td.c-del a[data-act="cfgdel"]').length, 4);
  // the column heading of the last column is a label for assistive technology, not an empty cell
  assert.equal(ui.doc.querySelector('table.cfgt thead th.c-del').textContent.trim(), 'Delete');
});

test('1493: a setting already at its default shows a disabled Reset button with a title, not a note', async () => {
  const ui = await open();
  const tr = [...ui.doc.querySelectorAll('table.cfgt tbody tr')].find((r) => r.children[1].textContent.trim() === 'LootRespawnSpeed');
  const b = tr.querySelector('td.c-rst button');
  assert.ok(b && b.disabled && b.textContent.trim() === 'Reset');
  assert.equal(b.title, 'Already the default');
  assert.ok(b.classList.contains('cfg-rst'));
  // no visible note beside the button: the words stay only as text for a screen reader (the button's description), hidden by the .sr rule
  const note = ui.doc.getElementById(b.getAttribute('aria-describedby'));
  assert.ok(note && note.classList.contains('sr') && note.textContent.trim() === 'Already the default.');
  assert.match(decl('.sr'), /position:s*absolute/);
  assert.equal([...tr.querySelectorAll('.mut')].filter((n) => n.textContent.includes('Already the default')).length, 0, 'no visible note');
  assert.ok(b.getAttribute('aria-label').includes('already the default'));
  assert.equal(ui.posted.length, 0, 'display only: nothing is sent');
});
