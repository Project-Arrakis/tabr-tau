// The category icon rails of Research and Crafting (#1388; the Skills page has its own school pictures since #1418, tested in skills-page.test.mjs): the console's category icons, a plain file and a selected file per category, with the name as tooltip, caption and accessible name,
// aria-pressed, a name-only fallback for a category with no picture, and the focus kept on the pressed button when the rail is drawn again. Static pictures and page markup only: no request is made by a rail.
import test from 'node:test';
import assert from 'node:assert/strict';
import { boot, closeAll } from './boot.mjs';

test.afterEach(() => closeAll());

const rr = (id, o) => ({ itemKey: id, name: 'X', category: 'Combat', productGroup: 'Iron Products', type: 'Recipe', state: 'NotPurchased', isNew: false, unlockKind: 'recipe', unlockId: 'X', purchased: false, materialized: false, unlocked: false, needsRepair: false, actionable: true, ...o });
const research = { rows: [rr('RCP_Rifle', { name: 'Rifle' }), rr('RCP_Sand', { name: 'Sandbike', category: 'Vehicles' }), rr('RCP_Two', { name: 'Two', category: 'Vehicles' })] };
const crafting = { rows: [{ recipeId: 'HealthPackRecipe', name: 'Health Pack', category: 'Essentials', source: 'SchematicPickup', known: true, limited: false, uses: 0 }, { recipeId: 'T4_Rifle_Recipe', name: 'Rifle', category: 'Combat', source: 'Research', known: false, limited: false, uses: 0 }] };
async function open(sub, get) {
  const ui = await boot({ get });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click(`[data-sub="player:${sub}"]`); await ui.settle();
  return ui;
}
const rail = (ui, head) => ui.doc.querySelector(`#${head} .catrail`);
const buttons = (ui, head) => [...rail(ui, head).querySelectorAll('button')];
const srcOf = (b) => b.querySelector('img')?.getAttribute('src');
const cap = (ui, head) => rail(ui, head).querySelector('.catrail-cap').textContent;

test('Research: the rail shows the plain file for each category and the selected file for the chosen one; the name is the tooltip, the caption and the accessible name', async () => {
  const ui = await open('research', { '/api/player/research': research });
  const bs = buttons(ui, 'rshead');
  assert.equal(rail(ui, 'rshead').getAttribute('role'), 'group');
  assert.deepEqual(bs.map((b) => b.dataset.rscat), ['', 'Water Discipline', 'Combat', 'Construction', 'Exploration', 'Vehicles', 'Augmentations', 'Uniques', 'Essentials']);
  assert.equal(srcOf(bs[0]), '/categories/all_categories_selected.png', 'All is chosen: the selected file');
  assert.equal(bs[0].getAttribute('aria-pressed'), 'true');
  assert.equal(srcOf(bs[2]), '/categories/combat_icon.png');
  assert.equal(bs[2].getAttribute('aria-pressed'), 'false');
  assert.equal(cap(ui, 'rshead'), 'All categories (3 entries)', 'the caption names the chosen entry');
  for (const b of bs) {
    assert.equal(b.tagName, 'BUTTON', 'a native button: Tab, Enter and Space work');
    assert.equal(b.getAttribute('type'), 'button');
    assert.ok(b.getAttribute('aria-label'), 'an accessible name');
    assert.ok(b.title.includes(b.getAttribute('aria-label').split(' (')[0]), 'the name is the tooltip too: ' + b.title);
    const img = b.querySelector('img');
    assert.equal(img.getAttribute('alt'), '', 'decorative: the name is on the button');
    assert.equal(img.getAttribute('width'), '48');
    assert.equal(img.getAttribute('height'), '48', 'the size is in the markup, so a picture loading moves nothing');
  }
  ui.click('[data-rscat="Vehicles"]'); await ui.settle();
  const after = buttons(ui, 'rshead');
  assert.equal(srcOf(after[5]), '/categories/vehicles_icon_selected.png');
  assert.equal(after[5].getAttribute('aria-pressed'), 'true');
  assert.equal(srcOf(after[0]), '/categories/all_categories_icon.png', 'the file for All when it is not chosen is its plain one');
  assert.equal(after.filter((b) => b.getAttribute('aria-pressed') == 'true').length, 1, 'one chosen');
  assert.equal(cap(ui, 'rshead'), 'Vehicles (2 entries)');
  assert.equal(ui.doc.querySelectorAll('#rsout tbody tr').length, 2, 'the list follows the rail as the buttons did');
  assert.equal(ui.doc.activeElement.dataset.rscat, 'Vehicles', 'the keyboard keeps its place when the rail is drawn again');
  assert.equal(ui.posted.length, 0, 'a rail makes no request');
});

test('Crafting: the rail has All and the categories the page lists, with the same two files', async () => {
  const ui = await open('crafting', { '/api/player/crafting': crafting });
  const bs = buttons(ui, 'crhead');
  assert.deepEqual(bs.map((b) => b.dataset.crcat), ['', 'Water Discipline', 'Combat', 'Construction', 'Exploration', 'Vehicles', 'Essentials']);
  assert.equal(srcOf(bs[0]), '/categories/all_categories_selected.png');
  ui.click('[data-crcat="Combat"]'); await ui.settle();
  const after = buttons(ui, 'crhead');
  assert.equal(srcOf(after[2]), '/categories/combat_icon_selected.png');
  assert.equal(after[2].getAttribute('aria-label'), 'Combat (1 recipe)');
  assert.equal(cap(ui, 'crhead'), 'Combat (1 recipe)');
  assert.equal(ui.doc.querySelectorAll('#crout tbody tr').length, 1);
  assert.equal(ui.doc.activeElement.dataset.crcat, 'Combat');
});

test('hostile category names in the rows never make a file name or markup on the Research and Crafting rails: the rails list a fixed set, and every picture is a file of the fixed list', async () => {
  const labels = ['Journey', '../../etc/passwd', '__proto__', 'constructor', 'toString', 'hasOwnProperty', 'Water  Discipline!', 'combat', 'COMBAT', '<img src=x onerror=1>'];
  const odd = { rows: [...labels.map((l, i) => rr('RCP_' + i, { name: 'Row ' + i, category: l })), rr('RCP_Ok', { name: 'Fine', category: 'Combat' })] };
  const ui = await open('research', { '/api/player/research': odd });
  const bs = buttons(ui, 'rshead');
  const keyOf = (l) => l.toLowerCase().replace(/[^a-z0-9]+/g, '_').replace(/^_+|_+$/g, '');
  const known = new Set(['all_categories', 'essentials', 'water_discipline', 'combat', 'construction', 'exploration', 'vehicles', 'augmentations', 'uniques']);
  for (const b of bs) {
    const l = b.dataset.rscat === '' ? 'All Categories' : b.dataset.rscat;
    const img = b.querySelector('img');
    assert.equal(!!img, known.has(keyOf(l)), `${l}: a picture only for a name whose key is in the table`);
    if (img) assert.match(img.getAttribute('src'), /^\/categories\/[a-z_]+_(icon|icon_selected|selected)\.png$/);
    else assert.ok(b.classList.contains('cattext'), `${l}: the name as text`);
  }
  assert.equal(ui.doc.querySelector('img[src="x"]'), null, 'a hostile name is text');
  assert.ok([...ui.doc.querySelectorAll('#rshead img')].every((im) => /^\/categories\/[a-z_]+\.png$/.test(im.getAttribute('src'))), 'every picture is a file of the fixed list');
  // the same for Crafting
  const ui2 = await open('crafting', { '/api/player/crafting': { rows: labels.map((l, i) => ({ recipeId: 'R' + i, name: 'Row ' + i, category: l, source: 'Research', known: true, limited: false, uses: 0 })) } });
  assert.ok([...ui2.doc.querySelectorAll('#crhead img')].every((im) => /^\/categories\/[a-z_]+\.png$/.test(im.getAttribute('src'))));
  assert.equal(ui2.doc.querySelector('img[src="x"]'), null);
});

test('a picture that does not load gives way to the name, so a button is never an empty box', async () => {
  const ui = await open('research', { '/api/player/research': research });
  const b = ui.doc.querySelector('[data-rscat="Combat"]');
  const img = b.querySelector('img');
  img.dispatchEvent(new ui.w.Event('error'));
  assert.equal(b.querySelector('img'), null);
  assert.ok(b.classList.contains('cattext'));
  assert.equal(b.textContent, 'Combat (1 entry)');
  assert.equal(b.getAttribute('aria-label'), 'Combat (1 entry)', 'the name does not change');
  assert.ok(b.querySelector('img') === null && ui.doc.querySelector('[data-rscat="Vehicles"] img'), 'only that button changed');
});
