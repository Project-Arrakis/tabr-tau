// #1412: the game spells many item names with a typographic apostrophe (U+2019) and a keyboard types a straight one. Name matching folds both the query and the name
// (lower case, apostrophe look-alikes to the straight one) and never changes a shown name, an id or what is sent.
import test, { afterEach } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { boot, closeAll } from './boot.mjs';

afterEach(closeAll);

const here = path.dirname(fileURLToPath(import.meta.url));
const CURLY = 'Smuggler’s Stillsuit Boots';
const CAT = [
  { id: 'Boots_Smug', name: CURLY, category: 'clothing' },
  { id: 'Boots_Plain', name: 'Plain Boots', category: 'clothing' },
  { id: 'Knife_Straight', name: "Fremen's Knife", category: 'weapons' }, // a name the game spells with a straight apostrophe
];
const INV = { items: [], inventories: [{ id: 1, inventory_type: 0, max_item_count: 5, max_item_volume: 1000 }], templates: [] };
const OK = { ok: true, requested: 1, given: 1, reason: '', limit: '', outcome: 'written' };
async function open(catalog = CAT, post = {}) {
  const ui = await boot({ get: { '/api/catalog/items': catalog, '/api/player/inventory': INV }, post: { '/api/player/give': OK, ...post } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="char:inventory"]'); await ui.settle();
  return ui;
}
const q = (ui, sel) => ui.doc.querySelector(sel);
const fire = (ui, el, type) => el.dispatchEvent(new ui.w.Event(type, { bubbles: true }));
const setFilter = (ui, v) => { const el = q(ui, '#gt-q'); el.value = v; fire(ui, el, 'input'); };
const ids = (ui) => [...ui.doc.querySelectorAll('#gt-grid [data-ibpick]')].map((c) => c.dataset.ibpick);
const spellings = (name) => [...new Set([name, name.replace(/’/g, "'"), name.replace(/’/g, '‘'), name.replace(/’/g, 'ʼ'), name.replace(/’/g, '′')])];

test('#1412: the item browser filter finds a curly-apostrophe name typed with a straight one, and the other way round', async () => {
  const ui = await open();
  for (const t of ["smuggler's", 'smuggler’s', 'Smuggler’s Stillsuit', "SMUGGLER'S STILLSUIT BOOTS", 'smuggler‘s', 'smugglerʼs']) {
    setFilter(ui, t);
    assert.deepEqual(ids(ui), ['Boots_Smug'], t);
  }
  setFilter(ui, 'fremen’s');
  assert.deepEqual(ids(ui), ['Knife_Straight'], 'a straight-apostrophe name is found by the curly spelling too');
  setFilter(ui, "fremen's");
  assert.deepEqual(ids(ui), ['Knife_Straight']);
  setFilter(ui, 'smugglers'); // no apostrophe at all finds it too since #1486 (the filter drops apostrophes from both sides; the exact-name lookup below still does not guess)
  assert.deepEqual(ids(ui), ['Boots_Smug']);
});

test('#1412: the shown name, the id and what Give sends are unchanged; the typed straight spelling resolves to the item', async () => {
  const ui = await open();
  setFilter(ui, "smuggler's");
  assert.equal(q(ui, '#gt-grid .ib-name').textContent, CURLY, 'the name is shown as the game spells it');
  assert.ok([...ui.doc.querySelectorAll('#gt-dl option')].some((o) => o.value === CURLY), 'the drop-down lists the name as it is');
  for (const t of [CURLY, "Smuggler's Stillsuit Boots", "smuggler's stillsuit boots"]) {
    q(ui, '#gt').value = t; q(ui, '#gq').value = '1';
    ui.click('[data-act="give"]'); await ui.settle();
    assert.equal(ui.posted.filter((x) => x.path === '/api/player/give').pop().body.template_id, 'Boots_Smug', t);
  }
  q(ui, '#gt').value = 'Smugglers Stillsuit Boots'; q(ui, '#gq').value = '1';
  const n = ui.posted.length;
  ui.click('[data-act="give"]'); await ui.settle();
  assert.equal(ui.posted.length, n, 'a name that is not an item still sends nothing');
});

test('#1412: the filter box: Enter on a straight spelling picks the item that the curly name is', async () => {
  const ui = await open();
  const f = q(ui, '#gt-q');
  f.value = "smuggler's stillsuit boots"; fire(ui, f, 'input');
  f.dispatchEvent(new ui.w.KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true })); await ui.settle();
  assert.equal(q(ui, '#gt').value, CURLY);
});

test('#1412: the shipped catalog: every name with an apostrophe is found by every spelling, in the browser and in the Give box, and no two names fold to one', async () => {
  const items = JSON.parse(fs.readFileSync(path.join(here, '..', 'internal', 'catalog', 'items.json'), 'utf8'));
  const withApos = items.filter((it) => /[‘’‛ʼ′']/.test(it.name));
  assert.ok(withApos.length >= 300, 'the catalog has about 95 curly and 251 straight apostrophe names: ' + withApos.length);
  const ui = await open(items);
  const f = q(ui, '#gt-q');
  const bad = [];
  for (const it of withApos) {
    for (const s of spellings(it.name)) {
      f.value = s; fire(ui, f, 'input');
      if (!ids(ui).includes(it.id)) bad.push(`browser ${it.id} <- ${s}`);
    }
  }
  assert.deepEqual(bad.slice(0, 5), [], 'names not found in the browser');
  // the Give box: the same pick for every spelling that the exact name gives (a name two items share is picked by its id, so those stay as they were)
  const w = ui.w;
  const mism = [];
  for (const it of withApos) {
    q(ui, '#gt').value = it.name;
    const exact = w.pickedItemId('gt');
    if (!exact) continue; // a shared name has no bare row
    for (const s of spellings(it.name)) {
      q(ui, '#gt').value = s;
      if (w.pickedItemId('gt') !== exact) mism.push(`${it.id} <- ${s}`);
    }
  }
  assert.deepEqual(mism.slice(0, 5), [], 'names the Give box does not resolve alike');
  const folded = new Map();
  for (const it of items) { const k = w.foldName(it.name); folded.set(k, (folded.get(k) || 0) + 1); }
  const exactNames = new Map();
  for (const it of items) exactNames.set(it.name.toLowerCase(), (exactNames.get(it.name.toLowerCase()) || 0) + 1);
  assert.equal(folded.size, exactNames.size, 'folding makes no two different names one');
});
