// #1486: every search box that matches item or recipe names goes through ONE normaliser (searchKey / searchWords / searchHit in app.js): apostrophes of any kind, hyphens and other
// punctuation a player skips are dropped from BOTH the query and the name, so menols, menol's and menol’s find the same Menol's items and dartgrooved, dart grooved and Dart-grooved find the
// same Dart-grooved ones. Compare only: a shown name, an id and what is sent never change. Every box is driven here the way a player does it; each test closes its window (afterEach).
import test, { afterEach } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { boot, closeAll } from './boot.mjs';

afterEach(closeAll);

const here = path.dirname(fileURLToPath(import.meta.url));
const fixtureState = () => JSON.parse(fs.readFileSync(process.env.UI_FIXTURES_FILE || path.join(process.env.UI_FIXTURES_DIR || path.join(here, 'fixtures'), 'ui-fixtures.json'), 'utf8'))['/api/save/state'].body;
const q = (ui, sel) => ui.doc.querySelector(sel);
const qa = (ui, sel) => [...ui.doc.querySelectorAll(sel)];
const fire = (ui, el, type) => el.dispatchEvent(new ui.w.Event(type, { bubbles: true }));

// The names: a curly-apostrophe name, a straight-apostrophe name, a hyphenated one, one spelled with a space and a plain one.
const MENOL = 'Menol’s Blade';
const FREMEN = "Fremen's Knife";
const DART_H = 'Dart-grooved Rifle';
const DART_S = 'Dart grooved Pistol';
const PLAIN = 'Plain Rifle';
const NAMES = [MENOL, FREMEN, DART_H, DART_S, PLAIN];
const MENOL_SPELLINGS = ['menols', "menol's", 'menol’s', 'Menol‘s', 'MENOLS BLADE', "menol's blade", 'menols-blade', 'menol s'];
const DART_SPELLINGS = ['dartgrooved', 'dart grooved', 'Dart-grooved', 'dart–grooved', 'DART_GROOVED', 'dart.grooved'];
const sorted = (a) => [...a].sort();

// One scenario per box: `read()` returns the names the box shows now.
async function scenario(set, read) {
  for (const s of MENOL_SPELLINGS) { await set(s); assert.deepEqual(read(), [MENOL], 'Menol: ' + s); }
  for (const s of ["fremens", "fremen's", 'fremen’s']) { await set(s); assert.deepEqual(read(), [FREMEN], 'Fremen: ' + s); }
  for (const s of DART_SPELLINGS) { await set(s); assert.deepEqual(sorted(read()), sorted([DART_H, DART_S]), 'Dart: ' + s); }
  await set('dartgrooved rifle'); assert.deepEqual(read(), [DART_H], 'a name and a skipped hyphen together');
  await set('plain'); assert.deepEqual(read(), [PLAIN]);
  await set('zzzz'); assert.deepEqual(read(), [], 'a word that is in no name still finds nothing');
}

test('the shared normaliser: the helpers fold apostrophes, hyphens and other punctuation and leave letters and digits', async () => {
  const ui = await boot({});
  const w = ui.w;
  assert.equal(w.searchKey("Menol's"), 'menols');
  assert.equal(w.searchKey('Menol’s'), 'menols');
  assert.equal(w.searchKey('Dart-grooved  Rifle'), 'dartgrooved rifle');
  assert.equal(w.searchKey('  Mk 5 (Unique) / x_y.z  '), 'mk 5 unique xyz');
  assert.equal(w.searchKey(null), '');
  assert.deepEqual(JSON.parse(JSON.stringify(w.searchWords("Menol's  blade"))), ['menols', 'blade']);
  assert.deepEqual(JSON.parse(JSON.stringify(w.searchWords("  -  '"))), [], 'only punctuation is no search');
  assert.equal(w.searchHit(w.searchKey('Dart grooved Pistol'), w.searchWords('dartgrooved')), true, 'a space the player left out');
  assert.equal(w.searchHit(w.searchKey('Dart-grooved Rifle'), w.searchWords('dart grooved')), true, 'a hyphen the player typed as a space');
  assert.equal(w.searchHit(w.searchKey('Plain Rifle'), w.searchWords('dartgrooved')), false);
  assert.equal(w.searchHit('anything', []), true, 'no terms match everything');
  // the exact-name lookups keep their stricter fold: no two different names become one there
  assert.notEqual(w.foldName('Dart-grooved Rifle'), w.foldName('Dart grooved Rifle'));
});

test('Give item browser (the filter of givePicker): the three apostrophe spellings and the punctuation-free spellings find the same items; names and ids are unchanged', async () => {
  const cat = NAMES.map((name, i) => ({ id: 'Item_' + i, name, category: 'weapons' }));
  const inv = { items: [], inventories: [{ id: 1, inventory_type: 0, max_item_count: 5, max_item_volume: 1000 }], templates: [] };
  const ui = await boot({ get: { '/api/catalog/items': cat, '/api/player/inventory': inv } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="char:inventory"]'); await ui.settle();
  const f = q(ui, '#gt-q');
  await scenario((v) => { f.value = v; fire(ui, f, 'input'); }, () => qa(ui, '#gt-grid [data-ibpick]').map((c) => c.querySelector('.ib-name').textContent));
  f.value = 'menols'; fire(ui, f, 'input');
  const card = q(ui, '#gt-grid [data-ibpick]');
  assert.equal(card.dataset.ibpick, 'Item_0', 'the id is the item\'s own');
  assert.equal(card.querySelector('.ib-name').textContent, MENOL, 'the name is shown as the game spells it');
  // the category and id are still searched
  f.value = 'item_2'; fire(ui, f, 'input');
  assert.deepEqual(qa(ui, '#gt-grid [data-ibpick]').map((c) => c.dataset.ibpick), ['Item_2']);
});

test('Character > Inventory filter: the same spellings find the same carried items', async () => {
  const cat = NAMES.map((name, i) => ({ id: 'Item_' + i, name, category: 'weapons' }));
  const items = NAMES.map((_, i) => ({ id: 100 + i, template_id: 'Item_' + i, inventory_type: 0, position_index: i, stack_size: 1, quality_level: 0, inventory_id: 1 }));
  const inv = { items, inventories: [{ id: 1, inventory_type: 0, max_item_count: 20, max_item_volume: 1000 }], templates: [] };
  const ui = await boot({ get: { '/api/catalog/items': cat, '/api/player/inventory': inv } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="char:inventory"]'); await ui.settle();
  const shown = () => qa(ui, 'input[data-field="stack_size"]').map((e) => e.dataset.name);
  const set = async (v) => { q(ui, '#invq').value = v; ui.click('[data-act="invfilter"]'); await ui.settle(); };
  await set('');
  assert.deepEqual(shown(), NAMES, 'without a filter every carried item is listed');
  await scenario(set, shown);
});

test('Crafting filter: the same spellings find the same recipes', async () => {
  const rows = NAMES.map((name, i) => ({ recipeId: 'Recipe_' + i, name, category: 'Combat', source: 'Research', known: false, limited: false, uses: 0 }));
  const ui = await boot({ get: { '/api/player/crafting': { rows } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:crafting"]'); await ui.settle();
  const set = async (v) => { q(ui, '#crq').value = v; ui.click('[data-act="crfilter"]'); await ui.settle(); };
  await scenario(set, () => NAMES.filter((n, i) => q(ui, '#crout').textContent.includes('Recipe_' + i)));
});

test('Research filter: the same spellings find the same entries', async () => {
  const rr = (o) => ({ itemKey: 'RCP_X', name: 'X', category: 'Combat', productGroup: 'Iron Products', type: 'Recipe', state: 'NotPurchased', isNew: false, unlockKind: 'recipe', unlockId: 'X', purchased: false, materialized: false, unlocked: false, needsRepair: false, actionable: true, ...o });
  const rows = NAMES.map((name, i) => rr({ itemKey: 'RCP_Key' + i, name, unlockId: 'K' + i }));
  const ui = await boot({ get: { '/api/player/research': { rows } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:research"]'); await ui.settle();
  const set = async (v) => { q(ui, '#rsq').value = v; ui.click('[data-act="rsfilter"]'); await ui.settle(); };
  await scenario(set, () => NAMES.filter((n, i) => qa(ui, '#rsout tbody tr').some((tr) => tr.textContent.includes('RCP_Key' + i))));
});

test('Customizations filter: the same spellings find the same cosmetics', async () => {
  const row = (o) => ({ id: 'X', name: 'X', group: 'Other cosmetics', groupId: 'other', learned: false, inInventory: false, inCatalog: true, unlockable: true, unlocked: false, ...o });
  const c = { libraryAvailable: true, libraryCount: 5, groups: [{ id: 'other', name: 'Other cosmetics', count: 5, requirement: 'Entitlement controlled' }], rows: NAMES.map((name, i) => row({ id: 'Cos_' + i, name })) };
  const ui = await boot({ get: { '/api/player/customizations': c, '/api/save/state': { ...fixtureState(), saveBlocked: false, blockReason: '', dirty: false } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:customizations"]'); await ui.settle();
  const set = async (v) => { q(ui, '#ctq').value = v; ui.click('[data-act="ctfilter"]'); await ui.settle(); };
  await scenario(set, () => NAMES.filter((n, i) => qa(ui, '#ctout tr, #ctout li, #ctout td').some((e) => e.textContent.includes('Cos_' + i))));
});

test('Skills filter: the same spellings find the same skills', async () => {
  const m = (o) => ({ id: 'Skills.Ability.X', name: 'X', school: 'Trooper', kind: 'Ability', type: 'Ability', rank: 0, max: 3, spent: 0, ladder: [1, 4, 8], known: true, tree: 0, order: 1, top: false, ...o });
  const modules = NAMES.map((name, i) => m({ id: 'Skills.Ability.S' + i, name, order: i }));
  const data = { total: 100, unspent: 20, spent: 15, schools: [{ key: 'Trooper', label: 'Trooper' }], trees: { Trooper: ['Gunnery'] }, modules, resetCount: 4 };
  const ui = await boot({ get: { '/api/player/skills': data, '/skill-pictures/map.json': { icons: [], skills: {}, schools: {} } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:skills"]'); await ui.settle();
  await ui.settle();
  const set = async (v) => { const b = q(ui, '#skQ'); b.value = v; fire(ui, b, 'input'); await ui.settle(); };
  await scenario(set, () => qa(ui, '.sk-nm').map((n) => n.textContent));
});

test('every name filter in app.js (Journey, Research, Crafting, Customizations, Skills, the item browser) matches through searchHit, and none compares lower-cased text by itself', async () => {
  const src = fs.readFileSync(path.join(here, '..', 'internal', 'web', 'static', 'app.js'), 'utf8');
  // every filter over names goes through searchKey: no box lower-cases and compares on its own any more
  assert.ok(!/toLowerCase\(\)\.includes\(/.test(src.replace(/\/\/.*$/gm, '')), 'no search box compares lower-cased text by itself');
  for (const fn of ['journeyList', 'researchList', 'craftingList', 'catalogList', 'skMatch', 'ibList']) {
    const i = src.indexOf('function ' + fn) >= 0 ? src.indexOf('function ' + fn) : src.indexOf('const ' + fn);
    assert.ok(i >= 0, fn + ' exists');
    const body = src.slice(i, i + 2500);
    assert.ok(/searchHit\(/.test(body), fn + ' matches through searchHit');
  }
});
