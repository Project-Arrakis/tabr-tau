// The row pictures of the Research and Crafting lists (#1393): the game's picture of the entry left of the name (one picture per row); the name stays as text beside it;
// a key with no picture, a hostile name or key and a picture that does not load leave the name alone; the row has no new control and nothing is sent.
// Static art and page markup only: the one request is the read of the table map.json.
import test from 'node:test';
import assert from 'node:assert/strict';
import { boot, closeAll } from './boot.mjs';

test.afterEach(() => closeAll());

const rr = (id, o) => ({ itemKey: id, name: 'X', category: 'Combat', productGroup: 'Iron Products', type: 'Recipe', state: 'NotPurchased', isNew: false, unlockKind: 'recipe', unlockId: 'X', purchased: false, materialized: false, unlocked: false, needsRepair: false, actionable: true, ...o });
const hostile = '<img src=x onerror=1>';
const research = {
  rows: [
    rr('RCP_HarkAr5_Recipe', { name: 'House Karpov 38' }),
    rr('RCP_NoPicture_Recipe', { name: 'Has no picture' }),
    rr('RCP_Evil_Recipe', { name: hostile }),
    rr(hostile, { name: 'Hostile key' }),
    rr('__proto__', { name: 'Proto key' }),
    rr('constructor', { name: 'Constructor key' }),
    rr('RCP_BadFile_Recipe', { name: 'Bad file name' }),
    rr('RCP_BadIndex_Recipe', { name: 'Bad index' }),
    rr('RCP_Text_Recipe', { name: 'Index as text' }),
    rr('RCP_Pale_Recipe', { name: 'Pale glyph' }),
  ],
};
const crafting = {
  rows: [
    { recipeId: 'HarkAr5_Recipe', name: 'House Karpov 38', category: 'Combat', source: 'Research', known: false, limited: false, uses: 0 },
    { recipeId: 'Limited_Recipe', name: 'Limited thing', category: 'Combat', source: 'Known', known: true, limited: true, uses: 3 },
    { recipeId: 'Unknown_Recipe', name: 'Not in the table', category: 'Combat', source: 'Known', known: true, limited: false, uses: 0 },
    { recipeId: hostile, name: hostile, category: 'Combat', source: 'Known', known: true, limited: false, uses: 0 },
  ],
};
const TEX = 'T_UI_IconWpn2HHarkRifle01_T4R_D';
const map = {
  textures: [TEX, '../../etc/passwd', 'a/b', 'T_UI_IconAugmentModDmg_D'],
  dark: [3, 'x', 1.5],
  keys: {
    RCP_HarkAr5_Recipe: 0,
    RCP_Limited_Recipe: 0,
    RCP_Evil_Recipe: 0,
    [hostile]: 0,
    constructor: 'not an index',
    RCP_BadFile_Recipe: 1,
    RCP_BadIndex_Recipe: 99,
    RCP_Text_Recipe: '0',
    RCP_Pale_Recipe: 3,
  },
};

async function open(sub, data, picmap = map) {
  const get = { [`/api/player/${sub}`]: data, '/row-pictures/map.json': picmap };
  const ui = await boot({ get });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click(`[data-sub="player:${sub}"]`); await ui.settle();
  await ui.settle(); // the table of pictures comes after the first draw, and the list is drawn again
  return ui;
}
const cell = (ui, name) => [...ui.doc.querySelectorAll('.rowcell')].find((c) => c.querySelector('.rowname').firstChild.textContent.trim() === name);
const src = (c) => c.querySelector('img')?.getAttribute('src');

test('Research: a row shows the game picture left of its name; the name is text, the picture is decoration, and the row has no new control', async () => {
  const ui = await open('research', research);
  const c = cell(ui, 'House Karpov 38');
  assert.ok(c, 'the row has a name cell');
  assert.equal(src(c), `/row-pictures/${TEX}.png`);
  const img = c.querySelector('img');
  assert.equal(img.getAttribute('alt'), '', 'decorative: the name is text beside it');
  assert.equal(img.getAttribute('width'), '36');
  assert.equal(img.getAttribute('height'), '36', 'the size is in the markup, so a picture loading moves nothing');
  assert.equal(c.textContent.trim(), 'House Karpov 38', 'the name is text');
  assert.ok(c.firstElementChild.classList.contains('rowpic') && c.lastElementChild.classList.contains('rowname'), 'the picture is left of the name');
  assert.equal(c.querySelector('.rowpic').getAttribute('aria-hidden'), 'true');
  assert.equal(c.title, 'RCP_HarkAr5_Recipe', 'the key is still the tooltip');
  assert.equal(c.closest('td').querySelectorAll('button, a, input, [tabindex]').length, 0, 'no new control in the name cell');
  const row = c.closest('tr');
  assert.ok(row.querySelector('[data-act="rsUnlock"]'), 'the Unlock button is still there');
  assert.match(row.textContent, /RCP_HarkAr5_Recipe/, 'the Key column is still there');
  c.click();
  assert.equal(ui.posted.length, 0, 'nothing is sent');
});

test('a pale picture sits on the dark plate, a dark render on the light one; a bad entry in the dark list changes nothing', async () => {
  const ui = await open('research', research);
  const pale = cell(ui, 'Pale glyph');
  assert.equal(src(pale), '/row-pictures/T_UI_IconAugmentModDmg_D.png');
  assert.ok(pale.querySelector('.rowpic').classList.contains('rowpic-dark'), 'listed in the table as pale: the dark plate');
  assert.ok(!cell(ui, 'House Karpov 38').querySelector('.rowpic').classList.contains('rowpic-dark'), 'a dark render keeps the light plate');
  const none = await open('research', research, { textures: map.textures, keys: map.keys });
  assert.ok(!cell(none, 'Pale glyph').querySelector('.rowpic').classList.contains('rowpic-dark'), 'a table with no dark list: the light plate for all');
});

test('a row with no picture keeps its name in a slot of the same size, with no image and no broken tile', async () => {
  const ui = await open('research', research);
  const c = cell(ui, 'Has no picture');
  assert.ok(c, 'the row is there with its name');
  assert.equal(c.querySelector('img'), null, 'no image');
  assert.ok(c.querySelector('.rowpic').classList.contains('rowpic-none'), 'the slot is kept (hidden), so the names stay in line');
  assert.equal(c.textContent.trim(), 'Has no picture');
});

test('hostile names, keys and table entries never make a picture, a file name or markup', async () => {
  const ui = await open('research', research);
  assert.equal(ui.doc.querySelector('img[src="x"]'), null, 'a hostile name is text');
  const evil = cell(ui, hostile);
  assert.ok(evil, 'the name is shown as text, whatever it says');
  assert.equal(evil.querySelector('.rowname').textContent, hostile);
  assert.equal(evil.querySelector('.rowname').children.length, 0);
  assert.equal(src(evil), `/row-pictures/${TEX}.png`, 'the picture of a key comes from the table, not from the name');
  const hk = cell(ui, 'Hostile key');
  assert.equal(hk.title, hostile, 'a key with markup in it is an attribute value, escaped');
  assert.equal(src(hk), `/row-pictures/${TEX}.png`, 'the table has that exact key, so it has its picture');
  assert.equal(cell(ui, 'Proto key').querySelector('img'), null, '__proto__ finds nothing');
  assert.equal(cell(ui, 'Constructor key').querySelector('img'), null, 'a key whose entry is not an index finds nothing');
  assert.equal(cell(ui, 'Bad file name').querySelector('img'), null, 'a texture name that is not T_ and letters, digits and underscores is never a file');
  assert.equal(cell(ui, 'Bad index').querySelector('img'), null, 'an index outside the list is nothing');
  assert.equal(cell(ui, 'Index as text').querySelector('img'), null, 'an index that is text is nothing');
  assert.ok([...ui.doc.querySelectorAll('#rsout img')].every((im) => /^\/row-pictures\/T_[A-Za-z0-9_]+\.png$/.test(im.getAttribute('src'))), 'every picture is a file of the fixed list');
});

test('a picture that does not load gives way to the name: a blank slot, never a broken tile', async () => {
  const ui = await open('research', research);
  const c = cell(ui, 'House Karpov 38');
  c.querySelector('img').dispatchEvent(new ui.w.Event('error'));
  assert.equal(c.querySelector('img'), null);
  assert.ok(c.querySelector('.rowpic').classList.contains('rowpic-none'));
  assert.equal(c.textContent.trim(), 'House Karpov 38', 'the name does not change');
  assert.ok(cell(ui, hostile).querySelector('img'), 'only that row changed');
});

test('the table is asked for once; when it is missing, the rows show their names alone', async () => {
  const ui = await open('research', research, { __fail: 'gone', __status: 404 });
  assert.equal(ui.fetched.filter((p) => p == '/row-pictures/map.json').length, 1, 'one read of the table');
  assert.equal(ui.doc.querySelectorAll('#rsout img').length, 0, 'no picture, no broken tile');
  assert.equal(ui.doc.querySelectorAll('#rsout .rowcell').length, research.rows.length, 'every row still has its name');
  assert.ok(cell(ui, 'House Karpov 38'));
  ui.click('[data-act="rsfilter"]'); await ui.settle();
  assert.equal(ui.fetched.filter((p) => p == '/row-pictures/map.json').length, 1, 'drawing the list again does not ask again');
});

test('Crafting: a recipe has the picture of its research key RCP_<recipe id>; the limited-use tag and the Unlock button stay', async () => {
  const ui = await open('crafting', crafting);
  const c = cell(ui, 'House Karpov 38');
  assert.equal(src(c), `/row-pictures/${TEX}.png`);
  assert.equal(c.title, 'HarkAr5_Recipe', 'the recipe id is still the tooltip');
  assert.ok(c.closest('tr').querySelector('[data-act="crUnlock"]'), 'the Unlock button is still there');
  const lim = cell(ui, 'Limited thing');
  assert.equal(src(lim), `/row-pictures/${TEX}.png`);
  assert.match(lim.closest('td').textContent, /limited use \(3\)/, 'the tag is still beside the name');
  assert.ok(lim.querySelector('.rowname .tag'), 'the tag is inside the wrapping name text, so it never falls under the picture');
  assert.equal(lim.querySelector('.rowname').firstChild.textContent.trim(), 'Limited thing');
  const unk = cell(ui, 'Not in the table');
  assert.equal(unk.querySelector('img'), null, 'a recipe the table does not list shows its name alone');
  assert.ok(unk.querySelector('.rowpic').classList.contains('rowpic-none'));
  assert.equal(cell(ui, hostile).querySelector('.rowname').children.length, 0);
  assert.equal(ui.doc.querySelector('img[src="x"]'), null);
  assert.equal(ui.posted.length, 0);
});
