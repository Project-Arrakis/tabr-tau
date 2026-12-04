// The Crafting tab lists the recipes of the research tree by default, which is what the console's Crafting tab lists, and keeps every other recipe the save knows behind a
// "Show all recipes" switch (#1480; the server returns all of them, a row says "listed": false when it is not one of the default list). Page only: the switch makes no request.
import test from 'node:test';
import assert from 'node:assert/strict';
import { boot, closeAll } from './boot.mjs';

test.afterEach(() => closeAll());

const row = (id, name, o) => ({ recipeId: id, name, category: 'Combat', source: 'Known', known: true, limited: false, uses: 0, listed: true, outcome: '', ...o });
const rows = [
  row('RifleRecipe', 'Karpov 38'),
  row('HealthRecipe', 'Health Pack', { category: 'Essentials' }),
  row('SandbikeRecipe', 'Sandbike Engine', { category: 'Vehicles', known: false, source: 'Research' }),
  row('Contract_PowerRecipe', 'Power Generator', { category: 'Essentials', listed: false }),
  row('BarRecipe', 'Aluminum Ingot', { category: 'Construction', listed: false }),
  row('OldRecipe', 'Unnamed recipe', { category: 'Essentials', listed: false }),
];

async function open(fixture) {
  const ui = await boot({ get: { '/api/player/crafting': { rows: fixture } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:crafting"]'); await ui.settle();
  return ui;
}
const names = (ui) => [...ui.doc.querySelectorAll('#crout tbody tr')].map((tr) => tr.textContent);
const head = (ui) => ui.doc.querySelector('#crhead').textContent;
const allLabel = (ui) => ui.doc.querySelector('#crhead [data-crcat=""]').getAttribute('aria-label');
function flip(ui, on) {
  const box = ui.doc.querySelector('#crall');
  box.checked = on;
  box.dispatchEvent(new ui.w.Event('change', { bubbles: true }));
}

test('the default list holds the listed recipes only, and says how many more there are', async () => {
  const ui = await open(rows);
  const list = names(ui);
  assert.equal(list.length, 3);
  assert.ok(list.some((t) => t.includes('Karpov 38')) && list.some((t) => t.includes('Health Pack')) && list.some((t) => t.includes('Sandbike Engine')));
  assert.ok(!list.some((t) => t.includes('Power Generator') || t.includes('Aluminum Ingot') || t.includes('Unnamed recipe')), 'the contract, refinery and old recipes are not listed');
  assert.equal(allLabel(ui), 'All categories (3 recipes)', 'the rail counts what is listed');
  assert.match(head(ui), /2 of 3 known/, 'the known count is of the listed recipes');
  assert.match(head(ui), /3 more recipes are hidden/);
  const box = ui.doc.querySelector('#crall');
  assert.ok(box && !box.checked);
  assert.match(box.closest('label').textContent, /Show all recipes \(3 more\)/);
  assert.equal(ui.posted.length, 0);
});

test('a search for a hidden recipe says to tick the switch; the switch lists every recipe, and unticking it goes back', async () => {
  const ui = await open(rows);
  ui.doc.querySelector('#crq').value = 'power generator';
  ui.click('[data-act="crfilter"]'); await ui.settle();
  assert.match(ui.doc.querySelector('#crout').textContent, /No listed recipe matches\. Tick Show all recipes/);

  ui.doc.querySelector('#crq').value = '';
  ui.click('[data-act="crclear"]'); await ui.settle();
  flip(ui, true); await ui.settle();
  assert.equal(names(ui).length, 6, 'every recipe the server returned');
  assert.equal(allLabel(ui), 'All categories (6 recipes)');
  assert.doesNotMatch(head(ui), /hidden/);
  assert.equal(ui.doc.querySelector('#crall').checked, true);
  assert.equal(ui.doc.activeElement.id, 'crall', 'the keyboard keeps its place when the list is drawn again');
  assert.ok(names(ui).some((t) => t.includes('Unnamed recipe') && t.includes('OldRecipe')), 'an unnamed recipe shows its id');

  ui.click('[data-crcat="Essentials"]'); await ui.settle();
  assert.equal(names(ui).length, 3, 'the category rail works on the whole list');

  flip(ui, false); await ui.settle();
  assert.equal(names(ui).length, 1, 'back to the listed recipes of the chosen category');
  assert.equal(ui.posted.length, 0, 'the switch makes no request');
});

test('a server that does not say listed shows every row, and with nothing hidden there is no switch', async () => {
  const old = rows.slice(0, 3).map(({ listed, ...r }) => r);
  const ui = await open(old);
  assert.equal(names(ui).length, 3);
  assert.equal(ui.doc.querySelector('#crall'), null);
  assert.doesNotMatch(head(ui), /hidden/);
});
