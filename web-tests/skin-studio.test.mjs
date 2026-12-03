// The Skin studio (#1472, slice 1): the dialog of skin-studio.js, its item in the Theme menu, and the skin that skin-boot.js puts on the page before the first paint. The real files run in jsdom over the
// editor's own pages (no browser window is opened, nothing is fetched); how the dialog looks is a visual check in a real browser. The reader's own rules are in skin.hostile.test.mjs.
// Payloads that look like markup are built from character codes (the repository's static checks refuse such literals in a test).
import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { JSDOM } from 'jsdom';

const here = path.dirname(fileURLToPath(import.meta.url));
const static_ = path.join(here, '..', 'internal', 'web', 'static');
const read = (n) => fs.readFileSync(path.join(static_, n), 'utf8').replace(/\r\n/g, '\n');
const SCRIPTS = { motion: read('motion-boot.js'), look: read('look-boot.js'), boot: read('skin-boot.js'), studio: read('skin-studio.js'), menu: read('theme-menu.js') };
const LT = String.fromCharCode(60);
const GT = String.fromCharCode(62);
const open = [];
test.after(() => { while (open.length) open.pop().close(); });
const plain = (v) => JSON.parse(JSON.stringify(v));

// opts.page: 'index.html' | 'locked.html'; opts.store: what storage holds first; opts.light: the system asks for Dayside; opts.blocked: storage throws on every touch; opts.studio: false leaves the studio script out
function page(opts = {}) {
  const name = opts.page || 'index.html';
  const dom = new JSDOM(read(name), { url: 'http://127.0.0.1:8090/', runScripts: 'outside-only', pretendToBeVisual: true });
  const w = dom.window;
  open.push(w);
  const media = { light: !!opts.light };
  w.matchMedia = (q) => ({ matches: q.includes('prefers-color-scheme: light') ? media.light : false, addEventListener() {}, removeEventListener() {} });
  w.innerWidth = 1024; w.innerHeight = 700;
  w.Element.prototype.getBoundingClientRect = function () { return { width: 80, height: 28, left: 900, top: 10, right: 980, bottom: 38 }; };
  for (const [k, v] of Object.entries(opts.store || {})) w.localStorage.setItem(k, v);
  if (opts.blocked) Object.defineProperty(w, 'localStorage', { get() { throw new Error('storage is blocked'); } });
  if (name === 'index.html') w.eval(SCRIPTS.motion);
  w.eval(SCRIPTS.look);
  w.eval(SCRIPTS.boot);
  if (name === 'index.html') { if (opts.studio !== false) w.eval(SCRIPTS.studio); w.eval(SCRIPTS.menu); }
  const d = w.document;
  const html = d.documentElement;
  const $ = (id) => d.getElementById(id);
  const q = (s) => d.querySelector(s);
  const qa = (s) => [...d.querySelectorAll(s)];
  const click = (el) => { assert.ok(el, 'no element to click'); el.dispatchEvent(new w.MouseEvent('click', { bubbles: true, cancelable: true })); };
  const type = (el, v) => { el.value = v; el.dispatchEvent(new w.Event('input', { bubbles: true })); };
  const change = (el, v) => { if (v !== undefined) el.value = v; el.dispatchEvent(new w.Event('change', { bubbles: true })); };
  const key = (el, k) => el.dispatchEvent(new w.KeyboardEvent('keydown', { key: k, bubbles: true, cancelable: true }));
  const check = (el, on) => { el.checked = on; el.dispatchEvent(new w.Event('change', { bubbles: true })); };
  const props = () => { const out = {}; for (let i = 0; i < html.style.length; i++) out[html.style[i]] = html.style.getPropertyValue(html.style[i]); return out; };
  const wait = (ms = 40) => new Promise((r) => w.setTimeout(r, ms));
  const openStudio = () => { w.TauSkinStudio.open($('theme-btn') || null); return $('ss-dialog'); };
  const disabled = (id) => $(id).getAttribute('aria-disabled') === 'true';
  const text = (id) => $(id).textContent;
  const tab = (t) => { click($('ss-tab-' + t)); };
  return { w, d, html, $, q, qa, click, type, change, key, check, props, wait, openStudio, disabled, text, tab, media, store: opts.blocked ? null : w.localStorage, T: w.TauSkin };
}
const GOOD = () => ({
  format: 'tau-skin', version: 1, name: 'Harbour Dusk', author: 'A friend', description: 'Slate blue with a pale gold accent.',
  colours: { custom: true, appearance: 'dark', background: '#10161c', panel: '#19212a', accent: '#d2a84c', secondary: '#c9d3dd', overrides: {} },
  type: { bodyFont: 'system', headingFont: 'body', textScale: 1.05, headingTracking: 0.03, headingUppercase: false },
  shape: { radius: 5, density: 'standard', shadow: 'standard' },
});
const apply = (p, id) => { p.click(p.q('[data-apply="' + id + '"]')); };
const MANY = (n) => JSON.stringify({ v: 1, profiles: Array.from({ length: n }, (_, i) => ({ id: 'p' + (i + 1), skin: { ...GOOD(), name: 'Saved ' + String.fromCharCode(65 + i) } })) });

test('the head and the body load the skin files in the right order, on the editor page; the locked page loads the boot script only', () => {
  const idx = read('index.html');
  const head = idx.slice(0, idx.indexOf('</head>'));
  const at = (f) => idx.indexOf('src="/' + f + '"');
  const inHead = (f) => head.indexOf('src="/' + f + '"');
  assert.ok(inHead('skin-boot.js') > inHead('look-boot.js') && inHead('look-boot.js') > -1, 'the skin script comes after the look script (it reads the theme)');
  assert.ok(head.indexOf('<link rel="stylesheet" href="/skin-studio.css">') > head.indexOf('<link rel="stylesheet" href="/app.css">'));
  assert.ok(at('skin-studio.js') > idx.indexOf('</head>') && at('skin-studio.js') < at('theme-menu.js'), 'the studio is there before the menu looks for it');
  assert.ok(at('theme-menu.js') < at('app.js'));
  const locked = read('locked.html');
  assert.ok(locked.includes('src="/skin-boot.js"'));
  assert.ok(!locked.includes('src="/skin-studio.js"'), 'no studio on the locked page');
  assert.ok(locked.includes('href="/skin-studio.css"'), 'but the stylesheet with the capitals rule');
  for (const f of [idx, locked]) assert.ok(!/<script(?![^>]*\ssrc=)[^>]*>/.test(f), 'no inline script');
});

test('the locked page applies a kept skin too, and has no studio', () => {
  const night = page().T.PRESETS[1];
  const p = page({ page: 'locked.html', store: { tauSkin: JSON.stringify({ id: night.id, skin: night.skin }) } });
  assert.equal(p.props()['--c-panel'], '#161d26');
  assert.equal(p.w.TauSkinStudio, undefined);
  assert.equal(p.$('theme-studio'), null);
});

test('the Theme menu ends with a Skin studio... item that the keyboard reaches and that opens the dialog; the menu closes and focus comes back to the Theme button', async () => {
  const p = page();
  const btn = p.$('theme-btn'); const item = p.$('theme-studio');
  assert.ok(item, 'the item is there');
  assert.equal(item.getAttribute('role'), 'menuitem');
  assert.equal(item.getAttribute('aria-haspopup'), 'dialog');
  assert.equal(item.textContent, 'Skin studio...');
  const menu = p.$('theme-menu');
  assert.equal(menu.lastElementChild, item, 'last in the menu');
  assert.equal(p.qa('#theme-menu [role="menuitemradio"]').length, page({ studio: false }).qa('#theme-menu [role="menuitemradio"]').length, 'the radio items are unchanged');
  p.click(btn);
  assert.equal(menu.hidden, false);
  p.key(p.d.activeElement, 'End');
  assert.equal(p.d.activeElement, item, 'End reaches the item');
  p.key(item, 'Enter');
  assert.equal(menu.hidden, true, 'the menu is closed');
  assert.equal(p.$('ss-dialog').hasAttribute('open'), true);
  assert.equal(p.$('ss-dialog').getAttribute('aria-labelledby'), 'ss-title');
  assert.equal(p.$('ss-title').textContent, 'Skin studio');
  p.click(p.$('ss-close'));
  await p.wait();
  assert.equal(p.$('ss-dialog').hasAttribute('open'), false);
  assert.equal(p.d.activeElement, btn, 'focus is back on the Theme button');
  // a click does the same, and the radio items still work
  p.click(btn);
  p.click(item);
  assert.equal(p.$('ss-dialog').hasAttribute('open'), true);
  p.click(p.$('ss-close'));
});

test('a page whose studio script is missing still has a working menu without the item', () => {
  const p = page({ studio: false });
  assert.equal(p.$('theme-studio'), null);
  assert.ok(p.$('theme-btn'));
});

test('the dialog: six tabs and panels, every control named, the later slices marked and holding no control, the preview hidden from assistive technology', () => {
  const p = page();
  const dlg = p.openStudio();
  assert.equal(p.qa('#ss-dialog [role="tab"]').length, 6);
  assert.equal(p.qa('#ss-dialog [role="tabpanel"]').length, 6);
  assert.deepEqual(p.qa('#ss-dialog [role="tab"]').map((t) => t.textContent), ['Skin presets', 'Colours', 'Type and shapes', 'Shell structure Later slice', 'Navigation builder Later slice', 'Widget layout Later slice']);
  const unnamed = [];
  for (const el of dlg.querySelectorAll('input, select, textarea, button')) {
    const id = el.id;
    const named = (id && dlg.querySelector('label[for="' + id + '"]')) || el.closest('label') || el.getAttribute('aria-label') || el.getAttribute('aria-labelledby') || (el.textContent || '').trim();
    if (!named) unnamed.push(el.outerHTML.slice(0, 80));
  }
  assert.deepEqual(unnamed, []);
  for (const t of ['shell', 'nav', 'widgets']) {
    const pan = p.$('ss-pan-' + t);
    assert.equal(pan.querySelectorAll('input, select, textarea, button, a').length, 0, t + ' holds no control yet');
    assert.match(pan.textContent, /Later slice/);
  }
  for (const id of ['ss-pv-c', 'ss-pv-t']) { assert.equal(p.$(id).getAttribute('aria-hidden'), 'true'); assert.equal(p.$(id).hasAttribute('inert'), true); }
  assert.equal(p.$('ss-state').querySelectorAll('[aria-live], [role="status"]').length >= 2, true);
  // nothing in it is markup made from a string: no script, image, link or form element, and no handler attribute
  assert.equal(dlg.querySelectorAll('script, img, iframe, a, form, object, embed, link').length, 0);
  assert.equal([...dlg.querySelectorAll('*')].some((e) => [...e.attributes].some((a) => /^on/i.test(a.name))), false);
});

test('Skin presets: the standard look and six presets as cards; Apply puts a preset on the page, keeps it, and marks the card Applied; the page reads it back after a reload', async () => {
  const p = page();
  p.openStudio();
  const cards = p.qa('#ss-presets .ss-pcard');
  assert.deepEqual(cards.map((c) => c.querySelector('h4').textContent), ['Tau standard', 'Dust Line', 'Night Watch', 'Salt Flat', 'Basalt Quiet', 'Lantern Hall', 'Copper Ledger']);
  assert.equal(p.q('[data-id="std"]').getAttribute('data-applied'), 'true', 'the standard look is on the page to begin with');
  assert.equal(p.q('[data-id="std"] button').textContent, 'Applied: Tau standard');
  assert.deepEqual(p.props(), {}, 'and sets nothing on the root');
  for (const c of cards) { assert.equal(c.querySelectorAll('.ss-sw i').length, 4, 'four colour chips'); assert.match(c.querySelector('small').textContent, /^by Tau · Shell: Top tabs · Density: /); }
  apply(p, 'night-watch');
  assert.equal(p.props()['--c-panel'], '#161d26');
  assert.equal(p.props()['--r-3'], '2px');
  assert.equal(p.props()['--hit'], '28px');
  assert.equal(p.html.getAttribute('data-skin-caps'), 'on');
  assert.equal(p.q('[data-id="night-watch"]').getAttribute('data-applied'), 'true');
  assert.equal(p.q('[data-id="night-watch"] button').textContent, 'Applied: Night Watch');
  assert.equal(p.q('[data-id="std"]').getAttribute('data-applied'), 'false');
  assert.equal(p.q('[data-id="night-watch"] button').getAttribute('aria-disabled'), 'true');
  assert.equal(p.d.activeElement, p.q('[data-apply="night-watch"]'), 'focus stays on the button that was pressed');
  await p.wait();
  assert.match(p.text('ss-msg'), /Night Watch is on the page/);
  assert.match(p.text('ss-applied'), /^On the page: Night Watch\. Nothing to apply\.$/);
  const kept = JSON.parse(p.store.getItem('tauSkin'));
  assert.equal(kept.id, 'night-watch');
  assert.equal(kept.skin.name, 'Night Watch');
  // pressing an Applied button again does nothing
  p.click(p.q('[data-apply="night-watch"]'));
  assert.equal(p.q('[data-id="night-watch"]').getAttribute('data-applied'), 'true');
  // a new page: the skin is on the root before anything else runs, and the studio shows it as applied
  const again = page({ store: { tauSkin: p.store.getItem('tauSkin') } });
  assert.equal(again.props()['--c-panel'], '#161d26');
  again.openStudio();
  assert.equal(again.q('[data-id="night-watch"]').getAttribute('data-applied'), 'true');
  assert.equal(again.$('ss-name').value, 'Night Watch');
});

test('Reset to the standard look leaves the root clean and the key removed, and keeps the saved profiles', async () => {
  const p = page({ store: { tauSkins: MANY(2) } });
  p.openStudio();
  apply(p, 'lantern-hall');
  assert.ok(Object.keys(p.props()).length > 10);
  p.click(p.$('ss-reset'));
  assert.deepEqual(p.props(), {});
  assert.equal(p.html.hasAttribute('data-skin-caps'), false);
  assert.equal(p.store.getItem('tauSkin'), null);
  assert.equal(p.qa('#ss-saved li').length, 2, 'the profiles are kept');
  assert.notEqual(p.store.getItem('tauSkins'), null);
  assert.equal(p.q('[data-id="std"]').getAttribute('data-applied'), 'true');
  await p.wait();
  assert.match(p.text('ss-msg'), /standard look is back\. Your saved profiles are kept/);
});

test('a skin for the other appearance: its colours do not show, the line above the cards says so, and type and shape still apply', () => {
  const p = page();
  p.openStudio();
  apply(p, 'salt-flat');
  assert.equal(p.props()['--c-panel'], undefined);
  assert.equal(p.props()['--r-3'], '8px');
  assert.match(p.text('ss-showline'), /Salt Flat\. Its colours are for Dayside and do not show in Dark; the look.s own colours show\. Type and shape still apply\./);
  p.w.TauLook.setTheme('light');
  assert.equal(p.props()['--c-panel'], '#fbf9f4');
  assert.match(p.text('ss-showline'), /^On the page: Salt Flat\.$/);
  assert.equal(p.q('[data-id="std"] small') !== null, true);
});

test('the Theme menu says that a skin overrides the palette while a skin with colours shows', () => {
  const p = page();
  const note = p.q('#theme-menu [data-thskin]');
  p.click(p.$('theme-btn'));
  assert.equal(note.hidden, true);
  p.T.setActive(p.T.PRESETS[1].skin, 'night-watch');
  p.click(p.$('theme-btn')); p.click(p.$('theme-btn'));
  assert.equal(note.hidden, false);
  assert.match(note.textContent, /A skin is on: its colours override the palette\./);
  p.T.setActive(p.T.PRESETS[2].skin, 'salt-flat'); // Dayside colours in Dark: nothing overrides
  assert.equal(note.hidden, true);
});

test('Save profile: a changed skin is saved under its own name, listed, kept in the browser, applied by name; saving again saves over it; Delete asks first', async () => {
  const p = page();
  p.openStudio();
  apply(p, 'dust-line');
  assert.equal(p.disabled('ss-save'), true, 'a built-in name cannot be saved');
  assert.match(p.text('ss-savewhy'), /"Dust Line" is a built-in skin\./);
  assert.equal(p.$('ss-save').getAttribute('aria-describedby'), 'ss-savewhy');
  p.type(p.$('ss-name'), 'My ember');
  assert.equal(p.disabled('ss-save'), false);
  assert.equal(p.$('ss-savewhy').hidden, true);
  assert.equal(p.disabled('ss-apply'), false, 'the new name is a change to apply');
  assert.match(p.text('ss-applied'), /You have changes that are not applied yet\./);
  p.tab('colours');
  p.type(p.$('ss-c-accent-hex'), '#e0642a');
  assert.equal(p.$('ss-c-accent-pick').value, '#e0642a');
  p.click(p.$('ss-save'));
  await p.wait();
  assert.match(p.text('ss-msg'), /Saved "My ember" as a new profile/);
  const list = JSON.parse(p.store.getItem('tauSkins'));
  assert.equal(list.profiles.length, 1);
  assert.equal(list.profiles[0].id, 'p1');
  assert.equal(list.profiles[0].skin.colours.accent, '#e0642a');
  assert.equal(list.profiles[0].skin.name, 'My ember');
  p.tab('presets');
  assert.equal(p.qa('#ss-saved li').length, 1);
  assert.match(p.text('ss-saved-count'), /^\(1 of 12\)$/);
  assert.equal(p.$('ss-saved-empty').hidden, true);
  // Dust Line is still the skin on the page (Save does not apply); applying the profile by its button puts it there
  assert.equal(p.q('[data-id="dust-line"]').getAttribute('data-applied'), 'true');
  p.click(p.q('[data-load="p1"]'));
  assert.equal(p.props()['--c-blue'], '#e0642a');
  assert.equal(p.q('#ss-saved li').getAttribute('data-applied'), 'true');
  assert.equal(JSON.parse(p.store.getItem('tauSkin')).id, 'p1');
  // saving over it keeps one profile
  p.type(p.$('ss-author'), 'Me');
  p.click(p.$('ss-save'));
  assert.equal(JSON.parse(p.store.getItem('tauSkins')).profiles.length, 1);
  assert.equal(JSON.parse(p.store.getItem('tauSkins')).profiles[0].skin.author, 'Me');
  assert.equal(JSON.parse(p.store.getItem('tauSkin')).skin.author, 'Me', 'the skin on the page is that profile, so it follows');
  // delete asks first, with focus on Keep; Keep goes back to Delete; Yes deletes, moves focus to the list heading, and the skin on the page stays as an unsaved one
  p.click(p.q('[data-del="p1"]'));
  assert.equal(p.q('.ss-confirm').getAttribute('role'), 'group');
  assert.match(p.q('.ss-confirm').textContent, /Delete "My ember"\? This cannot be undone\./);
  assert.equal(p.d.activeElement, p.q('[data-del-no="p1"]'));
  p.click(p.q('[data-del-no="p1"]'));
  assert.equal(p.qa('#ss-saved li').length, 1);
  assert.equal(p.d.activeElement, p.q('[data-del="p1"]'));
  p.click(p.q('[data-del="p1"]')); p.click(p.q('[data-del-yes="p1"]'));
  assert.equal(p.qa('#ss-saved li').length, 0);
  assert.equal(p.d.activeElement, p.$('ss-saved-h'));
  assert.deepEqual(JSON.parse(p.store.getItem('tauSkins')).profiles, [], 'the list is empty (its counter stays, so the id p1 is not used again)');
  assert.match(p.text('ss-applied'), /My ember \(not saved\)/);
  assert.equal(JSON.parse(p.store.getItem('tauSkin')).id, null);
  assert.equal(p.props()['--c-blue'], '#e0642a', 'the skin stays until you change it');
});

test('Save and Apply explain themselves in words next to the buttons: no name, a built-in name, a name used twice, a full list', () => {
  const p = page({ store: { tauSkins: MANY(1) } });
  p.openStudio();
  p.type(p.$('ss-name'), '');
  assert.equal(p.disabled('ss-save'), true);
  assert.match(p.text('ss-savewhy'), /Give the skin a name\./);
  assert.equal(p.disabled('ss-apply'), true, 'an empty name is refused by the reader, so Apply says so too');
  assert.equal(p.$('ss-apply').getAttribute('aria-describedby'), 'ss-savewhy');
  for (const n of ['Tau standard', 'tau STANDARD', 'night watch']) { p.type(p.$('ss-name'), n); assert.equal(p.disabled('ss-save'), true, n); assert.match(p.text('ss-savewhy'), /built-in skin/); }
  p.type(p.$('ss-name'), 'saved a');
  assert.equal(p.disabled('ss-save'), true);
  assert.match(p.text('ss-savewhy'), /Another saved profile is called "saved a"/);
  p.type(p.$('ss-name'), 'A name with a slash/');
  assert.equal(p.disabled('ss-save'), true, 'a name the reader would refuse');
  assert.match(p.text('ss-savewhy'), /letters, digits, spaces/);
  assert.equal(p.disabled('ss-apply'), true);
  p.type(p.$('ss-name'), 'Fresh name');
  assert.equal(p.disabled('ss-save'), false);
  // a full list
  const full = page({ store: { tauSkins: MANY(12) } });
  full.openStudio();
  full.type(full.$('ss-name'), 'One too many');
  assert.equal(full.disabled('ss-save'), true);
  assert.match(full.text('ss-savewhy'), /Your list is full \(12 of 12\)/);
  assert.match(full.text('ss-saved-count'), /\(12 of 12, full\)/);
  // but an open profile can be saved over
  full.click(full.q('[data-load="p3"]'));
  full.click(full.$('ss-ask-go')); // the name just typed is thrown away: the studio asks
  full.type(full.$('ss-author'), 'Someone');
  assert.equal(full.disabled('ss-save'), false);
  full.click(full.$('ss-save'));
  assert.equal(JSON.parse(full.store.getItem('tauSkins')).profiles.length, 12);
});

test('the contrast gate: colours that fail switch Apply and Save off, say why in words, and the checks show every ratio; the colours that are fixed switch them on', async () => {
  const p = page();
  p.openStudio();
  apply(p, 'dust-line');
  p.type(p.$('ss-name'), 'Grey');
  const onPage = p.props();
  p.tab('colours');
  assert.match(p.text('ss-gate-sum'), /^All 14 checks pass\./);
  assert.equal(p.qa('#ss-gate-rows tr').length, 14);
  p.type(p.$('ss-c-background-hex'), '#808080');
  p.type(p.$('ss-c-panel-hex'), '#8a8a8a');
  assert.equal(p.disabled('ss-apply'), true);
  assert.equal(p.disabled('ss-save'), true);
  assert.equal(p.$('ss-block').hidden, false);
  assert.match(p.text('ss-block-t'), /These colours fail the contrast checks, so this skin cannot be applied or saved yet\./);
  assert.equal(p.$('ss-apply').getAttribute('aria-describedby'), 'ss-block');
  assert.equal(p.$('ss-save').getAttribute('aria-describedby'), 'ss-block');
  assert.match(p.text('ss-gate-sum'), /\d of 14 checks fail\. Fix them to apply or save: /);
  assert.ok(p.qa('#ss-gate-rows tr').some((r) => /Fail$/.test(r.textContent)), 'a failing check says Fail in words');
  assert.ok(p.qa('#ss-gate-rows tr').every((r) => /:1/.test(r.cells[1].textContent) || r.cells[1].textContent === ''));
  assert.equal(p.$('ss-goto').hidden, true, 'on the Colours tab the button that goes there is not shown');
  // the page does not change, and pressing the disabled button says why
  p.click(p.$('ss-apply'));
  await p.wait();
  assert.deepEqual(p.props(), onPage, 'the page keeps what it had');
  assert.match(p.text('ss-msg'), /Fix the failed contrast checks first\./);
  p.click(p.$('ss-save'));
  assert.equal(p.store.getItem('tauSkins'), null);
  // from another tab, "Show the checks" goes there
  p.tab('type');
  assert.equal(p.$('ss-goto').hidden, false);
  p.click(p.$('ss-goto'));
  assert.equal(p.$('ss-tab-colours').getAttribute('aria-selected'), 'true');
  assert.equal(p.d.activeElement, p.$('ss-tab-colours'));
  // Export warns that this file would be refused
  p.click(p.$('ss-export'));
  assert.match(p.text('ss-jx-out'), /would be refused when it is imported/);
  p.click(p.$('ss-jx-close'));
  // the fix
  p.type(p.$('ss-c-background-hex'), '#10161c');
  p.type(p.$('ss-c-panel-hex'), '#19212a');
  assert.equal(p.disabled('ss-apply'), false);
  assert.equal(p.disabled('ss-save'), false);
  assert.equal(p.$('ss-block').hidden, true);
  assert.equal(p.$('ss-apply').hasAttribute('aria-describedby'), false);
});

test('a hand-typed colour that is not a colour is flagged and not taken; one that fails its check is flagged on its own; clearing it restores Auto', () => {
  const p = page();
  p.openStudio();
  apply(p, 'dust-line');
  p.tab('colours');
  p.type(p.$('ss-c-accent-hex'), '#12');
  assert.equal(p.$('ss-c-accent-hex').getAttribute('aria-invalid'), 'true');
  assert.match(p.text('ss-c-accent-err'), /Not a colour yet/);
  assert.equal(p.$('ss-c-accent-pick').value, '#c9873f', 'the last good colour is still in use');
  p.type(p.$('ss-c-accent-hex'), 'c68b4a');
  assert.equal(p.$('ss-c-accent-hex').hasAttribute('aria-invalid'), false);
  p.$('ss-c-fine').open = true;
  p.type(p.$('ss-o-text'), 'nope');
  assert.equal(p.$('ss-o-text').getAttribute('aria-invalid'), 'true');
  assert.match(p.text('ss-o-text-err'), /Not a colour/);
  p.type(p.$('ss-o-text'), '#555555');
  assert.equal(p.$('ss-o-text').getAttribute('aria-invalid'), 'true');
  assert.match(p.text('ss-o-text-err'), /This colour fails its check \(\d+(\.\d+)?:1, needs 4\.5:1\)/);
  assert.equal(p.disabled('ss-apply'), true);
  p.type(p.$('ss-o-text'), '');
  assert.equal(p.$('ss-o-text').hasAttribute('aria-invalid'), false);
  assert.equal(p.text('ss-o-text-err'), '');
  assert.equal(p.disabled('ss-apply'), false);
  // the colour fields are off with the switch
  p.check(p.$('ss-c-custom'), false);
  assert.equal(p.$('ss-c-accent-hex').disabled, true);
  assert.equal(p.text('ss-gate-sum'), 'Custom colours are off, so the look’s own colours show and nothing needs checking.');
});

test('changes that are not applied are never thrown away without asking: Close, Escape, Reset and another Apply ask first, with focus on Keep editing', async () => {
  const p = page();
  p.openStudio();
  p.type(p.$('ss-name'), 'Edited');
  assert.equal(p.$('ss-ask').hidden, true);
  p.click(p.$('ss-close'));
  assert.equal(p.$('ss-ask').hidden, false);
  assert.match(p.text('ss-ask-msg'), /You have changes that are not applied or saved\. Closing the studio throws them away\./);
  assert.equal(p.d.activeElement, p.$('ss-ask-keep'));
  assert.equal(p.$('ss-dialog').hasAttribute('open'), true, 'still open');
  // Escape means Keep editing, and focus goes back to the Close button
  p.key(p.$('ss-dialog'), 'Escape');
  assert.equal(p.$('ss-ask').hidden, true);
  assert.equal(p.$('ss-name').value, 'Edited');
  // Reset asks too
  p.click(p.$('ss-reset'));
  assert.match(p.text('ss-ask-msg'), /Resetting throws them away/);
  p.click(p.$('ss-ask-keep'));
  assert.equal(p.d.activeElement, p.$('ss-reset'));
  // another skin's Apply asks
  p.click(p.q('[data-apply="salt-flat"]'));
  assert.match(p.text('ss-ask-msg'), /Applying "Salt Flat" throws them away\./);
  assert.equal(p.$('ss-ask-go').textContent, 'Apply Salt Flat anyway');
  p.click(p.$('ss-ask-keep'));
  assert.deepEqual(p.props(), {});
  // Discard puts the draft back to what is on the page and closes
  p.click(p.$('ss-close'));
  p.click(p.$('ss-ask-go'));
  await p.wait();
  assert.equal(p.$('ss-dialog').hasAttribute('open'), false);
  p.openStudio();
  assert.equal(p.$('ss-name').value, 'Tau standard');
  assert.equal(p.$('ss-ask').hidden, true);
  // Apply anyway applies
  p.type(p.$('ss-name'), 'Edited again');
  p.click(p.q('[data-apply="dust-line"]'));
  p.click(p.$('ss-ask-go'));
  assert.equal(p.q('[data-id="dust-line"]').getAttribute('data-applied'), 'true');
  assert.equal(p.$('ss-name').value, 'Dust Line');
});

test('a built-in skin that has been changed and applied is an unsaved variant, not the Applied preset', async () => {
  const p = page();
  p.openStudio();
  apply(p, 'dust-line');
  p.tab('type');
  p.change(p.$('ss-s-shadow'), 'flat');
  p.click(p.$('ss-apply'));
  await p.wait();
  assert.equal(p.q('[data-id="dust-line"]').getAttribute('data-applied'), 'false');
  assert.match(p.text('ss-applied'), /On the page: Dust Line \(not saved\)\. Nothing to apply\./);
  assert.equal(p.props()['--e-2'], 'none');
  assert.equal(JSON.parse(p.store.getItem('tauSkin')).id, null);
  // the variant can be Reset only after a question (it is not saved anywhere)
  p.click(p.$('ss-reset'));
  assert.match(p.text('ss-ask-msg'), /not saved as a profile\. Resetting removes it\./);
  p.click(p.$('ss-ask-keep'));
  assert.equal(p.props()['--e-2'], 'none');
});

test('Duplicate makes a new unsaved draft named "X (copy)" and moves focus to the name', () => {
  const p = page();
  p.openStudio();
  apply(p, 'copper-ledger');
  p.click(p.$('ss-dup'));
  assert.equal(p.$('ss-name').value, 'Copper Ledger (copy)');
  assert.equal(p.d.activeElement, p.$('ss-name'));
  assert.equal(p.disabled('ss-save'), false);
  assert.equal(p.disabled('ss-apply'), false);
  p.click(p.$('ss-save'));
  assert.equal(JSON.parse(p.store.getItem('tauSkins')).profiles[0].skin.name, 'Copper Ledger (copy)');
  // a name that would pass 40 characters is cut
  apply(p, 'copper-ledger');
  p.type(p.$('ss-name'), 'x'.repeat(40));
  p.click(p.$('ss-ask-go'));
  p.click(p.$('ss-dup'));
  assert.equal(p.$('ss-name').value.length, 40);
});

test('Export JSON shows the skin file, reads back, and closes with Escape to the button that opened it; the next Escape asks about the dialog', () => {
  const p = page();
  p.openStudio();
  apply(p, 'lantern-hall');
  p.click(p.$('ss-export'));
  assert.equal(p.$('ss-jx').hidden, false);
  assert.equal(p.$('ss-export').getAttribute('aria-expanded'), 'true');
  const t = p.$('ss-jx-text').value;
  assert.equal(t, p.T.exportText(p.T.PRESETS[4].skin));
  assert.equal(p.$('ss-jx-text').readOnly, true);
  assert.equal(JSON.parse(t).format, 'tau-skin');
  assert.equal('id' in JSON.parse(t), false, 'the file carries no local id');
  assert.equal(p.T.validate(t).ok, true);
  assert.match(p.text('ss-jx-help'), /Profiles are kept in this browser only, so this is also how you keep a copy\./);
  assert.equal(p.$('ss-jx-run').hidden, true);
  p.key(p.$('ss-jx-text'), 'Escape');
  assert.equal(p.$('ss-jx').hidden, true);
  assert.equal(p.d.activeElement, p.$('ss-export'));
  // the button toggles
  p.click(p.$('ss-export')); p.click(p.$('ss-export'));
  assert.equal(p.$('ss-jx').hidden, true);
});

test('Import JSON: a bad file is listed (the first eight, then how many more) and changes nothing; a good file becomes a draft and applies nothing; an oversize or markup-laden paste stays text', async () => {
  const p = page();
  p.openStudio();
  p.click(p.$('ss-import'));
  assert.equal(p.$('ss-jx-run').hidden, false);
  assert.equal(p.$('ss-jx-text').value, '');
  const bad = JSON.stringify({ format: 'tau-skin', version: 1, name: 'Bright ' + LT + 'b' + GT + 'Idea' + LT + '/b' + GT, author: 'A friend', colours: { custom: true, appearance: 'dark', background: 'red', panel: '#19212a', accent: '#d2a84c', secondary: '#c9d3dd', overrides: { text: '#555555' }, glow: '#ff0000' }, type: { bodyFont: 'comic', textScale: 0.8, headingTracking: 0.5, headingUppercase: 'yes' }, shape: { radius: 40, density: 'standard', shadow: 'standard', backgroundImage: 'https://example.invalid/x.png' }, shell: { position: 'sidebar-left' } });
  p.type(p.$('ss-jx-text'), bad);
  p.click(p.$('ss-jx-run'));
  const out = p.$('ss-jx-out');
  assert.match(out.querySelector('b').textContent, /^Not imported\. \d+ problems found:$/);
  assert.equal(out.querySelectorAll('li').length, 9, 'eight problems and the line that counts the rest');
  assert.match(out.querySelectorAll('li')[8].textContent, /^and \d+ more\.$/);
  assert.equal(p.$('ss-jx-text').getAttribute('aria-invalid'), 'true');
  assert.deepEqual(p.props(), {});
  assert.equal(p.store.getItem('tauSkin'), null);
  assert.equal(p.$('ss-name').value, 'Tau standard', 'the draft is untouched');
  assert.equal(p.qa('#ss-dialog b, #ss-dialog i, #ss-dialog img').filter((e) => e.closest('#ss-jx-out') && e.tagName !== 'B').length, 0, 'the markup in the name was never made into markup');
  assert.equal(p.qa('#ss-jx-out *').some((e) => e.tagName === 'B' && /Idea/.test(e.textContent)), false);
  // a good file
  p.type(p.$('ss-jx-text'), JSON.stringify(GOOD()));
  p.click(p.$('ss-jx-run'));
  assert.match(p.text('ss-jx-out'), /"Harbour Dusk" was read without problems and is a draft now\. Nothing is applied or saved yet/);
  assert.equal(p.$('ss-name').value, 'Harbour Dusk');
  assert.equal(p.$('ss-author').value, 'A friend');
  assert.deepEqual(p.props(), {}, 'nothing was applied');
  assert.equal(p.store.getItem('tauSkins'), null, 'nothing was saved');
  assert.match(p.text('ss-applied'), /You have changes that are not applied yet\./);
  assert.equal(p.$('ss-c-accent-hex').value, '#d2a84c');
  assert.equal(p.$('ss-pv-c').style.getPropertyValue('--c-blue'), '#d2a84c', 'the preview shows it');
  p.click(p.$('ss-jx-see'));
  assert.equal(p.$('ss-tab-colours').getAttribute('aria-selected'), 'true');
  p.click(p.$('ss-apply'));
  assert.equal(p.props()['--c-blue'], '#d2a84c');
  // oversize and an empty box
  p.click(p.$('ss-import'));
  p.type(p.$('ss-jx-text'), ' '.repeat(17000) + '{}');
  p.click(p.$('ss-jx-run'));
  assert.match(p.text('ss-jx-out'), /limit is 16 KB/);
  p.type(p.$('ss-jx-text'), '');
  p.click(p.$('ss-jx-run'));
  assert.match(p.text('ss-jx-out'), /The box is empty/);
  p.type(p.$('ss-jx-text'), '{"__proto__":{"polluted":1}}');
  p.click(p.$('ss-jx-run'));
  assert.match(p.text('ss-jx-out'), /not allowed/);
  assert.equal(p.w.eval('({}).polluted'), undefined);
  // the problems list never grows an element from the text of the file
  p.type(p.$('ss-jx-text'), JSON.stringify({ ...GOOD(), ['x' + LT + 'img src=x onerror=1' + GT]: 1 }));
  p.click(p.$('ss-jx-run'));
  assert.equal(p.qa('#ss-jx-out img, #ss-jx-out [onerror]').length, 0);
  assert.match(p.text('ss-jx-out'), /Unknown key/);
});

test('the heading font list shows Dune Rise first, described as the editor heading font, and picking it reaches the preview', () => {
  const p = page();
  p.openStudio();
  const opts = [...p.$('ss-t-head').options].map((o) => [o.value, o.textContent]);
  assert.deepEqual(opts[0], ['dune-rise', "Dune Rise, the editor's heading font"]);
  assert.equal(opts.length, 2);
  p.change(p.$('ss-t-head'), 'body');
  p.change(p.$('ss-t-head'), 'dune-rise');
  assert.match(p.$('ss-pv-t').style.getPropertyValue('--t-heading'), /^"Dune Rise"/);
});

test('Type and shapes: the text size starts at 100 and never goes below it, the preview follows each control, the page changes only on Apply, and the preview never inherits the skin on the page', () => {
  const p = page();
  p.openStudio();
  apply(p, 'night-watch');
  p.tab('type');
  const scale = p.$('ss-t-scale');
  assert.equal(scale.min, '100');
  assert.equal(scale.max, '125');
  assert.equal(scale.step, '5');
  const pv = p.$('ss-pv-t');
  const pageBefore = p.props();
  p.type(scale, '125');
  assert.equal(p.text('ss-t-scale-o'), '125%');
  assert.equal(pv.style.getPropertyValue('--t-md'), '16.3px');
  assert.deepEqual(p.props(), pageBefore, 'the page behind is not touched until Apply');
  p.type(p.$('ss-t-track'), '20');
  assert.equal(pv.style.getPropertyValue('--t-track-heading'), '0.2em');
  p.type(p.$('ss-s-radius'), '12');
  assert.equal(pv.style.getPropertyValue('--r-3'), '12px');
  p.click(p.q('input[name="ss-s-den"][value="roomy"]'));
  assert.equal(pv.style.getPropertyValue('--hit'), '38px');
  p.change(p.$('ss-t-body'), 'mono');
  assert.match(pv.style.getPropertyValue('--t-body'), /Consolas/);
  p.change(p.$('ss-t-head'), 'body');
  assert.match(pv.style.getPropertyValue('--t-heading'), /Consolas/);
  p.change(p.$('ss-s-shadow'), 'deep');
  assert.match(pv.style.getPropertyValue('--e-3'), /0 24px 60px/);
  p.check(p.$('ss-t-upper'), false);
  assert.equal(pv.getAttribute('data-skin-caps'), null);
  p.check(p.$('ss-t-upper'), true);
  assert.equal(pv.getAttribute('data-skin-caps'), 'on');
  p.click(p.$('ss-apply'));
  assert.equal(p.props()['--t-md'], '16.3px');
  assert.equal(p.props()['--r-3'], '12px');
  // a preview of a skin without colours of its own shows the standard colours, not the night-watch ones on the page
  p.check(p.$('ss-c-custom'), false);
  assert.equal(pv.style.getPropertyValue('--c-panel'), '#282726');
  assert.equal(pv.style.getPropertyValue('color-scheme'), 'dark');
  assert.equal(p.props()['--c-panel'], '#161d26', 'and the page keeps its skin until Apply');
});

test('the tabs: arrow keys, Home and End move and select, the active tab is the only one in the tab order, and a later slice is reachable and marked', () => {
  const p = page();
  p.openStudio();
  const tabs = p.qa('#ss-dialog [role="tab"]');
  p.tab('presets');
  p.key(tabs[0], 'ArrowRight');
  assert.equal(p.$('ss-tab-colours').getAttribute('aria-selected'), 'true');
  assert.equal(p.d.activeElement, p.$('ss-tab-colours'));
  assert.equal(p.$('ss-pan-colours').hidden, false);
  assert.equal(p.$('ss-pan-presets').hidden, true);
  assert.deepEqual(tabs.map((t) => t.tabIndex), [-1, 0, -1, -1, -1, -1]);
  p.key(p.$('ss-tab-colours'), 'End');
  assert.equal(p.$('ss-tab-widgets').getAttribute('aria-selected'), 'true');
  assert.equal(p.qa('#ss-pan-widgets .ss-later-box').length, 1);
  p.key(p.$('ss-tab-widgets'), 'ArrowRight');
  assert.equal(p.$('ss-tab-presets').getAttribute('aria-selected'), 'true', 'wraps around');
  p.key(p.$('ss-tab-presets'), 'ArrowLeft');
  assert.equal(p.$('ss-tab-widgets').getAttribute('aria-selected'), 'true');
  p.key(p.$('ss-tab-widgets'), 'Home');
  assert.equal(p.$('ss-tab-presets').getAttribute('aria-selected'), 'true');
});

test('storage that is blocked: Apply and Save work for the page view and say so', async () => {
  const p = page({ blocked: true });
  p.openStudio();
  apply(p, 'night-watch');
  assert.equal(p.props()['--c-panel'], '#161d26');
  await p.wait();
  assert.match(p.text('ss-msg'), /for this page view only: this browser does not allow it to be kept/);
  p.type(p.$('ss-name'), 'My own');
  p.click(p.$('ss-save'));
  await p.wait();
  assert.match(p.text('ss-msg'), /Saved "My own" for this page view only/);
  assert.equal(p.qa('#ss-saved li').length, 1, 'the profile is listed for as long as the page is open');
  p.click(p.$('ss-close'));
  p.openStudio();
  assert.equal(p.qa('#ss-saved li').length, 1, 'and is still there when the studio is opened again');
  p.click(p.$('ss-reset'));
  p.click(p.$('ss-ask-go')); // the draft (the saved profile) is not what is on the page: Reset asks
  assert.deepEqual(p.props(), {});
});

test('a hostile stored skin and a hostile stored list: the studio opens on the standard look with an empty list', () => {
  const p = page({ store: { tauSkin: '{"id":"p1","skin":{"colours":{"background":"url(x)"}}}', tauSkins: '{"v":1,"profiles":[{"id":"p1","skin":{"name":"' + LT + 'x' + GT + '"}}]}' } });
  assert.deepEqual(p.props(), {});
  p.openStudio();
  assert.equal(p.q('[data-id="std"]').getAttribute('data-applied'), 'true');
  assert.equal(p.qa('#ss-saved li').length, 0);
  assert.equal(p.$('ss-saved-empty').hidden, false);
  assert.equal(p.$('ss-name').value, 'Tau standard');
});

test('another window that changed the list is noticed the next time the studio opens; a change of the theme re-draws the standard card and the line about the colours', async () => {
  const p = page();
  p.openStudio();
  assert.equal(p.qa('#ss-saved li').length, 0);
  p.click(p.$('ss-close'));
  p.store.setItem('tauSkins', MANY(2));
  p.w.dispatchEvent(new p.w.StorageEvent('storage', { key: 'tauSkins' }));
  p.openStudio();
  assert.equal(p.qa('#ss-saved li').length, 2);
  p.click(p.$('ss-close'));
  // the theme: the standard card's chips are the Dayside ones
  const chip = () => p.q('[data-id="std"] .ss-sw i').style.getPropertyValue('--ss-sw');
  p.openStudio();
  assert.equal(chip(), '#1c1b1a');
  p.w.TauLook.setTheme('light');
  assert.equal(chip(), '#e8e0d0');
  assert.equal(p.$('ss-name').value, 'Tau standard');
});

test('no style attribute is written as text and every colour the dialog puts on a swatch or a preview is a checked hex colour', () => {
  const p = page({ store: { tauSkins: MANY(3) } });
  p.openStudio();
  for (const i of p.qa('.ss-sw i')) assert.match(i.style.getPropertyValue('--ss-sw'), /^#[0-9a-f]{6}$/);
  for (const el of p.qa('#ss-dialog *')) {
    const props = [...el.style];
    for (const k of props) assert.ok(k === '--ss-sw' || /^--(c|k|r|s|t|e|hit|aura)-?/.test(k) || k === 'color-scheme', k);
  }
  const src = read('skin-studio.js');
  assert.ok(!/setAttribute\(\s*['"]style/.test(src));
  assert.ok(!/\.setAttribute\(k, v\)/.test(src) || /k === 'style'/.test(src), 'the builder refuses a style or handler attribute');
});

// ---- the review of PR 1484 ----
test('a saved profile that is changed and applied without Save is an unsaved variant, as a changed preset is: not Applied in the list, "(not saved)", Reset asks, and its id is not stored', async () => {
  const p = page();
  p.openStudio();
  apply(p, 'night-watch');
  p.type(p.$('ss-name'), 'Mine');
  p.click(p.$('ss-save'));
  assert.equal(JSON.parse(p.store.getItem('tauSkins')).profiles.length, 1);
  p.click(p.q('[data-load="p1"]'));
  assert.equal(JSON.parse(p.store.getItem('tauSkin')).id, 'p1');
  assert.equal(p.q('#ss-saved li').getAttribute('data-applied'), 'true');
  // change it and apply it without Save
  p.tab('colours');
  p.type(p.$('ss-c-accent-hex'), '#e0642a');
  p.click(p.$('ss-apply'));
  assert.equal(p.props()['--c-blue'], '#e0642a', 'it is on the page');
  assert.equal(JSON.parse(p.store.getItem('tauSkin')).id, null, 'but not under the id of the saved profile');
  assert.equal(p.T.active().id, null);
  assert.equal(p.q('#ss-saved li').getAttribute('data-applied'), 'false', 'the saved profile is not shown as Applied');
  assert.match(p.text('ss-applied'), /Mine \(not saved\)/);
  assert.equal(JSON.parse(p.store.getItem('tauSkins')).profiles[0].skin.colours.accent, '#3f8fb4', 'the saved profile stays as it was saved');
  // Reset asks, because the skin on the page is not kept anywhere
  p.click(p.$('ss-reset'));
  assert.equal(p.$('ss-ask').hidden, false);
  assert.match(p.text('ss-ask-msg'), /not saved as a profile/);
  p.click(p.$('ss-ask-keep'));
  assert.equal(p.props()['--c-blue'], '#e0642a');
  // a page reload shows the same: an unsaved variant
  const q = page({ store: { tauSkins: p.store.getItem('tauSkins'), tauSkin: p.store.getItem('tauSkin') } });
  q.openStudio();
  assert.match(q.text('ss-applied'), /Mine \(not saved\)/);
  assert.equal(q.q('#ss-saved li').getAttribute('data-applied'), 'false');
  // Save writes the change back to the profile it was opened from, as the line above says: no dead end, still one profile, and the skin on the page is that profile again
  assert.equal(p.$('ss-savewhy').hidden, true, 'no reason blocks Save');
  assert.equal(p.disabled('ss-save'), false);
  p.click(p.$('ss-save'));
  const kept = JSON.parse(p.store.getItem('tauSkins')).profiles;
  assert.equal(kept.length, 1);
  assert.equal(kept[0].id, 'p1');
  assert.equal(kept[0].skin.colours.accent, '#e0642a');
  assert.equal(JSON.parse(p.store.getItem('tauSkin')).id, 'p1');
  assert.equal(p.q('#ss-saved li').getAttribute('data-applied'), 'true');
  assert.doesNotMatch(p.text('ss-applied'), /not saved/);
});

test('a change of the theme while the studio holds an edited draft keeps the draft; an untouched standard draft still follows the theme', () => {
  const p = page();
  p.openStudio();
  p.type(p.$('ss-name'), 'Edited');
  assert.equal(p.disabled('ss-apply'), false);
  p.w.TauLook.setTheme('light');
  assert.equal(p.$('ss-name').value, 'Edited', 'the name the user typed is still there');
  assert.equal(p.$('ss-ask').hidden, true);
  assert.match(p.text('ss-applied'), /You have changes that are not applied yet\./, 'the state line says so');
  assert.equal(p.disabled('ss-apply'), false, 'and Apply is on, as the state line says');
  p.w.TauLook.setTheme('dark');
  assert.equal(p.$('ss-name').value, 'Edited');
  // an unedited standard draft follows the theme, as before
  const q = page();
  q.openStudio();
  q.w.TauLook.setTheme('light');
  assert.equal(q.$('ss-name').value, 'Tau standard');
  assert.equal(q.$('ss-c-background-hex').value, '#e8e0d0');
});

test('the list is read again before every Save, Duplicate and Delete, and when another window changes it; what another window kept is never written over, and the user is told', async () => {
  // another window kept five while the studio holds three: Save adds the sixth
  let p = page({ store: { tauSkins: MANY(3) } });
  p.openStudio();
  assert.equal(p.qa('#ss-saved li').length, 3);
  p.store.setItem('tauSkins', MANY(5));
  apply(p, 'dust-line');
  p.type(p.$('ss-name'), 'Mine');
  p.click(p.$('ss-save'));
  const ids = JSON.parse(p.store.getItem('tauSkins')).profiles.map((x) => x.id);
  assert.deepEqual(ids, ['p1', 'p2', 'p3', 'p4', 'p5', 'p6'], 'the five of the other window and the new one');
  await p.wait();
  assert.match(p.text('ss-msg'), /Saved "Mine" as a new profile\./);
  assert.match(p.text('ss-msg'), /changed in another window, so it was read again/);
  assert.equal(p.qa('#ss-saved li').length, 6);
  // another window filled the list: Save is refused, with the reason and the notice, and nothing is lost
  p = page({ store: { tauSkins: MANY(3) } });
  p.openStudio();
  p.store.setItem('tauSkins', MANY(12));
  apply(p, 'dust-line');
  p.type(p.$('ss-name'), 'Mine');
  p.click(p.$('ss-save'));
  assert.equal(JSON.parse(p.store.getItem('tauSkins')).profiles.length, 12, 'the twelve stay');
  await p.wait();
  assert.match(p.text('ss-msg'), /Not saved: Your list is full/);
  await p.wait();
  assert.match(p.text('ss-msg'), /changed in another window/);
  // Delete: another window kept five, the studio holds three; deleting p2 deletes only p2
  p = page({ store: { tauSkins: MANY(3) } });
  p.openStudio();
  p.store.setItem('tauSkins', MANY(5));
  p.click(p.q('[data-del="p2"]')); p.click(p.q('[data-del-yes="p2"]'));
  assert.deepEqual(JSON.parse(p.store.getItem('tauSkins')).profiles.map((x) => x.id), ['p1', 'p3', 'p4', 'p5']);
  await p.wait();
  assert.match(p.text('ss-msg'), /Deleted "Saved B"/);
  await p.wait();
  assert.match(p.text('ss-msg'), /changed in another window/);
  // Delete of a profile that another window already deleted says so and changes nothing else
  p = page({ store: { tauSkins: MANY(3) } });
  p.openStudio();
  p.click(p.q('[data-del="p2"]'));
  p.store.setItem('tauSkins', MANY(1));
  p.click(p.q('[data-del-yes="p2"]'));
  assert.deepEqual(JSON.parse(p.store.getItem('tauSkins')).profiles.map((x) => x.id), ['p1']);
  await p.wait();
  assert.match(p.text('ss-msg'), /not in the list any more/);
  // Duplicate reads the list again and says so
  p = page({ store: { tauSkins: MANY(1) } });
  p.openStudio();
  p.store.setItem('tauSkins', MANY(2));
  p.click(p.$('ss-dup'));
  assert.equal(p.qa('#ss-saved li').length, 2);
  await p.wait();
  assert.match(p.text('ss-msg'), /Duplicated as a new draft/);
  await p.wait();
  assert.match(p.text('ss-msg'), /changed in another window/);
});

test('with the studio open, a change of the list in another window shows at once (not only the next time it opens)', async () => {
  const p = page({ store: { tauSkins: MANY(2) } });
  p.openStudio();
  assert.equal(p.qa('#ss-saved li').length, 2);
  p.store.setItem('tauSkins', MANY(4));
  p.w.dispatchEvent(new p.w.StorageEvent('storage', { key: 'tauSkins' }));
  assert.equal(p.qa('#ss-saved li').length, 4);
  assert.match(p.text('ss-saved-count'), /^\(4 of 12\)$/);
  await p.wait();
  assert.match(p.text('ss-msg'), /changed in another window/);
  // a change of another key does not re-read or say anything
  p.store.setItem('tauSkins', MANY(1));
  p.w.dispatchEvent(new p.w.StorageEvent('storage', { key: 'somethingElse' }));
  assert.equal(p.qa('#ss-saved li').length, 4);
});

test('Escape inside the delete question closes only the question: the studio stays open, and focus goes back to Delete', () => {
  const p = page({ store: { tauSkins: MANY(2) } });
  p.openStudio();
  p.click(p.q('[data-del="p1"]'));
  assert.ok(p.q('.ss-confirm'));
  p.key(p.$('ss-dialog'), 'Escape');
  assert.equal(p.q('.ss-confirm'), null, 'the question is closed');
  assert.equal(p.$('ss-dialog').hasAttribute('open'), true, 'the studio is still open');
  assert.equal(p.d.activeElement, p.q('[data-del="p1"]'));
  assert.equal(p.qa('#ss-saved li').length, 2, 'nothing was deleted');
  // the cancel event of a real dialog is handled the same way
  p.click(p.q('[data-del="p2"]'));
  const ev = new p.w.Event('cancel', { cancelable: true });
  p.$('ss-dialog').dispatchEvent(ev);
  assert.equal(ev.defaultPrevented, true);
  assert.equal(p.q('.ss-confirm'), null);
  // the next Escape (nothing open, nothing changed) closes the studio
  p.key(p.$('ss-dialog'), 'Escape');
  assert.equal(p.$('ss-dialog').hasAttribute('open'), false);
});

test('a name is saved in its normal form, and a built-in look-alike is refused with its reason', async () => {
  const p = page();
  p.openStudio();
  apply(p, 'dust-line');
  p.type(p.$('ss-name'), 'Tau st' + String.fromCharCode(0x430) + 'ndard');
  assert.equal(p.disabled('ss-save'), true);
  assert.match(p.text('ss-savewhy'), /is a built-in skin\./);
  p.type(p.$('ss-name'), String.fromCharCode(0xff2d) + 'y ember');
  p.click(p.$('ss-save'));
  assert.equal(JSON.parse(p.store.getItem('tauSkins')).profiles[0].skin.name, 'My ember', 'the full-width letter is folded');
  assert.equal(p.$('ss-name').value, 'My ember');
});

// ---- the second review of PR 1484 ----
test('another window that deleted the profile this draft was opened from and saved new work cannot be written over (ids are not reused), and a profile changed there is not overwritten here', async () => {
  const p = page({ store: { tauSkins: MANY(2) } });
  p.openStudio();
  p.click(p.q('[data-load="p1"]'));
  // window B deletes p1 and saves new work, which gets the next id and not p1
  const rest = JSON.parse(p.store.getItem('tauSkins')).profiles.filter((x) => x.id !== 'p1');
  const idB = p.T.nextId(rest);
  assert.notEqual(idB, 'p1', 'an id that was used is not handed out again');
  assert.equal(p.T.saveProfiles(rest.concat([{ id: idB, skin: { ...GOOD(), name: 'B work' } }])).ok, true);
  // window A changes its draft and saves
  p.tab('type');
  p.type(p.$('ss-s-radius'), '9');
  p.click(p.$('ss-save'));
  await p.wait();
  const list = JSON.parse(p.store.getItem('tauSkins')).profiles;
  assert.equal(list.length, 3);
  assert.equal(list.find((x) => x.id === idB).skin.name, 'B work', 'the other window\'s work is intact');
  assert.equal(list.find((x) => x.id === idB).skin.shape.radius, 5);
  const mine = list.find((x) => x.skin.name === 'Saved A');
  assert.ok(mine && mine.id !== idB && mine.id !== 'p1' && mine.skin.shape.radius === 9, 'the draft was saved as a new profile');
  assert.match(p.text('ss-msg'), /deleted in another window, so this is saved as a new profile/);
  // a profile that another window changed (same id) is not written over either
  const q = page({ store: { tauSkins: MANY(2) } });
  q.openStudio();
  q.click(q.q('[data-load="p1"]'));
  const l = JSON.parse(q.store.getItem('tauSkins'));
  l.profiles[0].skin.colours.accent = '#e0642a';
  q.store.setItem('tauSkins', JSON.stringify(l));
  q.tab('type');
  q.type(q.$('ss-s-radius'), '9');
  q.click(q.$('ss-save'));
  await q.wait();
  assert.match(q.text('ss-msg'), /Not saved: "Saved A" was changed in another window after you opened it here/);
  const after = JSON.parse(q.store.getItem('tauSkins')).profiles;
  assert.equal(after[0].skin.colours.accent, '#e0642a', 'the other window\'s change stays');
  assert.equal(after[0].skin.shape.radius, 5);
  assert.equal(after.length, 2);
  // Duplicate keeps the user's version: it saves under a new name
  q.click(q.$('ss-dup'));
  q.type(q.$('ss-name'), 'Mine on top');
  q.click(q.$('ss-save'));
  const final = JSON.parse(q.store.getItem('tauSkins')).profiles;
  assert.equal(final.length, 3);
  assert.equal(final.find((x) => x.skin.name === 'Mine on top').skin.shape.radius, 9);
  assert.equal(final[0].skin.colours.accent, '#e0642a');
});

test('after a theme switch the studio starts from the standard look that shows; ticking Use custom colours and applying shows the colours in that theme', () => {
  const p = page();
  p.w.TauLook.setTheme('light');
  p.openStudio();
  p.tab('colours');
  assert.equal(p.$('ss-c-background-hex').value, '#e8e0d0');
  assert.equal(p.q('input[name="ss-c-app"]:checked').value, 'light');
  const q = page({ light: true });
  q.w.TauLook.setTheme('dark');
  q.openStudio();
  q.tab('colours');
  assert.equal(q.$('ss-c-background-hex').value, '#1c1b1a');
  q.check(q.$('ss-c-custom'), true);
  assert.match(q.text('ss-gate-sum'), /^All 14 checks pass\./, 'the stock colours pass every check');
  q.click(q.$('ss-apply'));
  assert.equal(q.T.shows(), true, 'the colours show in Dark');
  assert.equal(q.props()['--c-ground'], '#1c1b1a');
});

test('colours that were moved for contrast are listed on the Colours tab, and applying them says so', async () => {
  const p = page();
  p.openStudio();
  apply(p, 'dust-line');
  p.tab('colours');
  p.type(p.$('ss-c-accent-hex'), '#2a5cab');
  assert.ok(p.qa('#ss-gate-notes li').some((li) => /as a switch moved from #2a5cab to #[0-9a-f]{6} for contrast/.test(li.textContent)));
  assert.equal(p.disabled('ss-apply'), false, 'a moved accent is not a refusal');
  p.click(p.$('ss-apply'));
  await p.wait();
  assert.match(p.text('ss-msg'), /The accent was moved from #2a5cab to #[0-9a-f]{6}/);
});

test('Duplicate of a name of the full length gives a different name that fits, and never cuts a pair of code units', () => {
  const p = page();
  p.openStudio();
  const astral = String.fromCodePoint(0x10400); // a letter outside the basic plane: two code units
  const whole = (s) => [...s].every((ch) => ch.length === 2 || ch.codePointAt(0) < 0xd800 || ch.codePointAt(0) > 0xdfff);
  for (const name of ['a'.repeat(32) + astral + 'b'.repeat(6), 'a'.repeat(40), 'c'.repeat(33) + ' (copy)', 'Short name']) {
    p.type(p.$('ss-name'), name);
    p.click(p.$('ss-dup'));
    const dup = p.$('ss-name').value;
    assert.notEqual(dup, name, name);
    assert.ok(dup.length <= 40, dup);
    assert.ok(whole(dup), 'no half of a pair: ' + dup);
    assert.match(dup, /\(copy( 2)?\)$/);
  }
  assert.equal(p.$('ss-name').value, 'Short name (copy)');
});

// ---- the delta review of PR 1484 ----
const ONE = () => JSON.parse(MANY(1)).profiles[0].skin; // the skin of the saved profile p1 "Saved A"

test('the profile a draft was opened from is the one the page had, not the one the list holds now: a change another window made to it meanwhile is not written over', async () => {
  const p = page({ store: { tauSkins: MANY(1), tauSkin: JSON.stringify({ id: 'p1', skin: ONE() }) } });
  assert.equal(p.T.active().id, 'p1');
  // window B saves p1 with another accent while the studio has never been opened here
  const b = JSON.parse(p.store.getItem('tauSkins'));
  b.profiles[0].skin.colours.accent = '#55aaff';
  p.store.setItem('tauSkins', JSON.stringify(b));
  p.openStudio();
  p.type(p.$('ss-author'), 'Someone');
  p.click(p.$('ss-save'));
  await p.wait();
  assert.match(p.text('ss-msg'), /Not saved: "Saved A" was changed in another window after you opened it here/);
  const kept = JSON.parse(p.store.getItem('tauSkins')).profiles[0];
  assert.equal(kept.skin.colours.accent, '#55aaff', 'the other window\'s accent stays');
  assert.equal(kept.skin.author, 'A friend');
});

test('a changed profile that was applied without Save can still be saved back to its profile after the studio is closed, and after a reload', async () => {
  const p = page({ store: { tauSkins: MANY(1) } });
  p.openStudio();
  p.click(p.q('[data-load="p1"]'));
  p.tab('colours');
  p.type(p.$('ss-c-accent-hex'), '#e0642a');
  p.click(p.$('ss-apply'));
  assert.equal(JSON.parse(p.store.getItem('tauSkin')).id, null);
  assert.equal(JSON.parse(p.store.getItem('tauSkin')).from.id, 'p1', 'the origin is kept with the skin on the page');
  p.click(p.$('ss-close'));
  assert.equal(p.$('ss-dialog').hasAttribute('open'), false);
  // the same page, opened again
  p.openStudio();
  assert.match(p.text('ss-applied'), /Saved A \(not saved\)/);
  assert.equal(p.disabled('ss-save'), false, 'no dead end');
  assert.equal(p.$('ss-savewhy').hidden, true);
  p.click(p.$('ss-close'));
  // a reload
  const q = page({ store: { tauSkins: p.store.getItem('tauSkins'), tauSkin: p.store.getItem('tauSkin') } });
  q.openStudio();
  assert.match(q.text('ss-applied'), /Saved A \(not saved\)/);
  assert.equal(q.disabled('ss-save'), false);
  q.click(q.$('ss-save'));
  await q.wait();
  const list = JSON.parse(q.store.getItem('tauSkins')).profiles;
  assert.equal(list.length, 1);
  assert.equal(list[0].id, 'p1');
  assert.equal(list[0].skin.colours.accent, '#e0642a');
  assert.equal(JSON.parse(q.store.getItem('tauSkin')).id, 'p1');
  assert.doesNotMatch(q.text('ss-applied'), /not saved/);
  // and the check for another window's change still holds after the reload
  const r = page({ store: { tauSkins: MANY(1) } });
  r.openStudio();
  r.click(r.q('[data-load="p1"]'));
  r.tab('colours');
  r.type(r.$('ss-c-accent-hex'), '#e0642a');
  r.click(r.$('ss-apply'));
  const b = JSON.parse(r.store.getItem('tauSkins'));
  b.profiles[0].skin.colours.accent = '#55aaff';
  const reloaded = page({ store: { tauSkins: JSON.stringify(b), tauSkin: r.store.getItem('tauSkin') } });
  reloaded.openStudio();
  reloaded.click(reloaded.$('ss-save'));
  await reloaded.wait();
  assert.match(reloaded.text('ss-msg'), /was changed in another window after you opened it here/);
  assert.equal(JSON.parse(reloaded.store.getItem('tauSkins')).profiles[0].skin.colours.accent, '#55aaff');
});

test('applying a skin says nothing about moved colours that belong to the skin before it, nor for the usual lift of the accent as text; a move of the accent as a fill is said', async () => {
  const p = page();
  p.openStudio();
  apply(p, 'dust-line');
  await p.wait();
  assert.equal(p.text('ss-msg'), 'Dust Line is on the page. To change it, use the Colours or Type and shapes tab, then Save profile under your own name.');
  apply(p, 'lantern-hall');
  await p.wait();
  assert.match(p.text('ss-msg'), /^Lantern Hall is on the page\./);
  assert.doesNotMatch(p.text('ss-msg'), /moved/);
  apply(p, 'dust-line');
  await p.wait();
  assert.doesNotMatch(p.text('ss-msg'), /moved/, 'the lift of the accent text that every preset gets is not news');
  p.tab('colours');
  p.type(p.$('ss-c-accent-hex'), '#2a5cab');
  p.click(p.$('ss-apply'));
  await p.wait();
  assert.match(p.text('ss-msg'), /The accent was moved from #2a5cab to #[0-9a-f]{6} where it fills a button or a switch, for contrast/);
});

test('a change of the theme with an untouched standard draft gives the standard look of the new theme, even when another window has put a saved profile on the page', () => {
  const p = page({ store: { tauSkins: MANY(1) } });
  p.openStudio();
  p.store.setItem('tauSkin', JSON.stringify({ id: 'p1', skin: ONE() }));
  p.w.dispatchEvent(new p.w.StorageEvent('storage', { key: 'tauSkin' }));
  assert.equal(p.T.active().id, 'p1', 'another window applied the profile');
  p.w.TauLook.setTheme('light');
  assert.equal(p.$('ss-name').value, 'Tau standard', 'the draft is the standard look, not the profile on the page');
  p.tab('colours');
  assert.equal(p.$('ss-c-background-hex').value, '#e8e0d0');
  assert.equal(p.T.active().id, 'p1', 'and the profile on the page was not touched');
});

test('saving a renamed copy over the profile it was opened from says which profile it replaced', async () => {
  const p = page({ store: { tauSkins: MANY(2) } });
  p.openStudio();
  p.click(p.q('[data-load="p1"]'));
  p.type(p.$('ss-name'), 'Gamma');
  p.click(p.$('ss-save'));
  await p.wait();
  assert.match(p.text('ss-msg'), /^Saved "Gamma", replacing "Saved A"\./);
  assert.deepEqual(JSON.parse(p.store.getItem('tauSkins')).profiles.map((x) => x.skin.name), ['Gamma', 'Saved B']);
  p.type(p.$('ss-author'), 'Me');
  p.click(p.$('ss-save'));
  await p.wait();
  assert.match(p.text('ss-msg'), /^Saved "Gamma"\./, 'saving under the same name says no more');
});
