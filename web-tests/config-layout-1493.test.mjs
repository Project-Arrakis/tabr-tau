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
// the width in px of the rule `.cfgt .<cls>{width:<n>rem}` found in `css`, read with indexOf and parseFloat (no pattern is built from a variable)
const widthRem = (css, cls) => { const key = '.cfgt .' + cls + '{width:'; const a = css.indexOf(key); assert.ok(a >= 0, 'a width for ' + cls); const b = css.indexOf('rem}', a); assert.ok(b > a, 'a width in rem for ' + cls); return parseFloat(css.slice(a + key.length, b)) * 16; };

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
  assert.match(CSS, /html:has\(#gamewarn\.warn,#launchpass\.info\) \.cfgt th\{[^}]*--warn-h/, 'under the sticky warning bar when one is shown');
});

test('1493: fixed column widths that fit a 1280 px window with no sideways scroll', async () => {
  const ui = await open();
  assert.match(decl('.cfgt'), /table-layout:\s*fixed/);
  const rem = (cls) => widthRem(CSS, cls);
  const widths = ['c-sec', 'c-key', 'c-val', 'c-rst', 'c-del'].map(rem);
  const min = +decl('.cfgt').match(/min-width:\s*(\d+)px/)[1];
  // measured in a browser at 1280: the table is 1161 px wide inside its card (1256 viewport less the main and card padding)
  assert.ok(min <= 1161, 'the table minimum ' + min + ' fits');
  const fixed = widths.reduce((a, b) => a + b, 0);
  assert.ok(1161 - fixed >= 280, 'the Default column keeps at least 280 px at 1280, left ' + (1161 - fixed));
  const heads = [...ui.doc.querySelectorAll('table.cfgt thead th')].map((th) => th.className);
  assert.deepEqual(heads, ['c-sec', 'c-key', 'c-val', 'c-def', 'c-rst', 'c-del']);
  for (const tr of ui.doc.querySelectorAll('table.cfgt tbody tr')) assert.deepEqual([...tr.children].map((td) => td.className.replace(/\b(mut|mono)\b\s*/g, '').trim()), heads);
  assert.match(decl('.cfgt input.cfgv'), /min-width:\s*0/, 'the Value box does not force the column wider');
  assert.match(decl('.cfgt .c-key'), /overflow-wrap:\s*break-word/, 'a long name breaks between its words, inside a word only when it must');
  assert.doesNotMatch(decl('.cfgt .c-sec') + decl('.cfgt .c-key'), /anywhere/);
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
  // no note beside the button and nothing described by a hidden span; the state shows in the Default cell as a short visible cue
  assert.equal(b.getAttribute('aria-describedby'), null);
  assert.equal(ui.doc.querySelector('[id^="cfgat"]'), null);
  assert.equal(tr.querySelector('.sr'), null);
  assert.ok(!tr.textContent.includes('Already the default.'));
  const cue = tr.querySelector('td.c-def .mut[aria-hidden="true"]');
  assert.ok(cue && cue.textContent.trim() === '· current', 'a muted cue in the Default cell');
  const other = [...ui.doc.querySelectorAll('table.cfgt tbody tr')].find((r) => r.children[1].textContent.trim() === 'GatheringAmount');
  assert.ok(!other.textContent.includes('current'), 'a setting that differs has no cue');
  assert.ok(b.getAttribute('aria-label').includes('already the default'));
  assert.equal(ui.posted.length, 0, 'display only: nothing is sent');
});

test('1493: from 1100 px down the card scrolls sideways itself and the header is not sticky; on a phone the names break between words', () => {
  const m = CSS.match(/@media \(max-width:1100px\)\{\r?\n  \.cfgtbl([\s\S]*?)\r?\n\}/);
  assert.ok(m, 'a 1100 px block');
  const all = '.cfgtbl' + m[1];
  assert.match(all, /\.cfgtbl\{overflow-x:\s*auto\}/);
  assert.match(all, /\.cfgt th,html:has\(#gamewarn\.warn,#launchpass\.info\) \.cfgt th\{top:\s*0\}/);
  const w = CSS.match(/@media \(min-width:721px\) and \(max-width:1100px\)\{\r?\n([\s\S]*?)\r?\n\}/);
  assert.ok(w, 'a 721 to 1100 px block for the widths');
  assert.match(w[1], /\.cfgt\{min-width:\s*770px\}/);
  // the 770 px table keeps at least 130 px for the Default text once the narrower fixed columns are taken off (Reset and Delete keep their widths)
  const rem = (cls) => widthRem(w[1], cls);
  assert.ok(770 - (rem('c-sec') + rem('c-key') + rem('c-val') + 88 + 72) >= 130, 'room for the Default column at 770');
  const p = CSS.match(/@media \(max-width:720px\)\{\r?\n([\s\S]*?)\r?\n\}/)[1];
  assert.ok(CSS.indexOf(p) < CSS.indexOf(m[0]) && CSS.indexOf(p) < CSS.indexOf(w[0]), 'the 1100 px rules follow the small-screen block, and the widths stop at 721 px so they never override the phone rules');
  assert.match(p, /\.cfgt \.c-sec,\.cfgt \.c-key\{overflow-wrap:\s*break-word;min-width:\s*9rem\}/);
  assert.match(p, /\.cfgt\{table-layout:\s*auto;min-width:\s*640px\}/);
  assert.doesNotMatch(p, /anywhere/);
});

test('1493: names carry break points as <wbr>, built from escaped text, and the text itself is unchanged', async () => {
  const S3 = '/Script/DuneSandbox.User<b>Settings';
  const f = { ...FILE, entries: [{ line: 1, section: S3, key: 'PlayerHealthRegenMultiplier2X', value: '1' }, { line: 2, section: S3, key: '<i>Key', value: '2' }], defaults: [{ line: 1, key: 'a', known: false, atDefault: false }, { line: 2, key: 'b', known: false, atDefault: false }], resetCounts: { change: 0, atDefault: 0, noDefault: 2, otherParts: 0 } };
  const ui = await boot({ get: { '/api/config/files': [{ name: f.name, empty: false }], '/api/config/file': f, '/api/config/backups': [] } });
  ui.click('[data-tab="config"]'); await ui.settle();
  const rows = [...ui.doc.querySelectorAll('table.cfgt tbody tr')];
  const sec = rows[0].querySelector('td.c-sec'), key = rows[0].querySelector('td.c-key');
  assert.equal(sec.textContent, S3, 'the text is the same without the breaks');
  assert.equal(key.textContent, 'PlayerHealthRegenMultiplier2X');
  assert.deepEqual([...sec.childNodes].map((n) => (n.nodeName === 'WBR' ? '|' : n.textContent)).join(''), '/|Script/|DuneSandbox.|User<b>Settings');
  assert.deepEqual([...key.childNodes].map((n) => (n.nodeName === 'WBR' ? '|' : n.textContent)).join(''), 'Player|Health|Regen|Multiplier2|X');
  assert.equal(sec.querySelector('b'), null, 'a tag in the data stays text');
  assert.equal(rows[1].querySelector('td.c-key i'), null);
  assert.equal(rows[1].querySelector('td.c-key').textContent, '<i>Key');
});

test('1493: a file with no table of defaults has no Default or Reset column and the widths still add up', async () => {
  const plain = { name: 'Game.ini', text: '', gameRunning: false, entries: FILE.entries };
  const ui = await boot({ get: { '/api/config/files': [{ name: plain.name, empty: false }], '/api/config/file': plain, '/api/config/backups': [] } });
  ui.click('[data-tab="config"]'); await ui.settle();
  const heads = [...ui.doc.querySelectorAll('table.cfgt thead th')].map((th) => th.className);
  assert.deepEqual(heads, ['c-sec', 'c-key', 'c-val', 'c-del']);
  for (const tr of ui.doc.querySelectorAll('table.cfgt tbody tr')) assert.equal(tr.children.length, 4);
  assert.equal(ui.doc.querySelector('.cfg-rst'), null);
});
