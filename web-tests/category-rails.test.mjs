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
const cap = (ui, head) => rail(ui, head).querySelector('.catrail-label').textContent;

test('Research: the rail shows the plain file for each category and the selected file for the chosen one; the name is the tooltip, the caption and the accessible name', async () => {
  const ui = await open('research', { '/api/player/research': research });
  const bs = buttons(ui, 'rshead');
  assert.equal(rail(ui, 'rshead').getAttribute('role'), 'group');
  assert.deepEqual(bs.map((b) => b.dataset.rscat), ['', 'Water Discipline', 'Combat', 'Construction', 'Exploration', 'Vehicles', 'Augmentations', 'Uniques', 'Essentials']);
  assert.equal(srcOf(bs[0]), '/categories/all_categories_selected.png', 'All is chosen: the selected file');
  assert.equal(bs[0].getAttribute('aria-pressed'), 'true');
  assert.equal(srcOf(bs[2]), '/categories/combat_icon.png');
  assert.equal(bs[2].getAttribute('aria-pressed'), 'false');
  assert.equal(cap(ui, 'rshead'), 'All categories', 'the box after the last diamond names the chosen entry; the count is in its tooltip and accessible name');
  assert.equal(bs[0].getAttribute('aria-label'), 'All categories (3 entries)');
  for (const b of bs) {
    assert.equal(b.tagName, 'BUTTON', 'a native button: Tab, Enter and Space work');
    assert.equal(b.getAttribute('type'), 'button');
    assert.ok(b.getAttribute('aria-label'), 'an accessible name');
    assert.ok(b.title.includes(b.getAttribute('aria-label').split(' (')[0]), 'the name is the tooltip too: ' + b.title);
    const img = b.querySelector('img');
    assert.equal(img.getAttribute('alt'), '', 'decorative: the name is on the button');
    assert.equal(img.getAttribute('width'), '55');
    assert.equal(img.getAttribute('height'), '55', 'the size is in the markup, so a picture loading moves nothing');
  }
  ui.click('[data-rscat="Vehicles"]'); await ui.settle();
  const after = buttons(ui, 'rshead');
  assert.equal(srcOf(after[5]), '/categories/vehicles_icon_selected.png');
  assert.equal(after[5].getAttribute('aria-pressed'), 'true');
  assert.equal(srcOf(after[0]), '/categories/all_categories_icon.png', 'the file for All when it is not chosen is its plain one');
  assert.equal(after.filter((b) => b.getAttribute('aria-pressed') == 'true').length, 1, 'one chosen');
  assert.equal(cap(ui, 'rshead'), 'Vehicles');
  assert.equal(after[5].getAttribute('aria-label'), 'Vehicles (2 entries)', 'Tau keeps its count in the accessible name');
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
  assert.equal(cap(ui, 'crhead'), 'Combat');
  assert.equal(ui.doc.querySelectorAll('#crout tbody tr').length, 1);
  assert.equal(ui.doc.activeElement.dataset.crcat, 'Combat');
});

test('Skills: the five schools have pictures; a group or school with none shows its name, and a hostile name stays text', async () => {
  const ui = await open('skills', { '/api/player/skills': sk });
  const bs = buttons(ui, 'skhead');
  assert.deepEqual(bs.map((b) => b.dataset.skgrp), ['Trooper', 'BeneGesserit', 'Fremen', 'Other']);
  assert.equal(srcOf(bs[0]), '/categories/trooper_icon_selected.png');
  assert.equal(srcOf(bs[1]), '/categories/bene_gesserit_icon.png', 'the key comes from the school name: Bene Gesserit -> bene_gesserit');
  assert.equal(cap(ui, 'skhead'), 'Trooper');
  assert.equal(bs[0].getAttribute('aria-label'), 'Trooper (1 learned)');
  // no picture for these two: the name as text, the same kind of button, still pressed-aware and named
  for (const b of [bs[2], bs[3]]) {
    assert.equal(b.querySelector('img'), null);
    assert.ok(b.classList.contains('cattext'));
    assert.equal(b.querySelector('span').textContent, b.dataset.catname, 'the tile shows the short name; the count is in the accessible name and the tooltip');
    assert.ok(b.getAttribute('aria-label').startsWith(b.dataset.catname + ' ('));
    assert.equal(b.getAttribute('aria-pressed'), 'false');
  }
  assert.equal(bs[3].textContent, 'Other', 'the skills the catalog does not know');
  assert.equal(bs[3].getAttribute('aria-label'), 'Other (0 learned)');
  assert.equal(ui.doc.querySelector('img[src="x"]'), null, 'a hostile school name is text');
  assert.equal(bs[2].textContent, 'Fremen ' + hostile);
  assert.equal(bs[2].getAttribute('aria-label'), 'Fremen ' + hostile + ' (0 learned)');
  ui.click('[data-skgrp="Other"]'); await ui.settle();
  const after = buttons(ui, 'skhead');
  assert.equal(after[3].getAttribute('aria-pressed'), 'true');
  assert.ok(after[3].classList.contains('on'));
  assert.equal(cap(ui, 'skhead'), 'Other', 'the box names a text-only entry too');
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
    else assert.equal(bs[n + 1].querySelector('span').textContent, l);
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
  assert.equal(b.textContent, 'Combat');
  assert.equal(b.getAttribute('aria-label'), 'Combat (1 entry)', 'the name does not change');
  assert.ok(b.querySelector('img') === null && ui.doc.querySelector('[data-rscat="Vehicles"] img'), 'only that button changed');
});

// ---- the look of the rails (#1416): the console's layout, the diamonds turned upright, the purple state, no blue ----
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
const here = path.dirname(fileURLToPath(import.meta.url));
const css = fs.readFileSync(path.join(here, '..', 'internal', 'web', 'static', 'app.css'), 'utf8').replace(/\r\n/g, '\n');
// every rule of the stylesheet whose selector names the rail (inside a media query too)
const railRules = () => [...css.matchAll(/([^{}]*\.(?:catrail|catbtn)[^{}]*)\{([^{}]*)\}/g)].map((m) => ({ sel: m[1].trim().split('\n').pop().trim(), body: m[2] }));
const ruleOf = (selector) => railRules().find((r) => r.sel === selector || r.sel.endsWith(' ' + selector) || r.sel.endsWith('}' + selector));

test('the rail is the console\'s layout: icons in one centred group, the chosen name in a box after the last icon, a line element behind', async () => {
  const ui = await open('crafting', { '/api/player/crafting': crafting });
  ui.click('[data-crcat="Vehicles"]'); await ui.settle();
  const items = rail(ui, 'crhead').querySelector('.catrail-items');
  assert.deepEqual([...items.children].map((c) => c.className), ['catrail-icons', 'catrail-label'], 'the icons, then the label: the label is the last thing on the line');
  assert.equal(items.querySelector('.catrail-icons').querySelectorAll('button').length, 7, 'every button is in the group, none in the label');
  assert.equal(items.lastElementChild.textContent, 'Vehicles');
  assert.equal(rail(ui, 'crhead').querySelector('.catrail-label').closest('.catrail'), rail(ui, 'crhead'));
  for (const b of buttons(ui, 'crhead')) assert.match(b.dataset.category, /^[a-z_]+$/, 'the key the style sheet turns the picture by');
  // the line: one ::before of the rail from the left edge to the right edge, under the icons (the icons sit in a stacked layer above it)
  const line = ruleOf('.catrail::before');
  assert.ok(line, 'a ::before line');
  assert.match(line.body, /left:\s*0/); assert.match(line.body, /right:\s*0/); assert.match(line.body, /position:\s*absolute/); assert.match(line.body, /height:\s*3px/);
  assert.match(ruleOf('.catrail').body, /position:\s*relative/);
  const itemsRule = ruleOf('.catrail-items');
  assert.match(itemsRule.body, /position:\s*relative/); assert.match(itemsRule.body, /z-index:\s*1/, 'the icons are above the line');
  assert.match(itemsRule.body, /justify-content:\s*center/, 'centred'); assert.match(itemsRule.body, /flex-wrap:\s*wrap/, 'the box drops below, and a phone wraps, as the console does');
});

test('the pictures are turned upright as the console does: 55 px art in a 76 px button, 45 degrees, Combat 135, the selected Construction and All -45', () => {
  assert.match(ruleOf('.catbtn').body, /width:\s*76px/); assert.match(ruleOf('.catbtn').body, /height:\s*76px/);
  const img = ruleOf('.catbtn img').body;
  assert.match(img, /width:\s*55px/); assert.match(img, /height:\s*55px/); assert.match(img, /transform:\s*rotate\(45deg\)/);
  assert.match(ruleOf('.catbtn[data-category="combat"] img').body, /rotate\(135deg\)/);
  const sel = railRules().find((r) => r.sel.includes('.catbtn.on[data-category="construction"] img') && r.sel.includes('.catbtn.on[data-category="all_categories"] img'));
  assert.ok(sel && /rotate\(-45deg\)/.test(sel.body));
  assert.match(ruleOf('.catrail-label').body, /font-size:\s*(1[2-9]|[2-9]\d)px/, 'the name box keeps the text floor');
  assert.match(ruleOf('.catbtn.cattext').body, /font-size:\s*var\(--t-md\)/, 'a text tile is 13 px, above the 12 px floor');
});

test('the state is the picture and a purple glow; no blue anywhere in the rail\'s styles; the focus ring is gold and purple and only for the keyboard', () => {
  const rules = railRules();
  assert.ok(rules.length > 15);
  const hue = (hex) => { const n = hex.length == 4 ? [...hex.slice(1)].map((c) => parseInt(c + c, 16)) : [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16)); const [r, g, b] = n.map((v) => v / 255); const mx = Math.max(r, g, b), mn = Math.min(r, g, b), d = mx - mn; if (!d) return -1; const h = mx == r ? ((g - b) / d) % 6 : mx == g ? (b - r) / d + 2 : (r - g) / d + 4; return ((h * 60) + 360) % 360; };
  for (const { sel, body } of rules) {
    assert.doesNotMatch(body, /var\(--(?:focus|acc|c-spice|c-blue|c-sky|fill)\b/, `${sel}: a theme blue token`);
    assert.doesNotMatch(body, /\b(?:blue|dodgerblue|royalblue|deepskyblue)\b/i, sel);
    for (const hx of body.match(/#[0-9a-fA-F]{6}\b|#[0-9a-fA-F]{3}\b/g) || []) { const h = hue(hx); assert.ok(h < 185 || h > 265, `${sel}: ${hx} is blue (hue ${Math.round(h)})`); }
    for (const m of body.matchAll(/rgba?\((\d+),\s*(\d+),\s*(\d+)/g)) { const hx = '#' + [m[1], m[2], m[3]].map((v) => (+v).toString(16).padStart(2, '0')).join(''); const h = hue(hx); assert.ok(h < 185 || h > 265, `${sel}: ${hx} is blue`); }
  }
  assert.match(ruleOf('.catrail').body, /--cat-gold:#c1995b/i, 'the game\'s outline gold');
  assert.match(ruleOf('.catrail').body, /--cat-purple:#a35dac/i, 'the game\'s selected purple');
  assert.match(ruleOf('.catrail').body, /--cat-hover:#623568/i, 'the game\'s hover outline');
  assert.match(ruleOf('.catbtn.on img').body, /drop-shadow\(0 0 5px var\(--cat-glow\)\)/, 'the selected glow');
  assert.match(ruleOf('.catbtn:hover:not(.on) img').body, /var\(--cat-hover\)/, 'the console\'s hover look');
  assert.doesNotMatch(ruleOf('.catbtn.on').body, /border|box-shadow:\s*inset|outline/, 'no box round the chosen tile: the picture is the state');
  const ring = ruleOf('.catbtn:focus-visible').body;
  assert.match(ring, /outline:\s*2px solid var\(--cat-gold\)/); assert.match(ring, /var\(--cat-purple\)/);
  assert.match(ruleOf('.catbtn:focus:not(:focus-visible)').body, /outline:\s*0/, 'a click or the selection shows no ring');
  // dark and light: the light looks have their own, darker set of the same tokens
  assert.match(css, /:root\[data-theme="light"\] \.catrail\{[^}]*--cat-gold:#8a6a2c/);
  assert.match(css, /prefers-color-scheme:light\)\{:root:not\(\[data-theme="dark"\]\) \.catrail\{[^}]*--cat-gold:#8a6a2c/);
});

test('the Water Discipline tab slot has the game\'s cube, drawn as a diamond with a glyph mask; the category of that name keeps the drop', async () => {
  const withTab = { ...research, rows: [...research.rows, rr('WD_1', { name: 'Water one', category: 'Water Discipline' }), rr('TAB_1', { name: 'Tab one', category: 'Water Discipline', tab: 'Water Discipline' })], tabEntries: [] };
  const ui = await open('research', { '/api/player/research': withTab });
  const tab = ui.doc.querySelector('[data-rscat="tab:Water Discipline"]');
  assert.ok(tab, 'the tab button is on the rail');
  assert.ok(tab.classList.contains('catglyph'));
  assert.equal(tab.querySelector('img'), null, 'a CSS diamond and a mask, not a picture of the drop');
  assert.ok(tab.querySelector('.catdia') && tab.querySelector('.catcube'));
  assert.equal(tab.dataset.category, 'tab_water_discipline');
  assert.equal(tab.getAttribute('aria-label'), 'Water Discipline tab', 'the accessible name is unchanged');
  assert.equal(tab.dataset.catname, 'Water Discipline');
  const cat = ui.doc.querySelector('[data-rscat="Water Discipline"]');
  assert.equal(srcOf(cat), '/categories/water_discipline_icon.png', 'the category keeps its drop');
  assert.match(css, /\.catbtn \.catcube\{[^}]*mask:url\(category-glyphs\/water-discipline-cube.png\)/);
  ui.click('[data-rscat="tab:Water Discipline"]'); await ui.settle();
  assert.ok(ui.doc.querySelector('[data-rscat="tab:Water Discipline"]').classList.contains('on'));
  assert.equal(cap(ui, 'rshead'), 'Water Discipline');
  assert.equal(ui.doc.activeElement.dataset.rscat, 'tab:Water Discipline');
});
