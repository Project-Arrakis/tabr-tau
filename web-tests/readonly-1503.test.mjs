// #1503: the read-only mode of the page (window.TAU_READ_ONLY === true, set by the host page before app.js runs). The page then has no way to write: api() refuses every request that is not a GET, no control that
// changes the game or the editor is drawn, and nothing the page does on its own (the status poll, a timer, a key) starts a write. With the flag unset the page is the editor as it always was (the last tests).
//
// How the tests enumerate what must not be reachable:
//   1. every key of the table A of app.js (the data-act buttons) is named below, either KEPT (a filter or a fold: it reads, nothing is written) or REMOVED (it writes, or belongs to a tab that is not in the page);
//      a key that is in neither list, or in both, fails, so a new button cannot be added without a decision; the page's own allow-list (RO_ACT) must equal KEPT;
//   2. every other family of control is named by its attribute (FAMILIES): the attributes the page's click and change handlers read besides data-act, the Landsraad data-lb keys, the Command Center data-lcb, data-lk
//      keys, the tick boxes, drop-downs and file boxes. None may be in the page after any view is drawn;
//   3. every view of the page is drawn (the tabs, the sub-tabs, the filters and the Landsraad board in both layouts) and the controls found are checked against 1 and 2 (audit);
//   4. controls are planted that a draw never makes (every key of A, every family, as a button, a drop-down, a text box and a file box) and pressed, changed and keyed: nothing is posted, nothing but a GET is fetched;
//   5. every handler of A is called directly, and every question it asks is answered Yes: still nothing is posted;
//   6. the source of the page's scripts is scanned for a way to send a request that is not api(): a new fetch, XMLHttpRequest, sendBeacon, form submit or socket fails until it is named here.
import test, { afterEach } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { boot, closeAll } from './boot.mjs';
import { synthetic } from './lcc-fixture.mjs';

afterEach(closeAll);
const here = path.dirname(fileURLToPath(import.meta.url));
const stat = path.join(here, '..', 'internal', 'web', 'static');
const read = (n) => fs.readFileSync(path.join(stat, n), 'utf8');
const FIX = process.env.UI_FIXTURES_FILE || path.join(process.env.UI_FIXTURES_DIR || path.join(here, 'fixtures'), 'ui-fixtures.json');
const fixtures = JSON.parse(fs.readFileSync(FIX, 'utf8'));
const text = (el) => (el ? el.textContent.replace(/\s+/g, ' ').trim() : '');

// ---- 1. the table A ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------
// the buttons that stay: filters, folds and the views of what is shown (17)
const KEPT = ['retry', 'invfilter', 'invclear', 'ctfilter', 'ctclear', 'skMode', 'skClear', 'skTog', 'skFoldAll', 'skUnfoldAll', 'rsfilter', 'rsclear', 'crfilter', 'crclear', 'jfilter', 'jclear', 'openInv'];
// the buttons that are removed (128): a write to the game or the editor, the queue and the banners of the editor, and every control of a tab the page does not have (Overview, Care package, Config, Database, Admin,
// the Land claim editor, the backups card). skRank and augTag are both a display and a control: the page draws the rank and the augment as a plain mark.
const REMOVED = [
  'askOk', 'askNo', 'confirmLocation', 'reload', 'dismissRestored', 'discardQueue', 'cancelRefill', 'checkAgain', 'writeNow', // the question box and the banners of the editor
  'solari', 'xp', 'currency', 'intel', 'teleport', 'tut', 'faction', // Character > Overview
  'augEdit', 'augTag', 'augCancel', 'augApply', 'queueAdd', 'queueDel', 'queueClear', 'queueGive', 'give', 'repair', 'delItem', 'clearInv', // Inventory: augments, the Give item panel and its queue, repair, delete, clear
  'kitNew', 'kitEdit', 'kitCancel', 'kitAddLine', 'kitDelLine', 'kitSave', 'kitDup', 'kitDel', 'kitExport', 'kitApply', // Care package
  'fillWater', 'clearHeatCold', 'fillBlood', 'fillLiquids', 'refill', // the fill actions
  'spKeyAll', 'spKeyReset', 'spAddCC', 'spMax', 'spReset', 'spAssign', 'spAssignHand', 'spResetAll', // Specialization
  'tagAdd', 'tagDel', 'jset', 'jReset', 'lvReset', // Journey
  'skPoints', 'skStarter', 'skReset', 'skMax', 'skTMax', 'skTReset', 'skRank', 'skUndo', 'skUndoX', // Skills
  'ctGive', 'bsAll', 'rsAll', 'crAll', 'rsReset', 'ctUnlockSet', 'ctUnlockListed', 'ctUnlock', 'ctGrantSet', 'rsUnlock', 'rsUnlockStack', 'crUnlock', // Customizations, Building sets, Research, Crafting
  'lcClear', 'lcRemove', 'lcApply', 'claimShrink', 'claimGrow', // the Land claim editor
  'baseBackupExport', 'baseConsoleExport', 'baseRemove', 'baseRecycle', 'reserveMove', 'baseImportCancel', 'baseImportGo', 'refillWater', 'refillGen', 'sand', 'sandAll', 'repairB', 'giveInv', // Bases
  'refuelV', 'repairOne', 'repairV', 'repairAll', 'giveCargo', 'dupV', 'vcOpen', 'vcCancel', 'vcDismiss', 'vcAddItem', 'vcDelItem', 'vcPreview', 'vcCreate', 'bring', 'vreset', // Vehicles
  'launchSkip', 'launchOff', 'autoNow', 'autoref', 'backupNow', 'restore', // the automatic pass, the save backups
  'cfgcreate', 'cfgadd', 'cfgReset', 'cfgResetAll', 'cfgdel', 'cfgraw', 'cfgrestore', // Config
  'dbgo', 'dbprev', 'dbnext', 'runsql', 'execsql', // Database
];

function keysOfA() {
  const s = read('app.js'), out = [];
  let inA = false;
  for (const l of s.split('\n')) {
    if (l.startsWith('const A = {')) { inA = true; continue; }
    if (!inA) continue;
    if (l.startsWith('};')) break;
    const m = l.match(/^ {2}([A-Za-z0-9_]+):/);
    if (m) out.push(m[1]);
  }
  return out;
}

test('every key of the table A is named: kept (a filter or a fold) or removed (a write, or a tab that is not in the page)', () => {
  const a = keysOfA();
  assert.ok(a.length >= 140, 'the table A was read: ' + a.length + ' keys');
  assert.equal(new Set(KEPT).size, KEPT.length, 'KEPT has no key twice');
  assert.equal(new Set(REMOVED).size, REMOVED.length, 'REMOVED has no key twice');
  assert.deepEqual(KEPT.filter((k) => REMOVED.includes(k)), [], 'no key is both kept and removed');
  assert.deepEqual(a.filter((k) => !KEPT.includes(k) && !REMOVED.includes(k)), [], 'a key of A that is in neither list: decide whether it reads (KEPT) or writes (REMOVED)');
  assert.deepEqual([...KEPT, ...REMOVED].filter((k) => !a.includes(k)), [], 'a key named here that A does not have');
  assert.equal(a.length, KEPT.length + REMOVED.length);
});

// app.js is a classic script whose names are not on window: the test adds one line to its text that hands the few it needs to the test (the page itself is not changed)
const EXPOSE = ['', 'window.__t = { A, RO, RO_ACT, api, autoRefresh, get endAsk() { return endAsk; }, get tab() { return tab; }, get subPlayer() { return sub.player; }, get subChar() { return sub.char; }, get bsTab() { return bsTab; }, get askState() { return askState; }, get giveQueue() { return giveQueue; }, get LP() { return LP; }, dropAutoAt() { autoAt = 0; } };', ''].join(String.fromCharCode(10));
const expose = (src) => src + EXPOSE;

// ---- helpers --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------
// a page in read-only mode: the flag is set before app.js runs, and every way out of the window that is not a GET is recorded in `out`
function guard(out) {
  return (w) => {
    const f = w.fetch;
    w.fetch = (p, o = {}) => { const m = String((o && o.method) || 'GET').toUpperCase(); if (m !== 'GET') out.push(m + ' ' + p); return f(p, o); };
    w.XMLHttpRequest = function XHR() { out.push('XMLHttpRequest'); };
    w.WebSocket = function WS() { out.push('WebSocket'); };
    w.EventSource = function ES() { out.push('EventSource'); };
    w.navigator.sendBeacon = () => { out.push('sendBeacon'); return false; };
    w.HTMLFormElement.prototype.submit = () => { out.push('form submit'); };
    w.HTMLFormElement.prototype.requestSubmit = () => { out.push('form requestSubmit'); };
    w.open = () => { out.push('window.open'); return null; };
    w.HTMLAnchorElement.prototype.click = function () { if (this.hasAttribute('download')) out.push('download link'); };
  };
}
async function ro(opts = {}) {
  const out = [];
  const g = guard(out);
  const ui = await boot({ ...opts, patchApp: expose, pre: (w) => { w.TAU_READ_ONLY = true; g(w); if (opts.pre) opts.pre(w); } });
  ui.out = out;
  return ui;
}
const quiet = (ui, what) => {
  assert.deepEqual(ui.posted, [], (what || 'the page') + ': no POST was made');
  assert.deepEqual(ui.out, [], (what || 'the page') + ': no request that is not a GET, no beacon, socket, form or download was made');
};
const press = (ui, el, type = 'click') => el.dispatchEvent(new ui.w.MouseEvent(type, { bubbles: true, cancelable: true }));
const KEY = new Set(KEPT);

// ---- 2. the other families ------------------------------------------------------------------------------------------------------------------------------------------------------------------------
// what the page's handlers read besides data-act, and the controls that write in the Command Center files; none of them may be in the page, whatever is drawn
const FAMILIES = [
  '[data-confirm]', '[data-reveal]', '[data-export]', '[data-ibpick]', '[data-ibview]', '[data-ibmore]', '[data-ibq]', '[data-ibcat]', '[data-gpick]', '[data-cell]', '[data-autojob]', '[data-vcslot]', '[data-vcprev]', '[data-vcqty]', '[data-kitqty]',
  'input[data-item]', 'select[data-item]', 'input[data-faction]', '.cfgv', '.dbc', 'input[type="file"]', 'textarea', 'form', '[contenteditable]',
  '[data-lb]', '[data-lcb="settier"]', '[data-lcb="fac"]', '[data-lk="seat"]', '[data-lk="hall"]', '[data-lk="hpick"]', '.lcc-bd-pick', '.lcc-bd-act', '#lsb-fac', '#lsb-tad', '#lsb-trf', '.actbar', '#lsb-confirm',
  '.lcc-sp-op', '[data-op]', '.sk-pips button',
];
// a drop-down or a text box that stays: the filters and the group lists
const OK_FIELDS = new Set(['rsGrp', 'ctgrp', 'ctexp', 'crshowall', 'invq', 'jq', 'rsq', 'crq', 'ctq', 'skCharge', 'lcc-search']);
// the buttons that only move through what is shown
const NAV = '[data-tab], [data-sub], [data-bstab], [data-bsopen], [data-bsgrp], [data-invg], [data-ctf], [data-ctg], [data-rscat], [data-crcat], [data-skgrp], [data-jgrp], [data-goto], [data-vhopen], [data-vhtap], [data-lcs-lane], [data-lcs-go], .hn, .hcl';
// the keys of the Command Center board that only show or move: its filters, sort, layout, view and the pieces of its Filter menu. The keys that choose or set (settier, fac, seat, hall, hpick) are in FAMILIES and are in neither list.
const LCB_OK = new Set(['back', 'filter', 'gopath', 'layout', 'sel', 'sort']);
const LK_OK = new Set(['back', 'cat', 'cc', 'chip', 'chips', 'chipx', 'clearf', 'fbtn', 'fclose', 'fcnt', 'findbtn', 'fn', 'fpick', 'fpop', 'fsearch', 'gpick', 'hid', 'hn', 'hsearch', 'nums', 'pcnt', 'pop', 'popclose', 'ptitle', 'scrim', 'shown', 'shownsr', 'spick', 'total']);
const describe = (n) => n.tagName.toLowerCase() + (n.id ? '#' + n.id : '') + (n.className && typeof n.className === 'string' ? '.' + n.className.split(' ').join('.') : '') + [...n.attributes].filter((a) => a.name.startsWith('data-')).map((a) => '[' + a.name + (a.name === 'data-act' || a.name === 'data-lb' || a.name === 'data-lcb' || a.name === 'data-lk' ? '=' + a.value : '') + ']').join('');
const WRITE_WORDS = /^(Fill|Complete|Reopen|Apply|Make active|Set flag|Choose|Unfill|Give|Repair|Delete|Remove|Clear queue|Write now|Discard|Create|Refuel|Bring|Duplicate|Unlock|Learn|Reset|Max|Save|Add )/i;

function audit(ui, label) {
  const d = ui.doc, found = [];
  const add = (why, n) => { const m = why + ': ' + describe(n).slice(0, 150); if (!found.includes(m)) found.push(m); };
  for (const n of d.querySelectorAll('[data-act]')) if (!KEY.has(n.dataset.act)) add('a button that writes (data-act ' + n.dataset.act + ')', n);
  for (const sel of FAMILIES) for (const n of d.querySelectorAll(sel)) add('a control of the family ' + sel, n);
  for (const n of d.querySelectorAll('[data-lcb]')) if (!LCB_OK.has(n.dataset.lcb)) add('a board key that is not a filter or a way through (data-lcb ' + n.dataset.lcb + ')', n);
  for (const n of d.querySelectorAll('[data-lk]')) if (!LK_OK.has(n.dataset.lk)) add('a board key that is not a filter or a way through (data-lk ' + n.dataset.lk + ')', n);
  for (const n of d.querySelectorAll('select, input')) {
    const t = (n.getAttribute('type') || 'text').toLowerCase();
    if (!OK_FIELDS.has(n.id) && !['search'].includes(t)) add('a field that is not a filter', n);
  }
  for (const n of d.querySelectorAll('main button, #main button, #nav button, header button')) {
    if (n.matches(NAV) || (n.dataset.lcb && LCB_OK.has(n.dataset.lcb)) || (n.dataset.lk && LK_OK.has(n.dataset.lk)) || (n.dataset.act && KEY.has(n.dataset.act))) continue;
    if (n.id === 'verlabel') continue; // the version button opens the About box: a read
    if (n.closest('.tip, .tipbox, [role="tooltip"], .d-theme, [data-theme-menu], .theme-menu')) continue; // the help text of a mark and the colour choice of the browser
    add('a button that is not a filter, a fold or a way through the page', n);
  }
  for (const n of d.querySelectorAll('button')) if (WRITE_WORDS.test(text(n)) && !n.matches(NAV) && !(n.dataset.act && KEY.has(n.dataset.act))) add('a button named like a write', n);
  for (const n of d.querySelectorAll('a[href]')) if (/\/api\/|^blob:|^data:/.test(n.getAttribute('href')) || n.hasAttribute('download')) add('a link to the editor\'s api or a download', n);
  assert.deepEqual(found, [], label + ': nothing here changes the game or the editor');
  quiet(ui, label);
}

const PLAYER = ['character', 'crafting', 'research', 'buildingsets', 'customizations', 'skills', 'specialization', 'journey', 'bases', 'vehicles'];
const GONE_PLAYER = ['livemap', 'care', 'carepackage', 'admin', 'config', 'db', 'overview'];

// every button that only moves through what is shown, pressed in turn (each is looked up again after a draw)
async function crawlNav(ui, label) {
  for (const attr of ['data-skgrp', 'data-rscat', 'data-crcat', 'data-jgrp', 'data-ctf', 'data-invg', 'data-bsgrp', 'data-bstab']) {
    const n = ui.doc.querySelectorAll('[' + attr + ']').length;
    for (let i = 0; i < Math.min(n, 12); i++) {
      const el = ui.doc.querySelectorAll('[' + attr + ']')[i];
      if (!el) break;
      press(ui, el);
      await ui.settle();
      audit(ui, label + ' ' + attr + ' #' + i);
    }
  }
}

test('the allow-list of the page is exactly the kept keys, and the change events that stay are the filters', async () => {
  const ui = await ro();
  assert.deepEqual([...ui.w.__t.RO_ACT].sort(), [...KEPT].sort());
  const keys = [...Object.keys(ui.w.__t.A)];
  assert.deepEqual(keys.filter((k) => ui.w.__t.RO_ACT.has(k)).sort(), [...KEPT].sort(), 'every kept key has a handler');
});

test('the tabs: Player, Landsraad and Help only; the Player sub-tabs without Care package, Admin and the Overview', async () => {
  const ui = await ro();
  const tabs = [...ui.doc.querySelectorAll('#nav [data-tab]')].map((b) => b.dataset.tab);
  assert.deepEqual(tabs, ['player', 'landsraad', 'help']);
  const subs = [...ui.doc.querySelectorAll('[data-sub^="player:"]')].map((b) => b.dataset.sub.slice(7));
  assert.deepEqual(subs, PLAYER);
  const chars = [...ui.doc.querySelectorAll('[data-sub^="char:"]')].map((b) => b.dataset.sub.slice(5));
  assert.deepEqual(chars, ['inventory', 'reputation'], 'Character opens on Inventory; no Overview, no Care package');
  assert.ok(ui.doc.querySelector('[data-sub="char:inventory"].on'), 'Inventory is the page that is open');
  audit(ui, 'the first page');
});

test('every Player page is drawn and audited, with every filter, rail and fold pressed', async () => {
  const ui = await ro();
  for (const k of PLAYER) {
    press(ui, ui.doc.querySelector('[data-sub="player:' + k + '"]'));
    await ui.settle();
    audit(ui, 'Player > ' + k);
    if (k === 'character') for (const c of ['inventory', 'reputation']) { press(ui, ui.doc.querySelector('[data-sub="char:' + c + '"]')); await ui.settle(); audit(ui, 'Character > ' + c); await crawlNav(ui, 'Character > ' + c); }
    else await crawlNav(ui, 'Player > ' + k);
  }
  assert.equal(ui.doc.querySelector('#sumcard') && text(ui.doc.querySelector('#sumcard')).includes('Account and database ids'), false, 'no identity block');
});

test('Bases: the tabs are Power, Water and Inventory; no Land claim editor, no Structures, no backups card; the place is the region name', async () => {
  const ui = await ro();
  press(ui, ui.doc.querySelector('[data-sub="player:bases"]'));
  await ui.settle();
  audit(ui, 'Bases');
  const main = text(ui.doc.querySelector('#main'));
  assert.ok(!/Land claim editor|Structures|Whole save|backups/i.test(main), 'none of the removed cards or tabs: ' + main.slice(0, 200));
  const tabs = [...ui.doc.querySelectorAll('[data-bstab]')].map((b) => b.dataset.bstab);
  for (const t of tabs) assert.ok(['power', 'water', 'inventory'].includes(t), 'the base tab ' + t + ' stays');
  assert.ok(!/\bx\b.*\by\b/.test([...ui.doc.querySelectorAll('#main th')].map(text).join(' ')), 'no coordinate columns');
  await crawlNav(ui, 'Bases');
});

test('Vehicles: no coordinates, no Create form, no repair or refuel', async () => {
  const ui = await ro();
  press(ui, ui.doc.querySelector('[data-sub="player:vehicles"]'));
  await ui.settle();
  audit(ui, 'Vehicles');
  const main = text(ui.doc.querySelector('#main'));
  assert.ok(!/Create|Bring to me|Duplicate|Repair All|Refuel/i.test(main), 'no write words on the page: ' + main.slice(0, 200));
});

for (const view of ['board', 'classic']) for (const layout of ['grid', 'list']) {
  test(`Landsraad (${view}, ${layout}): the board, the Inspector and the term are drawn without a control that writes`, async () => {
    const ui = await ro({ get: { '/api/landsraad': synthetic() }, local: { tab: 'landsraad', 'lsb.view': view, 'lsb.layout': layout } });
    await ui.settle();
    assert.ok(ui.doc.querySelector('#lsb'), 'the Landsraad page is drawn');
    audit(ui, 'Landsraad');
    // the same board, the same Inspector: a House card is there, and its tier boxes are marks that are not buttons
    const cards = ui.doc.querySelectorAll('.lcc-bd-cell, .lcc-bd-row');
    assert.ok(cards.length > 0, 'the Houses are drawn');
    for (const t of ui.doc.querySelectorAll('.lcc-hc-t, .lcc-bd-tier')) assert.notEqual(t.tagName, 'BUTTON', 'a tier box is not a button');
    // open each House in turn (the Inspector is the right-hand panel) and look again
    const sels = [...ui.doc.querySelectorAll('[data-lcb="sel"], .lcc-bd-cell [data-fk^="ht:"]')].slice(0, 6);
    for (const s of sels) { press(ui, s); await ui.settle(); audit(ui, 'Landsraad, a House open'); }
    // the term and the decrees: text only
    const term = ui.doc.querySelector('#lcc-term');
    if (term) assert.equal(term.querySelectorAll('select, button[data-lb], [data-lb]').length, 0, 'no decree box, Apply, Make active or flag button');
    // every button that is left is pressed: nothing is written
    for (const b of [...ui.doc.querySelectorAll('#lsb button, #lsb [role="button"], #lsb [role="radio"]')].slice(0, 80)) { if (b.isConnected) press(ui, b); await ui.settle(); }
    quiet(ui, 'Landsraad, every button pressed');
  });
}

test('Landsraad: the keys that choose, fill, complete, reopen and set a tier do nothing when they are sent', async () => {
  const ui = await ro({ get: { '/api/landsraad': synthetic() }, local: { tab: 'landsraad', 'lsb.layout': 'grid' } });
  await ui.settle();
  const host = ui.doc.querySelector('#lsb');
  assert.ok(host);
  for (const k of ['tier', 'qa', 'pick', 'pickno', 'bulk', 'cyes', 'cno', 'tapply', 'tmk', 'tflags', 'tflag', 'map', 'fac', 'tad', 'trf']) {
    const b = ui.doc.createElement('button');
    b.setAttribute('data-lb', k); b.setAttribute('data-id', '1'); b.setAttribute('data-t', '1'); b.setAttribute('data-do', 'fill'); b.setAttribute('data-d', '1');
    host.appendChild(b);
    press(ui, b);
    const s = ui.doc.createElement('select'); s.setAttribute('data-lb', k); s.value = '1'; host.appendChild(s);
    s.dispatchEvent(new ui.w.Event('change', { bubbles: true }));
    const c = ui.doc.createElement('input'); c.type = 'checkbox'; c.setAttribute('data-lb', k); c.setAttribute('data-id', '1'); c.checked = true; host.appendChild(c);
    c.dispatchEvent(new ui.w.Event('change', { bubbles: true }));
  }
  await ui.settle();
  quiet(ui, 'Landsraad, planted keys');
  assert.equal(ui.w.__t.LP.confirm, null, 'no question was asked');
  assert.equal(ui.w.__t.LP.pick.size, 0, 'no House was chosen');
});

// ---- the page's own state ------------------------------------------------------------------------------------------------------------------------------------------------------------------------
test('the identity block is not drawn: no id, no heading, in any Player page', async () => {
  const s = fixtures['/api/player/summary'];
  assert.ok(s, 'the summary fixture');
  const ids = [...Object.values(s.body.identity || {}), ...Object.values(s.body.ids || {})].map(String).filter((v) => v.length > 3 && !/^(steam|epic|xbox|psn|true|false|null)$/i.test(v));
  assert.ok(ids.length, 'the fixture holds ids to look for');
  const ui = await ro();
  for (const k of PLAYER) {
    press(ui, ui.doc.querySelector('[data-sub="player:' + k + '"]'));
    await ui.settle();
    const html = ui.doc.documentElement.outerHTML;
    for (const id of ids) assert.ok(!html.includes(id), 'the id is not in the page (' + k + ')');
    assert.ok(!/Account and database ids|Platform ID|Funcom ID|FLS ID/i.test(ui.doc.body.textContent), 'no heading or label of the identity block (' + k + ')');
    assert.equal(ui.doc.querySelectorAll('details.ids, [data-reveal]').length, 0);
  }
});

test('a stored tab or sub-tab of the editor that the page does not have is brought back to one it has', async () => {
  for (const tab of ['livemap', 'config', 'db', 'admin', 'nonsense']) {
    const ui = await ro({ local: { tab } });
    await ui.settle();
    assert.equal(ui.w.__t.tab, 'player', tab + ' opens the Player tab');
    assert.deepEqual([...ui.doc.querySelectorAll('#nav [data-tab]')].map((b) => b.dataset.tab), ['player', 'landsraad', 'help']);
    audit(ui, 'a stored tab ' + tab);
  }
});

test('a planted way to a page the mode does not have is brought back to a page it has', async () => {
  const ui = await ro();
  const go = async (attr, val, check) => {
    const b = ui.doc.createElement('button');
    b.setAttribute(attr, val);
    ui.doc.querySelector('#main').appendChild(b);
    press(ui, b);
    await ui.settle();
    check();
    audit(ui, attr + '=' + val);
  };
  await go('data-sub', 'player:admin', () => assert.ok(PLAYER.includes(ui.w.__t.subPlayer), 'Player > admin'));
  await go('data-sub', 'player:livemap', () => assert.ok(PLAYER.includes(ui.w.__t.subPlayer)));
  await go('data-sub', 'char:overview', () => assert.ok(['inventory', 'reputation'].includes(ui.w.__t.subChar), 'Overview'));
  await go('data-sub', 'char:carepackage', () => assert.ok(['inventory', 'reputation'].includes(ui.w.__t.subChar), 'Care package'));
  await go('data-sub', 'db:browse', () => assert.equal(ui.w.__t.tab, 'player'));
  await go('data-tab', 'config', () => assert.ok(['player', 'landsraad', 'help'].includes(ui.w.__t.tab), 'Config'));
  await go('data-tab', 'db', () => assert.ok(['player', 'landsraad', 'help'].includes(ui.w.__t.tab), 'Database'));
  await go('data-tab', 'livemap', () => assert.ok(['player', 'landsraad', 'help'].includes(ui.w.__t.tab), 'Saved map'));
  await go('data-goto', 'admin:x', () => assert.ok(PLAYER.includes(ui.w.__t.subPlayer)));
  await go('data-goto', 'character:overview', () => assert.ok(['inventory', 'reputation'].includes(ui.w.__t.subChar)));
  press(ui, ui.doc.querySelector('[data-sub="player:bases"]'));
  await ui.settle();
  await go('data-bstab', 'claim', () => assert.ok(['power', 'water', 'inventory'].includes(ui.w.__t.bsTab), 'Land claim editor'));
  await go('data-bstab', 'structures', () => assert.ok(['power', 'water', 'inventory'].includes(ui.w.__t.bsTab), 'Structures'));
});

// ---- 4. planted controls ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------
test('planted: a button for every key of A is pressed (and keyed) and nothing is sent', async () => {
  const ui = await ro();
  const main = ui.doc.querySelector('#main');
  for (const k of keysOfA()) {
    const b = ui.doc.createElement('button');
    for (const [a, v] of Object.entries({ 'data-act': k, 'data-id': '1', 'data-name': 'x', 'data-t': '1', 'data-d': '1', 'data-fk': 'x', 'data-base': '1', 'data-kind': 'x', 'data-n': '1' })) b.setAttribute(a, v);
    main.appendChild(b);
    press(ui, b);
    b.dispatchEvent(new ui.w.KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true }));
    b.dispatchEvent(new ui.w.KeyboardEvent('keydown', { key: ' ', bubbles: true, cancelable: true }));
    await ui.settle();
  }
  await ui.settle();
  quiet(ui, 'every key of A pressed');
});

test('planted: a box of every family is changed, typed in, keyed and nothing is sent', async () => {
  const ui = await ro();
  const main = ui.doc.querySelector('#main');
  const plant = (tag, attrs, type) => {
    const n = ui.doc.createElement(tag);
    if (type) n.type = type;
    for (const [a, v] of Object.entries(attrs)) n.setAttribute(a, v);
    main.appendChild(n);
    return n;
  };
  const boxes = [
    plant('input', { 'data-item': '1', 'data-field': 'stack', 'data-name': 'x' }, 'number'),
    plant('input', { 'data-faction': '1', 'data-name': 'x' }, 'number'),
    plant('input', { class: 'cfgv', 'data-section': 's', 'data-key': 'k', 'data-line': '1' }),
    plant('input', { class: 'dbc', 'data-rowid': '1', 'data-col': 'c', 'data-kind': 'x' }),
    plant('input', { id: 'kitFile' }, 'file'), plant('input', { id: 'baseFile' }, 'file'),
    plant('select', { id: 'cfgsel' }), plant('select', { id: 'dbsel' }), plant('select', { id: 'vcClass' }), plant('select', { id: 'vcTpl' }), plant('select', { id: 'gt' }), plant('select', { id: 'kitItem' }), plant('select', { id: 'tmap' }), plant('select', { id: 'tdsel' }),
    plant('input', { 'data-autojob': 'x' }, 'checkbox'), plant('input', { id: 'rcSolido' }, 'checkbox'), plant('input', { id: 'skCharge' }, 'checkbox'),
    plant('input', { 'data-vcslot': '1' }), plant('input', { 'data-vcprev': '1' }), plant('input', { id: 'lcLvl' }, 'number'),
    plant('input', { id: 'skPts' }, 'number'), plant('input', { id: 'gq' }, 'number'), plant('input', { id: 'bq' }, 'number'), plant('input', { id: 'dbq' }), plant('input', { id: 'kitName' }),
  ];
  for (const b of boxes) {
    if (b.tagName === 'INPUT' && b.type !== 'file') { try { b.value = b.type === 'number' ? '7' : 'x'; } catch (e) { /* a box with no value */ } }
    b.dispatchEvent(new ui.w.Event('input', { bubbles: true }));
    b.dispatchEvent(new ui.w.Event('change', { bubbles: true }));
    for (const key of ['Enter', 'Escape', ' ']) b.dispatchEvent(new ui.w.KeyboardEvent('keydown', { key, bubbles: true, cancelable: true }));
    b.dispatchEvent(new ui.w.FocusEvent('blur'));
  }
  const ex = plant('a', { 'data-export': 'csv', href: '/api/db/export?table=x' });
  press(ui, ex);
  for (const sel of ['[data-confirm]', '[data-reveal]', '[data-ibpick]', '[data-ibview]', '[data-cell]', '[data-vcqty]', '[data-kitqty]']) { const n = plant('button', { [sel.slice(1, -1)]: 'x' }); press(ui, n); }
  await ui.settle();
  quiet(ui, 'every family planted');
  assert.deepEqual(ui.fetchedUrls.filter((u) => /export|\/api\/db\//.test(u)), [], 'no export or table request was made');
});

test('the page on its own: the status poll, the auto-refresh and the timers write nothing', async () => {
  const ui = await ro();
  const o = { changedOnDisk: true, pending: [], dirty: false, saveBlocked: false, path: 'x.db', live: true };
  ui.w.__t.dropAutoAt();
  await ui.w.__t.autoRefresh(o);
  await ui.wait(120);
  await ui.settle();
  quiet(ui, 'the auto-refresh');
  assert.ok(!ui.fetched.includes('/api/save/discard'));
  // the queue of the editor, the banners and the header are not part of the page
  for (const sel of ['#pending', '#savedmark', '#btnDiscard', '#savename', '#notlive', '#launchpass', '#rowarn', '#autorefresh']) assert.equal(ui.doc.querySelector(sel), null, sel + ' is not in the page');
  assert.equal(ui.w.__t.giveQueue.length, 0);
});

test('api(): a request with a body is refused as the editor refuses a 409, and is never sent', async () => {
  const ui = await ro();
  for (const body of [{}, { a: 1 }, null, 0, '', [], false]) {
    let err = null;
    try { await ui.w.__t.api('/api/anything', body); } catch (e) { err = e; }
    assert.ok(err, 'refused for ' + JSON.stringify(body));
    assert.equal(err.code, 'read_only');
    assert.equal(err.status, 409);
  }
  assert.deepEqual(ui.posted, []);
  assert.deepEqual(ui.out, []);
  const before = ui.fetched.length;
  const r = await ui.w.__t.api('/api/about');
  assert.ok(r, 'a GET still answers');
  assert.equal(ui.fetched.length, before + 1);
});

// ---- 5. every handler, called directly -------------------------------------------------------------------------------------------------------------------------------------------------------
test('every handler of A, called directly with every question answered Yes, writes nothing', async () => {
  const ui = await ro();
  const keys = keysOfA().filter((k) => !KEY.has(k));
  assert.ok(keys.length >= 120);
  const w = ui.w;
  for (const k of keys) {
    const p = Promise.resolve().then(() => w.__t.A[k]({ id: '1', name: 'x', t: '1', d: '1', fk: 'x', base: '1', kind: 'x', n: '1' })).catch(() => {});
    await new Promise((r) => w.setTimeout(r, 0));
    for (let i = 0; i < 3; i++) { // a question the handler opened is answered Yes, as a person would
      if (!w.__t.askState) break;
      try { w.__t.endAsk(true); } catch (e) { /* the question was closed */ }
      await new Promise((r) => w.setTimeout(r, 0));
    }
    await Promise.race([p, new Promise((r) => w.setTimeout(r, 15))]);
  }
  await ui.settle();
  quiet(ui, 'every handler called');
});

// ---- 6. the source ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------
test('the scripts of the page have no way to send a request but api() and the named reads', () => {
  const files = ['app.js', 'html.js', 'help.js', 'theme-menu.js', 'livemap.js', 'lcc/lcc.js', 'lcc/lcc-model.js', 'lcc/lcc-board.js', 'lcc/lcc-spec.js', 'lcc/lcc-term.js'].filter((f) => fs.existsSync(path.join(stat, f)));
  assert.ok(files.length >= 8);
  const strip = (s) => s.split('\n').filter((l) => !/^\s*\/\//.test(l)).join('\n');
  const bad = [];
  for (const f of files) {
    const s = strip(read(f));
    for (const re of [/XMLHttpRequest/, /sendBeacon/, /new\s+EventSource/, /new\s+WebSocket/, /\.submit\s*\(/, /requestSubmit/, /window\.open\s*\(/, /method\s*:\s*['"](?!GET)/i, /importScripts/, /new\s+Worker/]) if (re.test(s)) bad.push(f + ' has ' + re);
  }
  assert.deepEqual(bad, []);
  // fetch: the one in api() and the six reads below; a new one has to be named here (and be a GET)
  const fetches = {};
  for (const f of files) fetches[f] = (strip(read(f)).match(/\bfetch\s*\(/g) || []).length;
  assert.deepEqual(Object.fromEntries(Object.entries(fetches).filter(([, n]) => n)), { 'app.js': 7 }, 'the calls of fetch: api(), three picture maps, the base backup file and the base export file (their buttons are not in the page), the table export (not in the page)');
  const app = strip(read('app.js'));
  for (const m of app.matchAll(/\bfetch\s*\(([^)]*)\)/g)) assert.ok(!/method/i.test(m[1]) || /^path, opt$/.test(m[1].trim()), 'a fetch with a method of its own: ' + m[0]);
});

test('the page the editor serves has the flag unset: the host page sets it before app.js, nothing in the scripts turns it on', () => {
  for (const f of ['app.js', 'html.js', 'help.js', 'theme-menu.js', 'livemap.js', 'lcc/lcc.js', 'lcc/lcc-model.js', 'lcc/lcc-board.js', 'lcc/lcc-spec.js', 'lcc/lcc-term.js']) {
    const s = read(f).split('\n').filter((l) => !/^\s*\/\//.test(l)).join('\n');
    assert.ok(!/TAU_READ_ONLY\s*=[^=]/.test(s), f + ' never sets the flag');
  }
  assert.ok(!/TAU_READ_ONLY/.test(read('index.html')), 'the editor\'s own page does not set the flag');
});

// ---- the editor as it always was ---------------------------------------------------------------------------------------------------------------------------------------------------------------------
async function normal(opts = {}) { return boot({ ...opts, patchApp: expose }); }

test('normal mode: the tabs, the sub-tabs and the header are all there, and a write is sent', async () => {
  const ui = await normal();
  assert.equal(ui.w.__t.RO, false);
  assert.deepEqual([...ui.doc.querySelectorAll('#nav [data-tab]')].map((b) => b.dataset.tab), ['player', 'livemap', 'landsraad', 'config', 'db', 'help']);
  const subs = [...ui.doc.querySelectorAll('[data-sub^="player:"]')].map((b) => b.dataset.sub.slice(7));
  assert.deepEqual(subs, [...PLAYER.slice(0, 10), 'admin']);
  assert.deepEqual([...ui.doc.querySelectorAll('[data-sub^="char:"]')].map((b) => b.dataset.sub.slice(5)), ['overview', 'inventory', 'reputation', 'carepackage']);
  for (const sel of ['#btnDiscard', '#autorefresh', '#pending', '#savedmark']) assert.ok(ui.doc.querySelector(sel), sel + ' is in the page');
  assert.equal(keysOfA().length, KEPT.length + REMOVED.length);
  assert.equal(Object.keys(ui.w.__t.A).length, KEPT.length + REMOVED.length);
  await ui.w.__t.api('/api/anything', { a: 1 });
  assert.deepEqual(ui.posted, [{ path: '/api/anything', body: { a: 1 } }], 'a POST is sent as it always was');
});

test('normal mode: every write control is still drawn on the pages that had one', async () => {
  const ui = await normal();
  const acts = new Set();
  for (const k of ['character', 'crafting', 'research', 'buildingsets', 'customizations', 'skills', 'specialization', 'journey', 'bases', 'vehicles']) {
    press(ui, ui.doc.querySelector('[data-sub="player:' + k + '"]'));
    await ui.settle();
    for (const n of ui.doc.querySelectorAll('[data-act]')) acts.add(n.dataset.act);
  }
  const writes = [...acts].filter((k) => !KEY.has(k));
  assert.ok(writes.length >= 15, 'the write buttons of the pages are drawn: ' + writes.join(', '));
  assert.ok(ui.doc.querySelector('#sumcard') && /Account and database ids/.test(text(ui.doc.querySelector('#sumcard'))) || /Account and database ids/.test(ui.doc.body.textContent), 'the identity block is drawn');
});

test('normal mode: the Landsraad page keeps its tier boxes, its action bar and the term controls', async () => {
  const ui = await normal({ get: { '/api/landsraad': synthetic() }, local: { tab: 'landsraad', 'lsb.layout': 'grid' } });
  await ui.settle();
  assert.ok(ui.doc.querySelectorAll('[data-lb="tier"]').length > 0, 'the tier boxes are buttons');
  assert.ok(ui.doc.querySelector('#lsb [data-bar="act"], #lsb .lcc-k-cmd'), 'the action bar');
  assert.ok(ui.doc.querySelector('#lsb-tad') && ui.doc.querySelector('#lsb-trf'), 'the decree and faction boxes');
  assert.ok(ui.doc.querySelector('[data-lb="tapply"]'), 'Apply');
});

test('normal mode: any value of the flag but the boolean true leaves the editor as it was', async () => {
  for (const v of ['true', 1, 'yes', {}, undefined, false]) {
    const ui = await boot({ patchApp: expose, pre: (w) => { if (v !== undefined) w.TAU_READ_ONLY = v; } });
    assert.equal(ui.w.__t.RO, false, String(v));
    assert.ok(ui.doc.querySelector('[data-tab="config"]'), 'Config is there for ' + String(v));
    closeAll();
  }
});
