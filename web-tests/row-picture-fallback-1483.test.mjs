// The picture fallback of the Research and Crafting rows (#1483): a row with no row picture of its own shows the picture of its item (the building set's item of a BLD_ key, the outcome item of an RCP_<recipe>_Recipe key),
// found in the item picture table; a row with nothing shows a plain neutral tile (no text, decoration); a row with a row picture is unchanged; and a hostile key or table never makes a file outside the fixed list.
// Static art and page markup only: the reads are the two tables map.json, nothing is sent.
import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import { boot, closeAll } from './boot.mjs';

test.afterEach(() => closeAll());

const staticJSON = (p) => JSON.parse(fs.readFileSync(new URL(`../internal/web/static/${p}`, import.meta.url), 'utf8'));
const rr = (id, o) => ({ itemKey: id, name: id, category: 'Construction', productGroup: 'Buildings', type: 'Building', state: 'NotPurchased', isNew: false, unlockKind: 'building set', unlockId: 'X', purchased: false, materialized: false, unlocked: false, needsRepair: false, actionable: true, ...o });
const cr = (id, o) => ({ recipeId: id, name: id, category: 'Combat', source: 'Research', known: false, limited: false, uses: 0, ...o });
const ROWTEX = 'a1b2c3d4e5f6', ITEMTEX = '0123456789ab', ITEMTEX2 = 'fedcba987654';
const hostile = '<img src=x onerror=1>';
const rowMap = { textures: [ROWTEX], dark: [], keys: { BLD_HasRow_Patent: 0, RCP_HasRow_Recipe: 0 } };
const itemMap = {
  textures: { [ITEMTEX]: 0, [ITEMTEX2]: 1, '../../etc/passwd': 2, 'ABCDEF012345': 3, 'a/b': 4 },
  ids: { HasRow_Patent: 1, HasRow: 1, Windtrap_Patent: 0, Gun: 0, GunLower: 1, Bad1: 2, Bad2: 3, Bad3: 4, Bad4: 99, Bad5: 'x', [hostile]: 0 },
};

async function open(sub, data, rows = rowMap, items = itemMap) {
  const ui = await boot({ get: { [`/api/player/${sub}`]: data, '/row-pictures/map.json': rows, '/item-pictures/map.json': items } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click(`[data-sub="player:${sub}"]`); await ui.settle();
  await ui.settle(); // the tables come after the first draw, and the list is drawn again
  return ui;
}
const cell = (ui, title) => [...ui.doc.querySelectorAll('.rowcell')].find((c) => c.title === title);
const src = (c) => c.querySelector('img')?.getAttribute('src');
const isNeutral = (c) => {
  const slot = c.querySelector('.rowpic');
  return slot.classList.contains('rowpic-none') && !slot.classList.contains('rowpic-wait') && slot.getAttribute('aria-hidden') === 'true' && slot.children.length === 0 && slot.textContent === '' && !c.querySelector('img');
};

test('Research: a Building row with no row picture gets the picture of its building set item', async () => {
  const ui = await open('research', { rows: [rr('BLD_Windtrap_Patent'), rr('BLD_HasRow_Patent'), rr('BLD_Nothing_Patent'), rr('DA_GRP_Something')] });
  const c = cell(ui, 'BLD_Windtrap_Patent');
  assert.equal(src(c), `/item-pictures/${ITEMTEX}.png`, 'the picture of the item Windtrap_Patent');
  assert.equal(c.querySelector('img').getAttribute('alt'), '', 'decoration, the name is text beside it');
  assert.equal(c.querySelector('img').getAttribute('width'), '36');
  assert.ok(!c.querySelector('.rowpic').classList.contains('rowpic-none'), 'no neutral tile where there is a picture');
  assert.equal(ui.posted.length, 0, 'nothing is sent');
});

test('a row with a row picture is unchanged: the item picture is not used', async () => {
  const ui = await open('research', { rows: [rr('BLD_HasRow_Patent')] });
  assert.equal(src(cell(ui, 'BLD_HasRow_Patent')), `/row-pictures/${ROWTEX}.png`, 'the row picture, though the item HasRow_Patent has one too');
});

test('a row with nothing gets the neutral tile: same slot, no picture, no text, hidden from assistive technology', async () => {
  const ui = await open('research', { rows: [rr('BLD_Nothing_Patent'), rr('DA_GRP_Something'), rr('BLD_HasRow_Patent')] });
  for (const k of ['BLD_Nothing_Patent', 'DA_GRP_Something']) {
    const c = cell(ui, k);
    assert.ok(isNeutral(c), `${k}: a plain neutral tile`);
    assert.equal(c.textContent.trim(), k, 'the name is the only text');
  }
  assert.ok(!isNeutral(cell(ui, 'BLD_HasRow_Patent')));
});

test('the neutral tile is visible and the waiting slot is not (CSS)', () => {
  const css = fs.readFileSync(new URL('../internal/web/static/app.css', import.meta.url), 'utf8');
  const none = /\.rowpic\.rowpic-none\{([^}]*)\}/.exec(css);
  assert.ok(none, 'a rule for the neutral tile');
  assert.ok(!/visibility\s*:\s*hidden|display\s*:\s*none|opacity\s*:\s*0/.test(none[1]), 'the neutral tile is not hidden');
  assert.match(/\.rowpic\.rowpic-wait\{([^}]*)\}/.exec(css)?.[1] ?? '', /visibility:hidden/, 'the slot is blank while a table is still coming');
});

test('Crafting: a recipe with no row picture gets the picture of its outcome item; the tag and the button stay', async () => {
  const ui = await open('crafting', { rows: [cr('Gun_Recipe', { limited: true, uses: 2 }), cr('GunLower_recipe'), cr('HasRow_Recipe'), cr('Nothing_Recipe')] });
  const c = cell(ui, 'Gun_Recipe');
  assert.equal(src(c), `/item-pictures/${ITEMTEX}.png`);
  assert.match(c.closest('td').textContent, /limited use \(2\)/);
  assert.ok(c.closest('tr').querySelector('[data-act="crUnlock"]'), 'the Unlock button is still there');
  assert.equal(src(cell(ui, 'GunLower_recipe')), `/item-pictures/${ITEMTEX2}.png`, 'the suffix is read without regard to case');
  assert.equal(src(cell(ui, 'HasRow_Recipe')), `/row-pictures/${ROWTEX}.png`, 'a row picture comes first');
  assert.ok(isNeutral(cell(ui, 'Nothing_Recipe')));
  assert.equal(ui.posted.length, 0);
});

test('hostile keys, ids and table entries never make a src outside the fixed list', async () => {
  const ui = await open('research', { rows: [
    rr(hostile), rr('BLD_' + hostile), rr('BLD___proto__'), rr('BLD_constructor'), rr('BLD_Bad1'), rr('BLD_Bad2'), rr('BLD_Bad3'), rr('BLD_Bad4'), rr('BLD_Bad5'), rr('RCP_toString_Recipe'), rr('BLD_Windtrap_Patent', { name: hostile }),
  ] });
  assert.equal(ui.doc.querySelector('img[src="x"]'), null, 'a hostile name is text');
  for (const k of ['BLD_Bad1', 'BLD_Bad2', 'BLD_Bad3', 'BLD_Bad4', 'BLD_Bad5', 'BLD_constructor', 'RCP_toString_Recipe', hostile]) assert.ok(isNeutral(cell(ui, k)), `${k}: no picture, the neutral tile`);
  assert.ok(isNeutral(cell(ui, 'BLD___proto__')), '__proto__ is not an own id');
  assert.ok([...ui.doc.querySelectorAll('#rsout img')].every((im) => /^\/(item|row)-pictures\/[0-9a-f]{12}\.png$/.test(im.getAttribute('src'))), 'every src is a file of the fixed lists');
  assert.equal(ui.doc.querySelectorAll('#rsout img').length, 2, 'only the one real row, plus the one in the hostile id table (BLD_<hostile> is its own id there)');
});

test('with no item table the rows with no row picture show the neutral tile; the table is asked for once', async () => {
  const ui = await open('research', { rows: [rr('BLD_Windtrap_Patent'), rr('BLD_Nothing_Patent')] }, rowMap, { __fail: 'gone', __status: 404 });
  assert.ok(isNeutral(cell(ui, 'BLD_Windtrap_Patent')));
  assert.ok(isNeutral(cell(ui, 'BLD_Nothing_Patent')));
  assert.equal(ui.fetched.filter((p) => p == '/item-pictures/map.json').length, 1);
});

test('no row is waiting for the tables once they have come: no blank slot is left', async () => {
  const ui = await open('research', { rows: [rr('BLD_Windtrap_Patent'), rr('BLD_Nothing_Patent'), rr('BLD_HasRow_Patent')] });
  assert.equal(ui.doc.querySelectorAll('#rsout .rowpic-wait').length, 0);
});

// The six Building rows of a real single-player save (game 1.6.0.0) that the row picture table does not list, against the two tables the page ships.
test('the six Building rows with no row picture find an item picture in the shipped tables', async () => {
  const six = ['BLD_BloodWaterExtraction_Patent', 'BLD_BloodWaterExtractionAdvanced_Patent', 'BLD_WaterCistern_Patent', 'BLD_MediumWaterCistern_Patent', 'BLD_LargeWaterCistern_Patent', 'BLD_Windtrap_Patent'];
  const rows = staticJSON('row-pictures/map.json'), items = staticJSON('item-pictures/map.json');
  const ui = await open('research', { rows: six.map((k) => rr(k)) }, rows, items);
  for (const k of six) {
    assert.ok(!(k in rows.keys), `${k} has no row picture`);
    const f = items.textures ? Object.entries(items.textures).find(([, n]) => n === items.ids[k.slice(4)])?.[0] : null;
    assert.ok(f, `${k}: the shipped item table lists its item`);
    assert.equal(src(cell(ui, k)), `/item-pictures/${f}.png`, k);
  }
});
