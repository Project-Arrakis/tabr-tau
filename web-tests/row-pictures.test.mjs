// The row pictures of the Research and Crafting lists (#1393): the game's icon of the entry left of the name when the row is not selected, its rendered picture when it is; the name stays as text in the same button;
// a key with no picture, a hostile name or key and a picture that does not load leave the name alone; nothing is sent. Static art and page markup only: the one request is the read of the table map.json.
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
    rr('RCP_OneOnly_Recipe', { name: 'Icon only' }),
    rr('RCP_Evil_Recipe', { name: hostile }),
    rr(hostile, { name: 'Hostile key' }),
    rr('__proto__', { name: 'Proto key' }),
    rr('constructor', { name: 'Constructor key' }),
    rr('RCP_BadFile_Recipe', { name: 'Bad file name' }),
    rr('RCP_BadIndex_Recipe', { name: 'Bad index' }),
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
const ICON = 'T_UI_IconWpn2HHarkRifle01_T4_D', REND = 'T_UI_IconWpn2HHarkRifle01_T4R_D';
const map = {
  textures: [ICON, REND, 'T_UI_IconOnly_D', '../../etc/passwd', 'a/b', 'T_UI_Other_D'],
  keys: {
    RCP_HarkAr5_Recipe: [0, 1],
    RCP_Limited_Recipe: [0, 1],
    RCP_OneOnly_Recipe: [2, null],
    RCP_Evil_Recipe: [0, 1],
    [hostile]: [0, 1],
    constructor: 'not a pair',
    RCP_BadFile_Recipe: [3, 4],
    RCP_BadIndex_Recipe: [99, -1],
  },
};

async function open(sub, data, picmap = map) {
  const get = { [`/api/player/${sub}`]: data };
  get['/row-pictures/map.json'] = picmap;
  const ui = await boot({ get });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click(`[data-sub="player:${sub}"]`); await ui.settle();
  await ui.settle(); // the table of pictures comes after the first draw, and the list is drawn again
  return ui;
}
const btn = (ui, name) => [...ui.doc.querySelectorAll('button.rowsel')].find((b) => b.querySelector('.rowname').textContent === name);
const src = (b) => b.querySelector('img')?.getAttribute('src');

test('Research: a row shows the icon left of its name; choosing it swaps to the rendered picture in place, choosing it again swaps back', async () => {
  const ui = await open('research', research);
  const b = btn(ui, 'House Karpov 38');
  assert.ok(b, 'the row has a name button');
  assert.equal(b.tagName, 'BUTTON');
  assert.equal(b.getAttribute('type'), 'button', 'a native button: Tab, Enter and Space work');
  assert.equal(b.getAttribute('aria-pressed'), 'false');
  assert.equal(src(b), `/row-pictures/${ICON}.png`, 'not selected: the icon');
  const img = b.querySelector('img');
  assert.equal(img.getAttribute('alt'), '', 'decorative: the name is text in the same button');
  assert.equal(img.getAttribute('width'), '44');
  assert.equal(img.getAttribute('height'), '44', 'the size is in the markup, so a picture loading moves nothing');
  assert.equal(b.textContent.trim(), 'House Karpov 38', 'the name is text');
  assert.ok(b.compareDocumentPosition(b.querySelector('.rowname')) & 16 && b.firstElementChild.classList.contains('rowpic'), 'the picture is left of the name');
  assert.equal(b.title, 'RCP_HarkAr5_Recipe', 'the key is still the tooltip');
  // the other cells of the row are as before
  const row = b.closest('tr');
  assert.ok(row.querySelector('[data-act="rsUnlock"]'), 'the Unlock button is still there');
  assert.match(row.textContent, /RCP_HarkAr5_Recipe/, 'the Key column is still there');

  b.focus();
  ui.click('button.rowsel[title="RCP_HarkAr5_Recipe"]');
  assert.equal(src(b), `/row-pictures/${REND}.png`, 'selected: the rendered picture');
  assert.equal(b.getAttribute('aria-pressed'), 'true');
  assert.ok(b.classList.contains('on'));
  assert.equal(btn(ui, 'House Karpov 38'), b, 'the same element: the list was not drawn again');
  assert.equal(ui.doc.activeElement, b, 'the keyboard keeps its place');
  ui.click('button.rowsel[title="RCP_HarkAr5_Recipe"]');
  assert.equal(src(b), `/row-pictures/${ICON}.png`);
  assert.equal(b.getAttribute('aria-pressed'), 'false');
  assert.ok(!b.classList.contains('on'));
  assert.equal(ui.posted.length, 0, 'choosing a row sends nothing');
});

test('Research: a selected row stays selected when the list is drawn again (a filter, a category)', async () => {
  const ui = await open('research', research);
  ui.click('button.rowsel[title="RCP_HarkAr5_Recipe"]');
  ui.doc.querySelector('#rsq').value = 'karpov';
  ui.click('[data-act="rsfilter"]'); await ui.settle();
  const b = btn(ui, 'House Karpov 38');
  assert.equal(b.getAttribute('aria-pressed'), 'true');
  assert.equal(src(b), `/row-pictures/${REND}.png`);
  assert.equal(ui.doc.querySelectorAll('button.rowsel').length, 1);
  assert.equal(ui.posted.length, 0);
});

test('a row with no picture keeps its name in a slot of the same size, with no image and no broken tile', async () => {
  const ui = await open('research', research);
  const b = btn(ui, 'Has no picture');
  assert.ok(b, 'the row is there with its name');
  assert.equal(b.querySelector('img'), null, 'no image');
  assert.ok(b.querySelector('.rowpic').classList.contains('rowpic-none'), 'the slot is kept (hidden), so the names stay in line');
  assert.equal(b.textContent.trim(), 'Has no picture');
  ui.click('button.rowsel[title="RCP_NoPicture_Recipe"]'); // choosing it still works, it only has nothing to swap
  assert.equal(b.getAttribute('aria-pressed'), 'true');
  assert.equal(b.querySelector('img'), null);
});

test('a key with only one of the two pictures shows it in both states', async () => {
  const ui = await open('research', research);
  const b = btn(ui, 'Icon only');
  assert.equal(src(b), '/row-pictures/T_UI_IconOnly_D.png');
  ui.click('button.rowsel[title="RCP_OneOnly_Recipe"]');
  assert.equal(src(b), '/row-pictures/T_UI_IconOnly_D.png');
  assert.equal(b.getAttribute('aria-pressed'), 'true');
});

test('hostile names, keys and table entries never make a picture, a file name or markup', async () => {
  const ui = await open('research', research);
  assert.equal(ui.doc.querySelector('img[src="x"]'), null, 'a hostile name is text');
  const evil = btn(ui, hostile);
  assert.ok(evil, 'the name is shown as text, whatever it says');
  assert.equal(evil.querySelector('.rowname').textContent, hostile);
  assert.equal(evil.querySelector('.rowname').children.length, 0);
  assert.equal(src(evil), `/row-pictures/${ICON}.png`, 'the picture of a key comes from the table, not from the name');
  const hk = btn(ui, 'Hostile key');
  assert.equal(hk.title, hostile, 'a key with markup in it is an attribute value, escaped');
  assert.equal(src(hk), `/row-pictures/${ICON}.png`, 'the table has that exact key, so it has its picture');
  assert.equal(btn(ui, 'Proto key').querySelector('img'), null, '__proto__ finds nothing');
  assert.equal(btn(ui, 'Constructor key').querySelector('img'), null, 'a key whose entry is not a pair finds nothing');
  assert.equal(btn(ui, 'Bad file name').querySelector('img'), null, 'a texture name that is not T_ and letters, digits and underscores is never a file');
  assert.equal(btn(ui, 'Bad index').querySelector('img'), null, 'an index outside the list is nothing');
  assert.ok([...ui.doc.querySelectorAll('#rsout img')].every((im) => /^\/row-pictures\/T_[A-Za-z0-9_]+\.png$/.test(im.getAttribute('src'))), 'every picture is a file of the fixed list');
});

test('a picture that does not load gives way to the name: a blank slot, never a broken tile', async () => {
  const ui = await open('research', research);
  const b = btn(ui, 'House Karpov 38');
  b.querySelector('img').dispatchEvent(new ui.w.Event('error'));
  assert.equal(b.querySelector('img'), null);
  assert.ok(b.querySelector('.rowpic').classList.contains('rowpic-none'));
  assert.equal(b.textContent.trim(), 'House Karpov 38', 'the name does not change');
  assert.ok(btn(ui, 'Icon only').querySelector('img'), 'only that row changed');
  ui.click('button.rowsel[title="RCP_HarkAr5_Recipe"]'); // choosing it after that must not fail
  assert.equal(b.getAttribute('aria-pressed'), 'true');
});

test('the table is asked for once; when it is missing, the rows show their names alone', async () => {
  const ui = await open('research', research, { __fail: 'gone', __status: 404 });
  assert.equal(ui.fetched.filter((p) => p == '/row-pictures/map.json').length, 1, 'one read of the table');
  assert.equal(ui.doc.querySelectorAll('#rsout img').length, 0, 'no picture, no broken tile');
  assert.equal(ui.doc.querySelectorAll('#rsout button.rowsel').length, research.rows.length, 'every row still has its name');
  assert.ok(btn(ui, 'House Karpov 38'));
  ui.click('[data-act="rsfilter"]'); await ui.settle();
  assert.equal(ui.fetched.filter((p) => p == '/row-pictures/map.json').length, 1, 'drawing the list again does not ask again');
});

test('Crafting: a recipe has the picture of its research key RCP_<recipe id>, with the same swap; the limited-use tag and the Unlock button stay', async () => {
  const ui = await open('crafting', crafting);
  const b = btn(ui, 'House Karpov 38');
  assert.equal(src(b), `/row-pictures/${ICON}.png`);
  assert.equal(b.title, 'HarkAr5_Recipe', 'the recipe id is still the tooltip');
  assert.ok(b.closest('tr').querySelector('[data-act="crUnlock"]'), 'the Unlock button is still there');
  ui.click('button.rowsel[title="HarkAr5_Recipe"]');
  assert.equal(src(b), `/row-pictures/${REND}.png`);
  assert.equal(b.getAttribute('aria-pressed'), 'true');
  assert.equal(ui.posted.length, 0);
  const lim = btn(ui, 'Limited thing');
  assert.equal(src(lim), `/row-pictures/${ICON}.png`);
  assert.match(lim.closest('td').textContent, /limited use \(3\)/, 'the tag is still beside the name');
  const unk = btn(ui, 'Not in the table');
  assert.equal(unk.querySelector('img'), null, 'a recipe the table does not list shows its name alone');
  assert.ok(unk.querySelector('.rowpic').classList.contains('rowpic-none'));
  assert.equal(btn(ui, hostile).querySelector('.rowname').children.length, 0);
  assert.equal(ui.doc.querySelector('img[src="x"]'), null);
});
