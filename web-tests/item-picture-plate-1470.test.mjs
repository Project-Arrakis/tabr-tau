// The plate behind an item picture in a row slot (#1470, #1492): the item picture table lists the pale pictures (white glyphs) in "dark", and a row slot that shows such a picture sits on the dark plate,
// as the row pictures do. Here: the Research fallback (a row with no row picture shows the picture of its item) takes the plate from the item table; a "dark" list with anything but whole numbers
// in it, or none at all, only means the light plate; and the shipped table's dark list is a list of indexes of its own textures. Static art and page markup only: the reads are map.json tables, nothing is sent.
import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import { boot, closeAll } from './boot.mjs';

test.afterEach(() => closeAll());

const staticJSON = (p) => JSON.parse(fs.readFileSync(new URL(`../internal/web/static/${p}`, import.meta.url), 'utf8'));
const rr = (id) => ({ itemKey: id, name: id, category: 'Construction', productGroup: 'Buildings', type: 'Building', state: 'NotPurchased', isNew: false, unlockKind: 'building set', unlockId: 'X', purchased: false, materialized: false, unlocked: false, needsRepair: false, actionable: true });
const PALE = '0123456789ab', DARKPIC = 'fedcba987654';
const rowMap = { textures: [], dark: [], keys: {} };
const itemMap = (dark) => ({ textures: { [PALE]: 0, [DARKPIC]: 1 }, ids: { Pale_Patent: 0, Colour_Patent: 1 }, ...(dark === undefined ? {} : { dark }) });

async function open(items) {
  const ui = await boot({ get: { '/api/player/research': { rows: [rr('BLD_Pale_Patent'), rr('BLD_Colour_Patent')] }, '/row-pictures/map.json': rowMap, '/item-pictures/map.json': items } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:research"]'); await ui.settle();
  await ui.settle();
  return ui;
}
const slot = (ui, key) => [...ui.doc.querySelectorAll('.rowcell')].find((c) => c.title === key).querySelector('.rowpic');

test('a pale item picture (in the table\'s dark list) sits on the dark plate, any other on the light plate', async () => {
  const ui = await open(itemMap([0]));
  assert.ok(slot(ui, 'BLD_Pale_Patent').classList.contains('rowpic-dark'), 'the pale picture is on the dark plate');
  assert.ok(!slot(ui, 'BLD_Colour_Patent').classList.contains('rowpic-dark'), 'the other one is not');
  assert.equal(slot(ui, 'BLD_Pale_Patent').querySelector('img').getAttribute('src'), `/item-pictures/${PALE}.png`);
});

test('a table with no dark list, or a list of anything but whole numbers, puts every picture on the light plate', async () => {
  for (const dark of [undefined, [], 'x', { 0: 1 }, ['0', null, 1.5, -1, 'a']]) {
    const ui = await open(itemMap(dark));
    assert.equal(ui.doc.querySelectorAll('#rsout .rowpic-dark').length, 0, JSON.stringify(dark));
    assert.equal(ui.doc.querySelectorAll('#rsout img').length, 2, 'the pictures still show');
    closeAll();
  }
});

test('the shipped table: dark is an ascending list of indexes of its own textures', () => {
  const t = staticJSON('item-pictures/map.json');
  assert.ok(Array.isArray(t.dark) && t.dark.length > 300, 'about a third to a half of the pictures are pale');
  const max = Math.max(...Object.values(t.textures));
  for (let i = 0; i < t.dark.length; i++) {
    assert.ok(Number.isInteger(t.dark[i]) && t.dark[i] >= 0 && t.dark[i] <= max, `index ${t.dark[i]}`);
    if (i) assert.ok(t.dark[i] > t.dark[i - 1], 'ascending, no repeats');
  }
});
