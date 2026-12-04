// Pictures on the rows of Player > Building sets and Player > Customizations (#1492): a row is a catalog item, so it shows the picture of that item (the one the Give item picker shows) left of its name, in the slot of the
// Research and Crafting rows (36 px picture in a 40 px slot, empty alt, the id stays the hover text, the experimental tag stays beside the name). A row with no picture (a set whose only game icon is the shared water cistern
// picture, a learned set the catalog does not list) shows the plain neutral tile; a pale picture sits on the dark plate; a table that comes after the rows were drawn fills the slots in place (the filter text typed meanwhile stays);
// a hostile id or table name never makes a src outside the fixed list. Display only: nothing is sent, and the Give, Unlock and set buttons are as they were. The last test runs the page over the tables the program ships.
import test, { afterEach } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import { boot, closeAll } from './boot.mjs';

afterEach(closeAll);

const staticJSON = (p) => JSON.parse(fs.readFileSync(new URL(`../internal/web/static/${p}`, import.meta.url), 'utf8'));
const HOSTILE = '<img src=x onerror=1>';
const PIC_SET = 'a1b2c3d4e5f6', PIC_GLYPH = '0f1e2d3c4b5a', PIC_VARIANT = 'ffeeddccbbaa';
const MAP = {
  ids: { Free_Patent: 0, Glyph_Patent: 1, B1C3_Atre_Skin: 2, Badname_Patent: 3, constructor: 0, [HOSTILE]: 0 },
  textures: { [PIC_SET]: 0, [PIC_GLYPH]: 1, [PIC_VARIANT]: 2, '../../app.js': 3 },
  dark: [1],
};
const bsRow = (o) => ({ id: 'X_Patent', name: 'X', group: 'Structures & Building Sets', learned: false, inInventory: false, inCatalog: true, ...o });
const BS = { rows: [
  bsRow({ id: 'Free_Patent', name: 'Free Set' }),
  bsRow({ id: 'Glyph_Patent', name: 'Glyph Set', learned: true }),
  bsRow({ id: 'Cistern_Patent', name: 'Cistern Set', inInventory: true }),
  bsRow({ id: 'Dev_Patent', name: 'Dev Set', group: 'Experimental', experimental: true }),
  bsRow({ id: 'Badname_Patent', name: 'Bad texture name' }),
  bsRow({ id: 'constructor', name: 'Constructor set' }),
  bsRow({ id: HOSTILE, name: HOSTILE }),
  bsRow({ id: 'Learned_Pack', name: 'Learned Pack', group: 'Learned, not in the catalog', learned: true, inCatalog: false }),
], newPieces: [] };
const cuRow = (o) => ({ id: 'X', name: 'X', group: 'Atreides', groupId: 'atreides', learned: false, inInventory: false, inCatalog: true, unlockable: true, unlocked: false, ...o });
const CU = { libraryAvailable: true, libraryCount: 1, groups: [{ id: 'atreides', name: 'Atreides', count: 2, requirement: '' }],
  rows: [cuRow({ id: 'B1C3_Atre_Skin', name: 'Skin A' }), cuRow({ id: 'B1C3_Atre_None', name: 'Skin B', unlockable: false })] };

async function open(sub, data, items = MAP, opts = {}) {
  const ui = await boot({ get: { [sub == 'buildingsets' ? '/api/player/building-sets' : '/api/player/customizations']: data, '/item-pictures/map.json': items }, post: {}, ...opts });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click(`[data-sub="player:${sub}"]`); await ui.settle();
  await ui.settle();
  return ui;
}
const cell = (ui, id) => [...ui.doc.querySelectorAll('#ctout .rowcell')].find((c) => c.title === id);
const src = (c) => c.querySelector('img')?.getAttribute('src');
const isNeutral = (c) => {
  const slot = c.querySelector('.rowpic');
  return slot.classList.contains('rowpic-none') && !slot.classList.contains('rowpic-wait') && slot.getAttribute('aria-hidden') === 'true' && slot.children.length === 0 && slot.textContent === '' && !c.querySelector('img');
};

test('Building sets: a row shows the picture of its item; no picture is the neutral tile; a pale picture is on the dark plate; the tag and the hover text stay', async () => {
  const ui = await open('buildingsets', BS);
  const free = cell(ui, 'Free_Patent');
  assert.equal(src(free), `/item-pictures/${PIC_SET}.png`);
  assert.equal(free.querySelector('img').getAttribute('alt'), '', 'decoration: the name is the text beside it');
  assert.equal(free.querySelector('img').getAttribute('width'), '36');
  assert.equal(free.querySelector('.rowname').textContent, 'Free Set');
  assert.ok(!free.querySelector('.rowpic').classList.contains('rowpic-dark'));
  assert.ok(cell(ui, 'Glyph_Patent').querySelector('.rowpic').classList.contains('rowpic-dark'), 'a pale picture sits on the dark plate');
  assert.ok(isNeutral(cell(ui, 'Cistern_Patent')), 'a set with no picture: the plain neutral tile');
  assert.equal(cell(ui, 'Cistern_Patent').querySelector('.rowname').textContent, 'Cistern Set');
  assert.ok(isNeutral(cell(ui, 'Learned_Pack')), 'a learned set the catalog does not list: the neutral tile');
  const dev = cell(ui, 'Dev_Patent');
  assert.ok(isNeutral(dev));
  assert.ok(dev.querySelector('.rowname .tag').textContent.includes('experimental'), 'the experimental tag stays beside the name');
  assert.equal(ui.posted.length, 0, 'nothing is sent');
});

test('Building sets: the Give button, the state and the id column are as they were', async () => {
  const ui = await open('buildingsets', BS);
  const tr = cell(ui, 'Free_Patent').closest('tr');
  assert.ok(tr.querySelector('[data-act="ctGive"][data-id="Free_Patent"]'), 'Give is still there');
  assert.ok(tr.textContent.includes('Free_Patent'), 'the Item id column');
  assert.ok(tr.textContent.includes('Not owned'));
  assert.ok(cell(ui, 'Glyph_Patent').closest('tr').textContent.includes('Learned'));
});

test('Customizations: a cosmetic shows the picture of its item (its own or the shared game picture), and one with none the neutral tile', async () => {
  const ui = await open('customizations', CU);
  assert.equal(src(cell(ui, 'B1C3_Atre_Skin')), `/item-pictures/${PIC_VARIANT}.png`);
  assert.ok(isNeutral(cell(ui, 'B1C3_Atre_None')));
  assert.equal(cell(ui, 'B1C3_Atre_Skin').querySelector('.rowname').textContent, 'Skin A');
  const tr = cell(ui, 'B1C3_Atre_Skin').closest('tr');
  assert.ok(tr.querySelector('[data-act="ctUnlock"]') && tr.querySelector('[data-act="ctGive"]'), 'Unlock and Give are still there');
  assert.equal(ui.posted.length, 0);
});

test('the table comes after the rows: the slots are filled in place and the filter text typed meanwhile stays', async () => {
  let release;
  const gate = new Promise((r) => { release = r; });
  const ui = await open('buildingsets', BS, MAP, { pre: (w) => { const orig = w.fetch; w.fetch = (p, o) => (String(p).includes('/item-pictures/map.json') ? gate.then(() => orig(p, o)) : orig(p, o)); } });
  const waiting = [...ui.doc.querySelectorAll('#ctout .rowpic.rowpic-wait')];
  assert.equal(waiting.length, BS.rows.length, 'every slot is blank while the table has not come');
  assert.ok(waiting.every((s) => s.children.length === 0 && s.hasAttribute('data-picid')));
  const q = ui.doc.querySelector('#ctq');
  q.value = 'typed meanwhile';
  release(); await ui.settle(); await ui.settle();
  assert.equal(ui.doc.querySelector('#ctq'), q, 'the same box: the page was not drawn again');
  assert.equal(q.value, 'typed meanwhile');
  assert.equal(ui.doc.querySelectorAll('#ctout .rowpic-wait, #ctout [data-picid]').length, 0, 'no blank slot is left');
  assert.equal(src(cell(ui, 'Free_Patent')), `/item-pictures/${PIC_SET}.png`);
  assert.ok(cell(ui, 'Glyph_Patent').querySelector('.rowpic').classList.contains('rowpic-dark'));
  assert.ok(isNeutral(cell(ui, 'Cistern_Patent')));
  assert.equal(ui.fetched.filter((p) => p === '/item-pictures/map.json').length, 1);
});

test('with no item table every row shows the neutral tile and the page still works', async () => {
  const ui = await open('customizations', CU, { __fail: 'gone', __status: 404 });
  const cells = [...ui.doc.querySelectorAll('#ctout .rowcell')];
  assert.equal(cells.length, CU.rows.length);
  assert.ok(cells.every(isNeutral));
  assert.equal(ui.doc.querySelectorAll('#ctout img').length, 0);
  assert.equal(ui.fetched.filter((p) => p === '/item-pictures/map.json').length, 1);
});

test('hostile ids, inherited names and table names that are not hashes never make a src outside the fixed list', async () => {
  const ui = await open('buildingsets', BS);
  assert.ok(isNeutral(cell(ui, 'Badname_Patent')), 'a table name that is not 12 hex digits is no picture');
  assert.equal(src(cell(ui, 'constructor')), `/item-pictures/${PIC_SET}.png`, '"constructor" is an own id of this table; the inherited property of the table object is never looked up');
  assert.equal(ui.doc.querySelector('img[src="x"]'), null, 'a hostile name is text');
  assert.ok([...ui.doc.querySelectorAll('#ctout img')].every((im) => /^\/item-pictures\/[0-9a-f]{12}\.png$/.test(im.getAttribute('src'))), 'every src is a file of the fixed list');
  assert.ok(ui.doc.querySelector('#ctout').textContent.includes(HOSTILE), 'the hostile name is shown as text');
  const bad = { ids: { Free_Patent: 'x', Glyph_Patent: -1, Cistern_Patent: null }, textures: { [PIC_SET]: 0 }, dark: 'yes' };
  const ui2 = await open('buildingsets', BS, bad);
  for (const id of ['Free_Patent', 'Glyph_Patent', 'Cistern_Patent']) assert.ok(isNeutral(cell(ui2, id)), id);
});

// The rows the page really lists (the catalog's building sets and cosmetics, as internal/ops/catalogsets.go files them) over the two tables the program ships: every row has a picture except the ones the manifest says have
// none, and a row's picture is the file the manifest names for its item.
test('over the shipped tables: every Building sets and Customizations row has its item\'s picture, except the sets the manifest lists as having none', async () => {
  const items = staticJSON('item-pictures/map.json');
  const catalog = JSON.parse(fs.readFileSync(new URL('../internal/catalog/items.json', import.meta.url), 'utf8'));
  const manifest = JSON.parse(fs.readFileSync(new URL('../docs/art/item-pictures-manifest.json', import.meta.url), 'utf8')).items;
  const sets = catalog.filter((e) => e.category === 'buildings' && e.source === 'BuildingSets');
  const cosm = catalog.filter((e) => e.category === 'customizations' && e.source === 'Customizations');
  assert.ok(sets.length > 200 && cosm.length > 300, `${sets.length} sets, ${cosm.length} cosmetics`);
  const names = new Map(Object.entries(items.textures).map(([f, n]) => [n, f]));
  const scenarios = [
    ['buildingsets', { rows: sets.map((e) => bsRow({ id: e.id, name: e.name })), newPieces: [] }, sets],
    ['customizations', { libraryAvailable: false, libraryCount: 0, groups: [{ id: 'other', name: 'Other cosmetics', count: cosm.length, requirement: '' }], rows: cosm.map((e) => cuRow({ id: e.id, name: e.name, group: 'Other cosmetics', groupId: 'other', unlockable: false })) }, cosm],
  ];
  for (const [sub, data, list] of scenarios) {
    const ui = await open(sub, data, items);
    // the page lists the first 400 rows of the filter at most (LISTMAX): the scenarios are smaller. One query for the whole table: a selector query per row over a few hundred rows is slow in jsdom.
    const byTitle = new Map([...ui.doc.querySelectorAll('#ctout .rowcell')].map((c) => [c.title, c]));
    assert.equal(byTitle.size, new Set(list.map((e) => e.id)).size, `${sub}: a row for every item`);
    let none = 0;
    for (const e of list) {
      const c = byTitle.get(e.id);
      assert.ok(c, `${sub}: a row for ${e.id}`);
      const m = manifest[e.id];
      if (m.source === 'no-picture') { none++; assert.ok(isNeutral(c), `${e.id}: the manifest says it has no picture (${m.reason})`); assert.ok(m.reason, `${e.id}: a reason`); } else assert.equal(src(c), `/item-pictures/${m.file}`, e.id);
      assert.equal(m.file ? names.get(items.ids[e.id]) + '.png' : undefined, m.file, `${e.id}: the table and the manifest agree`);
    }
    if (sub === 'buildingsets') assert.equal(none, 42, 'the 42 sets whose only game icon is the shared water cistern or a placeholder picture have the neutral tile');
    else assert.equal(none, 0, 'every cosmetic has a game picture (its own, or the shared Variant or Swatches picture its row names)');
    closeAll();
  }
});
