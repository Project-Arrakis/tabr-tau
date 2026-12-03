// The category icon rails of Research, Crafting and Skills (#1388): the console's category icons, a plain file and a selected file per category, with the name as tooltip, caption and accessible name,
// aria-pressed, a name-only fallback for a category with no picture, and the focus kept on the pressed button when the rail is drawn again. Static pictures and page markup only: no request is made by a rail.
import test from 'node:test';
import assert from 'node:assert/strict';
import { boot, closeAll } from './boot.mjs';

test.afterEach(() => closeAll());

const rr = (id, o) => ({ itemKey: id, name: 'X', category: 'Combat', productGroup: 'Iron Products', type: 'Recipe', state: 'NotPurchased', isNew: false, unlockKind: 'recipe', unlockId: 'X', purchased: false, materialized: false, unlocked: false, needsRepair: false, actionable: true, ...o });
const research = { rows: [rr('RCP_Rifle', { name: 'Rifle' }), rr('RCP_Sand', { name: 'Sandbike', category: 'Vehicles' }), rr('RCP_Two', { name: 'Two', category: 'Vehicles' })] };
const crafting = { rows: [{ recipeId: 'HealthPackRecipe', name: 'Health Pack', category: 'Essentials', source: 'SchematicPickup', known: true, limited: false, uses: 0 }, { recipeId: 'T4_Rifle_Recipe', name: 'Rifle', category: 'Combat', source: 'Research', known: false, limited: false, uses: 0 }] };
const hostile = '<img src=x onerror=1>';
const sk = { total: 10, unspent: 4, spent: 6, schools: [{ key: 'Trooper', label: 'Trooper' }, { key: 'BeneGesserit', label: 'Bene Gesserit' }, { key: 'Fremen', label: 'Fremen ' + hostile }], modules: [
  { id: 'Skills.Ability.Sprint', name: 'Sprint', school: 'Trooper', kind: 'Ability', rank: 1, max: 3, spent: 1, ladder: [1, 3, 6], known: true },
  { id: 'Skills.Ability.Odd', name: 'Odd', school: 'Other', kind: 'Ability', rank: 0, max: 0, spent: 0, ladder: [], known: false }] };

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

test('Skills: the five schools have pictures; a group or school with none shows its name, and a hostile name stays text', async () => {
  const ui = await open('skills', { '/api/player/skills': sk });
  const bs = buttons(ui, 'skhead');
  assert.deepEqual(bs.map((b) => b.dataset.skgrp), ['Trooper', 'BeneGesserit', 'Fremen', 'Other']);
  assert.equal(srcOf(bs[0]), '/categories/trooper_icon_selected.png');
  assert.equal(srcOf(bs[1]), '/categories/bene_gesserit_icon.png', 'the key comes from the school name: Bene Gesserit -> bene_gesserit');
  assert.equal(cap(ui, 'skhead'), 'Trooper (1 learned)');
  // no picture for these two: the name as text, the same kind of button, still pressed-aware and named
  for (const b of [bs[2], bs[3]]) {
    assert.equal(b.querySelector('img'), null);
    assert.ok(b.classList.contains('cattext'));
    assert.equal(b.querySelector('span').textContent, b.getAttribute('aria-label'));
    assert.equal(b.getAttribute('aria-pressed'), 'false');
  }
  assert.equal(bs[3].textContent, 'Other (0 learned)', 'the skills the catalog does not know');
  assert.equal(ui.doc.querySelector('img[src="x"]'), null, 'a hostile school name is text');
  assert.equal(bs[2].textContent, 'Fremen ' + hostile + ' (0 learned)');
  ui.click('[data-skgrp="Other"]'); await ui.settle();
  const after = buttons(ui, 'skhead');
  assert.equal(after[3].getAttribute('aria-pressed'), 'true');
  assert.ok(after[3].classList.contains('on'));
  assert.equal(cap(ui, 'skhead'), 'Other (0 learned)', 'the caption names a text-only entry too');
  assert.equal(srcOf(after[0]), '/categories/trooper_icon.png');
  assert.equal(ui.doc.activeElement.dataset.skgrp, 'Other');
});

test('a name outside the table never makes a file name: it is text, whatever it says', async () => {
  const labels = ['Journey', '../../etc/passwd', '__proto__', 'constructor', 'toString', 'hasOwnProperty', 'Bene  Gesserit!', 'bene gesserit'];
  const odd = { ...sk, schools: [{ key: 'Trooper', label: 'Trooper' }, ...labels.map((l) => ({ key: l, label: l })), { key: 'Mentat', label: 'MENTAT' }], modules: [] };
  const ui = await open('skills', { '/api/player/skills': odd });
  const bs = buttons(ui, 'skhead');
  assert.equal(bs.length, labels.length + 3, 'Trooper, the labels, Mentat and Other');
  for (const [n, l] of labels.entries()) {
    const known = l.toLowerCase().replace(/[^a-z0-9]+/g, '_').replace(/^_+|_+$/g, '') == 'bene_gesserit';
    assert.equal(!!bs[n + 1].querySelector('img'), known, `${l}: a picture only for a name whose key is in the table`);
    if (known) assert.match(srcOf(bs[n + 1]), /^\/categories\/bene_gesserit_icon\.png$/, 'the key is the name lower-cased with the non-letters turned into _');
    else assert.equal(bs[n + 1].querySelector('span').textContent, `${l} (0 learned)`);
  }
  assert.equal(srcOf(bs[labels.length + 1]), '/categories/mentat_icon.png', 'the case of the name does not matter');
  assert.ok([...ui.doc.querySelectorAll('#skhead img')].every((im) => /^\/categories\/[a-z_]+\.png$/.test(im.getAttribute('src'))), 'every picture is a file of the fixed list');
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
