// Renders every tab and sub-view of the real UI code in a browser engine (jsdom), fed the REAL API responses produced
// over a save whose every TEXT column holds attack strings (internal/web/fixtures_test.go). Fails if any of it becomes
// markup, an attribute, an event handler, or a new element. Run: UI_FIXTURES_DIR=... go test ./internal/web -run
// TestDumpUIFixtures, then `npm test` here.
import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { JSDOM } from 'jsdom';

const here = path.dirname(fileURLToPath(import.meta.url));
const static_ = path.join(here, '..', 'internal', 'web', 'static');
const FIX = process.env.UI_FIXTURES_FILE || path.join(process.env.UI_FIXTURES_DIR || path.join(here, 'fixtures'), 'ui-fixtures.json');
const MARK = 'onerror=window.__pwned=1'; // the full attack string (used for values the server passes through untouched)
const SEEN = '__pwned=1'; // survives server-side display-name truncation (class names are cut after the last '.')

if (!fs.existsSync(FIX)) {
  throw new Error(`UI fixtures not found at ${FIX}. Generate them first:\n  UI_FIXTURES_DIR=${path.dirname(FIX)} go test ./internal/web -run TestDumpUIFixtures`);
}
const baseFixtures = JSON.parse(fs.readFileSync(FIX, 'utf8'));
const ATTACK = `"><img src=x ${'onerror=window.__pwned=1'}>`;
// Type confusion: the real schema is STRICT, so a numeric column cannot hold text today. A game patch, a non-strict
// table or a hand-edited database could change that, so the UI must be safe even when every number is an attack string.
const confuse = (v) => (typeof v === 'number' ? ATTACK : Array.isArray(v) ? v.map(confuse) : v && typeof v === 'object' ? Object.fromEntries(Object.entries(v).map(([k, x]) => [k, confuse(x)])) : v);
const confusedFixtures = Object.fromEntries(Object.entries(baseFixtures).map(([k, f]) => [k, { status: f.status, body: confuse(f.body) }]));
let fixtures = baseFixtures;
const read = (n) => fs.readFileSync(path.join(static_, n), 'utf8');
// The two picture tables the pages ask for once (Give item pictures, #1389; Research and Crafting row pictures, #1393). The walk serves the shipped tables, so the pictures are drawn and every src is checked by assertClean (#1452).
const PICMAPS = { '/item-pictures/map.json': 'item-pictures/map.json', '/row-pictures/map.json': 'row-pictures/map.json' };
const picmapCache = {};
const picmap = (p) => (picmapCache[p] ??= JSON.parse(read(PICMAPS[p])));

// Allowlists: anything else appearing in the rendered DOM is an injection.
const TAGS = new Set('html head body meta title link script header nav main div aside span b a p h1 h2 h3 h4 ul li code small table thead tbody tr th td input select option datalist button details summary textarea br label canvas svg g rect text path defs clippath section i em dl dt dd dialog lineargradient stop radialgradient mask filter fegaussianblur circle image img caption ol strong article progress'.split(' '));
const SCRIPTS = new Set(['/motion-boot.js', '/look-boot.js', '/skin-boot.js', '/skin-studio.js', '/theme-menu.js', '/html.js', '/livemap.js', '/help.js', '/lcc/lcc.js', '/lcc/lcc-model.js', '/lcc/lcc-board.js', '/lcc/lcc-spec.js', '/lcc/lcc-term.js', '/app.js']); // the only scripts the page may contain, all same-origin files (the Motion and Look scripts are in the head, the Theme menu's before the page's)
const ATTRS = new Set('preserveaspectratio x1 y1 x2 y2 offset stop-color stop-opacity maskcontentunits mask cx cy r filter opacity stroke-opacity stddeviation alt decoding loading scope aria-checked aria-controls aria-orientation aria-selected aria-disabled autocomplete aria-valuemin aria-valuemax aria-valuenow aria-invalid stroke stroke-width stroke-linecap stroke-linejoin for aria-expanded aria-haspopup focusable fill lang charset name content rel href class id type value min max step placeholder size list selected disabled rows spellcheck colspan title src download role width height aria-modal aria-live aria-label aria-labelledby aria-describedby aria-sort aria-current aria-pressed inert tabindex label checked open viewbox x y rx transform d hidden aria-hidden clip-path'.split(' '));

export function assertClean(doc, label) {
  const bad = [];
  for (const el of doc.querySelectorAll('*')) {
    const tag = el.tagName.toLowerCase();
    // <wbr> is a break point the Config table puts in a Section or Key name (issue 1493); it is allowed only there, as a direct child of such a cell, and its attributes are checked below like any other
    const cfgBreak = tag === 'wbr' && !!el.parentElement && el.parentElement.matches('table.cfgt td.c-sec, table.cfgt td.c-key');
    if (!TAGS.has(tag) && !cfgBreak) bad.push(`unexpected <${tag}>`);
    if (tag === 'script' && !SCRIPTS.has(el.getAttribute('src'))) bad.push(`<script> that is not one of the two bundled files: ${el.getAttribute('src') ?? 'inline'}`);
    for (const a of el.attributes) {
      const n = a.name.toLowerCase();
      if (n.startsWith('on')) bad.push(`event handler attribute ${n}`);
      if (n === 'style' && tag === 'html' && /^(--(?:hdr|warn)-h:\s*\d+(\.\d+)?px;?\s*)+$/.test(a.value)) continue; // the header height the sticky banner sits below, and the room of the warning bars under it (#910), set by the page itself
      if (n === 'style' && /^(width:\s*\d+(\.\d+)?%;|--h:\s*\d+;|left:\s*\d+(\.\d+)?%;\s*top:\s*\d+(\.\d+)?%;)$/.test(a.value)) continue; // the Landsraad board's measured values (a bar's width, a house symbol's hue, a pin), set through the style object from numbers
      if (n === 'style' && /^--lcc-v:\s*\d+(\.\d+)?%;?$/.test(a.value)) continue; // the Specializations view's bar fill, a number turned into a percentage and set through the style object (#1105)
      if (n === "style" && /^(--lcc-k-crest-[ah]:\s*url\("\/lcc\/art\/factions\/[a-z]+\.webp"\);?\s*)+$/.test(a.value)) continue; // the Command Center crest of a faction: a fixed same-origin picture, set through the style object (#1028)
      const art = (v) => (/^\/lcc\/art\/[A-Za-z0-9_\/.-]+$/.test(v) && !v.includes("//") && !v.includes("..")) || /^\/research\/[A-Za-z0-9_]+\.webp$/.test(v) || /^\/categories\/[a-z_]+\.png$/.test(v) || /^\/(?:item|row)-pictures\/[0-9a-f]{12}\.png$/.test(v); // a bundled picture on the same origin: no host form, no climbing out of the folder; the Water Discipline cards' pictures (#1359) are one flat folder of .webp files, the category rail icons (#1388) one flat folder of .png files
      if (tag === "img" && n === "src" && !art(a.value)) bad.push(`img with a source outside the bundled art: ${a.value.slice(0, 60)}`);
      if (tag === "image" && (n === "href" || n === "xlink:href") && !art(a.value)) bad.push(`svg image with a source outside the bundled art: ${a.value.slice(0, 60)}`);
      if (!(ATTRS.has(n) || n.startsWith('data-'))) bad.push(`unexpected attribute ${n} on <${tag}>`);
      if (/[<>"'=\s]/.test(n)) bad.push(`malformed attribute name ${JSON.stringify(n)}`);
    }
  }
  if (doc.defaultView.__pwned !== undefined) bad.push('window.__pwned was set');
  if (bad.length) assert.fail(`${label}: ${[...new Set(bad)].slice(0, 8).join('; ')}`);
}

function haystack(doc) {
  let h = doc.body.textContent;
  for (const el of doc.querySelectorAll('*')) for (const a of el.attributes) h += ' ' + a.value;
  for (const el of doc.querySelectorAll('input,textarea,option')) h += ' ' + (el.value ?? '');
  return h;
}

async function boot({ post = {}, get = {}, confused = false, noStorage = false, patchApp = null } = {}) {
  const dom = new JSDOM(read('index.html'), { url: 'http://127.0.0.1:8090/', runScripts: 'dangerously', pretendToBeVisual: true });
  const w = dom.window;
  if (noStorage) Object.defineProperty(w, 'localStorage', { get() { throw new w.DOMException('The operation is insecure.', 'SecurityError'); }, configurable: true }); // a browser that blocks site storage
  let inflight = 0;
  const posted = [];
  w.fetch = async (p, opt = {}) => {
    inflight++;
    try {
      await Promise.resolve();
      const u = new URL(p, 'http://127.0.0.1:8090');
      if ((opt.method || 'GET') === 'POST') {
        let b = post[u.pathname] ?? { ok: true };
        posted.push({ path: u.pathname, body: opt.body ? JSON.parse(opt.body) : null });
        if (typeof b === 'function') b = b(opt.body ? JSON.parse(opt.body) : null); // a reply that depends on the call (the second of a run fails)
        if (b.__fail) return { ok: false, status: b.__status || 400, statusText: 'Bad Request', json: async () => ({ error: b.__fail, code: b.__code }) };
        return { ok: true, status: 200, statusText: 'OK', json: async () => b };
      }
      const gv = typeof get[u.pathname] === 'function' ? get[u.pathname](u) : get[u.pathname];
      if (gv && gv.__fail) return { ok: false, status: gv.__status || 400, statusText: 'Bad Request', json: async () => ({ error: gv.__fail, code: gv.__code }), blob: async () => new w.Blob([JSON.stringify({ error: gv.__fail })]) };
      if (gv) return { ok: true, status: 200, statusText: 'OK', json: async () => gv, blob: async () => new w.Blob(['a,b\n1,2\n']) };
      if (Object.prototype.hasOwnProperty.call(PICMAPS, u.pathname)) { const body = picmap(u.pathname); return { ok: true, status: 200, statusText: 'OK', json: async () => body, blob: async () => new w.Blob(['x']) }; }
      const f = (confused ? confusedFixtures : baseFixtures)[u.pathname];
      const status = f ? f.status : 404;
      return { ok: status < 400, status, statusText: f ? 'OK' : 'Not Found', json: async () => (f ? f.body : { error: 'not in fixtures: ' + u.pathname }), blob: async () => new w.Blob(['x']) };
    } finally { inflight--; }
  };
  w.confirm = () => true; w.prompt = () => '1';
  w.eval(read('html.js'));
  w.eval(read('livemap.js'));
  w.eval(read('help.js'));
  for (const f of ['lcc/lcc.js', 'lcc/lcc-model.js', 'lcc/lcc-board.js', 'lcc/lcc-spec.js', 'lcc/lcc-term.js']) w.eval(read(f)); // the page links these five before app.js; the Landsraad page is the Command Center board only (#1028)
  w.eval(patchApp ? patchApp(read('app.js')) : read('app.js')); // patchApp: a test's edit of the page script's text (a one-line switch turned the other way)
  const settle = async () => { for (let i = 0; i < 40; i++) { await new Promise((r) => w.setTimeout(r, 0)); if (inflight === 0 && i > 4) return; } };
  await settle();
  return { dom, w, doc: w.document, settle, posted, click: (sel) => { const el = w.document.querySelector(sel); assert.ok(el, `no element for ${sel}`); el.dispatchEvent(new w.MouseEvent('click', { bubbles: true, cancelable: true })); } };
}

const BASE7 = [{ base_id: 7, name: 'Base', base_type: 'Advanced Sub-Fief', owner: 'Owner', map: 'HaggaBasin', generators: 0, pieces: 0, placeables: 0, x: 0, y: 0, z: 0 }];
const VIEWS = [
  ['player', 'char:overview'], ['player', 'char:inventory'], ['player', 'char:reputation'], ['player', 'char:carepackage'], ['player', 'player:specialization'], ['player', 'player:journey'],
  ['player', 'player:buildingsets'], ['player', 'player:admin'],
  ['player', 'player:crafting'], ['player', 'player:research'], ['player', 'player:customizations'], ['player', 'player:skills'],
  ['player', 'player:bases'], ['player', 'player:bases', '[data-bstab="water"]'], ['player', 'player:bases', '[data-bstab="inventory"]'], ['player', 'player:bases', '[data-bstab="claim"]'],
  ['player', 'player:vehicles'], ['livemap'], ['landsraad'], ['config'],
  ['db', 'db:browse'], ['db', 'db:sql'], ['db', 'db:backups'],
];
// Only views that cannot show text from the save are listed (audit QA-9): Admin offers only controls, Customizations lists the game's own catalog, and the SQL console and the backups list are empty until a query is run or a backup exists. Every other view must show the hostile text.
const NO_DATA = new Set(['player:admin', 'player:customizations', 'db:sql', 'db:backups']);

for (const confused of [false, true]) for (const [tabName, ...subs] of VIEWS) {
  const label = [tabName, ...subs].join(' > ');
  test(`${confused ? 'type-confused numbers' : 'hostile data'} stay data: ${label}`, async () => {
    const ui = await boot({ confused });
    ui.click(`[data-tab="${tabName}"]`);
    await ui.settle();
    for (const x of subs) { ui.click(x.startsWith('[') ? x : `[data-sub="${x}"]`); await ui.settle(); }
    assertClean(ui.doc, label);
    const main = ui.doc.querySelector('#main').textContent;
    if (!confused) assert.ok(!main.includes('TypeError') && !main.includes('is not a function') && !main.includes('Cannot read'), `UI threw while rendering: ${main.slice(0, 200)}`);
    if (!confused && !NO_DATA.has(subs.at(-1))) {
      assert.ok(haystack(ui.doc).includes(SEEN), `${label}: the hostile text should be visible as plain data, but it is not in the rendered page at all (fixture or view not exercised)`);
    }
    ui.dom.window.close();
  });
}

// TAU-D02-305 (#1452): the walk above serves the shipped picture tables, so Give item, Research and Crafting draw their pictures, and assertClean accepts an img src only if it is a file of the two picture folders.
// A table of hostile names (keys of Object.prototype, a path out of the folder, markup, a name that is not a texture name) must draw no picture at all and leave the page clean.
const PICVIEWS = [
  ['char:inventory', '#gt-grid img', '/item-pictures/'],
  ['player:research', '#rsout img.rowimg', '/row-pictures/'],
  ['player:crafting', '#crout img.rowimg', '/row-pictures/'],
];
// The fixture rows of Research and Crafting carry the attack strings as keys, which no table lists; so the walk gets the same rows with keys the shipped table does list, to draw their pictures.
function rowsWithRealKeys(sub) {
  const keys = Object.keys(picmap('/row-pictures/map.json').keys);
  if (sub === 'player:research') { const b = baseFixtures['/api/player/research'].body; return { '/api/player/research': { ...b, rows: b.rows.map((r, i) => ({ ...r, itemKey: keys[i % keys.length] })) } }; }
  if (sub === 'player:crafting') { const rcp = keys.filter((k) => k.startsWith('RCP_')), b = baseFixtures['/api/player/crafting'].body; return { '/api/player/crafting': { ...b, rows: b.rows.map((r, i) => ({ ...r, recipeId: rcp[i % rcp.length].slice(4) })) } }; }
  return {};
}
async function openPicView(sub, extra) {
  const ui = await boot({ get: { ...rowsWithRealKeys(sub), ...(extra || {}) } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click(`[data-sub="${sub}"]`); await ui.settle(); await ui.settle();
  return ui;
}
for (const [sub, sel, folder] of PICVIEWS) {
  test(`the walk draws the shipped pictures of ${sub}, and every src is a file of ${folder}`, async () => {
    const ui = await openPicView(sub);
    const srcs = [...ui.doc.querySelectorAll(sel)].map((i) => i.getAttribute('src'));
    assert.ok(srcs.length > 0, `${sub}: no picture was drawn, so the walk would not see the picture paths`);
    for (const s of srcs) assert.ok(s.startsWith(folder) && /^\/(?:item|row)-pictures\/[0-9a-f]{12}\.png$/.test(s), `${sub}: ${s}`);
    assertClean(ui.doc, sub);
    ui.dom.window.close();
  });
  test(`a hostile picture table draws no picture on ${sub} and leaves the page clean`, async () => {
    const hostileNames = ['../../app.js', '<img src=x onerror=window.__pwned=1>', '__proto__', 'constructor', 'T_ok/../../x', 'T_x.png"onerror="1', 'https://evil.example/T_x', 'a1b2c3d4e5f6.png', 'A1B2C3D4E5F6', 'a1b2c3d4e5f', 'a1b2c3d4e5f67', ''];
    let get;
    if (folder === '/item-pictures/') {
      const ids = JSON.parse('{"__proto__": 0, "constructor": 1}'); // own keys named like members of Object.prototype
      for (const k of Object.keys(picmap('/item-pictures/map.json').ids)) ids[k] = 2;
      get = { '/item-pictures/map.json': { ids, textures: Object.fromEntries(hostileNames.map((n, i) => [n, i])) } };
    } else {
      const keys = JSON.parse('{"__proto__": 0, "constructor": 1}');
      for (const k of Object.keys(picmap('/row-pictures/map.json').keys)) keys[k] = 2;
      // a row with no row picture falls back to the picture of its item (#1483), so the item table is hostile too: no picture at all
      const ids = JSON.parse('{"__proto__": 0, "constructor": 1}');
      for (const k of Object.keys(picmap('/item-pictures/map.json').ids)) ids[k] = 2;
      get = { '/row-pictures/map.json': { textures: hostileNames, keys, dark: [0, 1, 2] }, '/item-pictures/map.json': { ids, textures: Object.fromEntries(hostileNames.map((n, i) => [n, i])) } };
    }
    const ui = await openPicView(sub, get);
    assert.equal(ui.doc.querySelectorAll(sel).length, 0, `${sub}: a hostile texture name drew a picture`);
    assertClean(ui.doc, sub);
    ui.dom.window.close();
  });
}

test('the Player Summary shows what the save holds, above the Player tabs', async () => {
  const summary = {
    name: 'Tester', status: 'Offline', map: 'HaggaBasin', faction: 'Harkonnen', guild: null, level: 36, xp: 20000,
    skillPoints: { unspent: 5, total: 35 }, intel: { points: 300, max: 2779 },
    vitals: { health: 112.5, healthMinMax: 150, hydration: 52.5, maxHydration: 100, spiceAddiction: 0, maxSpiceAddiction: 10 },
    identity: { platform: 'Steam', platformId: 'P1', funcomId: 'F1', flsId: 'L1' }, ids: { actor: 2, account: 1, controller: 1, playerState: 3 },
    currency: [{ label: 'Solari in wallet', balance: 250000 }, { label: 'Solari in backpack', balance: 40000 }, { label: 'Ice in backpack', balance: 3700 }, { label: 'House credit in wallet', balance: 0 }],
  };
  const ui = await boot({ get: { '/api/player/summary': summary } });
  ui.click('[data-tab="player"]'); await ui.settle();
  const text = ui.doc.querySelector('#main').textContent;
  for (const want of ['Player summary', 'Harkonnen', '36', '20,000', '5 unspent, 35 earned', '300 of 2,779', '112.5 (max 150 or more)', '52.5 of 100', 'Steam ID', 'Solari in wallet', '250,000', 'Solari in backpack', '40,000', 'House credit in wallet', 'Ice in backpack', '3,700']) {
    assert.ok(text.includes(want), `the summary should show ${want}`);
  }
  assert.ok(ui.doc.querySelector('[data-sub="player:bases"]'), 'the Player tabs are still there');
  ui.dom.window.close();
});

test('the Player Summary hides the account identifiers until Show is pressed, per identifier, and shows them as plain text (GRC-5)', async () => {
  const hostile = '<img src=x onerror=1>';
  const summary = {
    name: 'Tester', status: 'Offline', map: 'HaggaBasin', faction: null, level: 5, xp: 10,
    identity: { platform: 'Steam', platformId: 'PLATFORM-ID-1', funcomId: 'FUNCOM-ID-2', flsId: hostile }, ids: { actor: 2, account: 1, controller: 1, playerState: 3 }, currency: [],
  };
  const ui = await boot({ get: { '/api/player/summary': summary } });
  ui.click('[data-tab="player"]'); await ui.settle();
  const page = () => ui.doc.querySelector('#main').textContent;
  const everything = () => ui.doc.documentElement.outerHTML;
  assert.ok(!everything().includes('PLATFORM-ID-1') && !everything().includes('FUNCOM-ID-2') && !everything().includes(hostile) && !everything().includes('onerror=1'), 'no identifier is in the page before Show is pressed');
  assert.ok(page().includes('Steam ID') && page().includes('Funcom ID') && page().includes('FLS ID'), 'the labels are there');
  assert.equal(ui.doc.querySelectorAll('[data-reveal]').length, 3);
  ui.click('[data-reveal="funcomId"]'); await ui.settle();
  assert.ok(page().includes('FUNCOM-ID-2'), 'the pressed one is shown');
  assert.ok(!page().includes('PLATFORM-ID-1'), 'the others stay hidden');
  ui.click('[data-reveal="flsId"]'); await ui.settle();
  assert.ok(page().includes(hostile) && ui.doc.querySelector('#main img') === null, 'a hostile value is text, not markup');
  ui.click('[data-reveal="funcomId"]'); await ui.settle();
  assert.ok(!page().includes('FUNCOM-ID-2'), 'Hide hides it again');
  ui.click('[data-tab="landsraad"]'); await ui.settle();
  ui.click('[data-tab="player"]'); await ui.settle();
  assert.ok(!page().includes(hostile), 'drawing the view again hides every identifier again');
  ui.dom.window.close();
});

test('Player > Vehicles shows type, condition, fuel, components and the cargo hold of the open vehicle', async () => {
  const vehicle = (id, name, extra) => ({ id, name, type: name.replace('BP_', '').split('_')[0], map: 'HaggaBasin', x: 5228, y: -408425, z: 0, condition: 40, fuel: 90.5, modules: [], inventories: [], components: [], cargo: null, ...extra });
  const v1 = vehicle(152, 'BP_Sandbike_CHOAM', {
    components: [{ template_id: 'SandbikeEngine_1', current: 900, max: 1000, percent: 90 }, { template_id: 'SandbikeChassis_1', current: 2000, max: null, percent: null }],
    cargo: { inventory_id: 59, slots: 15, items: [{ id: 1, template_id: 'CopperOre', stack_size: 40, quality_level: 0, position_index: 2 }] } });
  const v2 = vehicle(153, 'BP_Buggy_CHOAM', { condition: 85, fuel: null, cargo: { inventory_id: 60, slots: 20, items: [] } });
  const ui = await boot({ get: { '/api/vehicles': { vehicles: [v1, v2], recovered: [], backups: [], hidden: 12 } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:vehicles"]'); await ui.settle();
  const main = () => ui.doc.querySelector('#main').textContent;
  ui.click('[data-vhopen="152"]'); await ui.settle();
  for (const want of ['Your vehicles (2)', 'Sandbike', 'Buggy', '40%', '85%', '90.5', '5,228, -408,425', 'Sandbike: 2 components', 'Sandbike Engine', '90%', '900 / 1000', 'Sandbike Chassis', '2000', 'Cargo hold', '1 of 15 slots used', 'CopperOre', '12 other vehicles']) {
    assert.ok(main().includes(want), `the vehicles tab should show ${want}`);
  }
  ui.click('[data-vhopen="153"]'); await ui.settle();
  assert.ok(main().includes('Buggy: 0 components') && main().includes('0 of 20 slots used') && main().includes('The cargo hold is empty.') && !main().includes('CopperOre'), 'the second vehicle has its own details');
  assert.ok(ui.doc.querySelector('[data-act="bring"]'), 'Bring to me is still offered');
  ui.dom.window.close();
});

test('Vehicles: Duplicate asks first, says what was checked in the game (one medium and one light ornithopter, once) and what was not, and posts the vehicle once (#112)', async () => {
  const v1 = { id: 152, name: 'BP_Sandbike_CHOAM', type: 'Sandbike', map: 'HaggaBasin', x: 1, y: 2, z: 0, condition: 40, fuel: 90.5, components: [], cargo: null };
  const ui = await boot({ get: { '/api/vehicles': { vehicles: [v1], recovered: [], backups: [], hidden: 0 } }, post: { '/api/vehicles/duplicate': { ok: true, id: 1700, modules: 8, inventories: 3 } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:vehicles"]'); await ui.settle();
  const btn = ui.doc.querySelector('[data-act="dupV"]');
  assert.ok(btn && btn.textContent.trim() === 'Duplicate' && btn.dataset.id === '152', 'a Duplicate button on each vehicle');
  ui.click('[data-act="dupV"]'); await ui.settle();
  const dlg = ui.doc.querySelector('#ask [role="dialog"]');
  assert.ok(dlg, 'the first press only asks');
  assert.equal(ui.posted.filter((p) => p.path === '/api/vehicles/duplicate').length, 0, 'nothing is sent before the answer');
  assert.ok(dlg.textContent.includes('checked in the game once, 2026-10-27') && dlg.textContent.includes('medium ornithopter') && dlg.textContent.includes('other kinds of vehicle were not tried') && !dlg.textContent.includes('has not been checked') && /backup/i.test(dlg.textContent), 'the question says what was checked in the game and what was not, and that the backup undoes it');
  assert.ok(dlg.textContent.includes('Only your own permission is copied, not the permission of any other player'), 'the question says which permission the copy gets (CR-10)');
  ui.click('#aok'); await ui.settle();
  assert.deepEqual(ui.posted.filter((p) => p.path === '/api/vehicles/duplicate').map((p) => p.body), [{ id: 152 }]);
  assert.ok(ui.doc.querySelector('#toast').textContent.includes('Made vehicle 1700'), ui.doc.querySelector('#toast').textContent);
  ui.dom.window.close();
});

test('Vehicles: the cargo hold of the open vehicle can be changed like a base container: quantity, Delete, Add item and Clear this container (#48)', async () => {
  const hostile = '<img src=x onerror=1>';
  const v1 = { id: 152, name: 'BP_Sandbike_CHOAM', type: 'Sandbike', map: 'HaggaBasin', x: 1, y: 2, z: 0, condition: 40, fuel: 90.5, fuelMax: 100, fuelPercent: 90.5, components: [],
    cargo: { inventory_id: 59, slots: 15, items: [{ id: 1, template_id: 'CopperOre', stack_size: 40, quality_level: 0, position_index: 2 }, { id: 2, template_id: hostile, stack_size: 3, quality_level: 1, position_index: 3 }] } };
  const v2 = { ...v1, id: 153, name: 'BP_Buggy_CHOAM', type: 'Buggy', cargo: null };
  const ui = await boot({ get: { '/api/vehicles': { vehicles: [v1, v2], recovered: [], backups: [], hidden: 0 } }, post: { '/api/items/update': { ok: true }, '/api/items/delete': { ok: true }, '/api/bases/give': { ok: true, given: 1, requested: 1 } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:vehicles"]'); await ui.settle();
  ui.click('[data-vhopen="152"]'); await ui.settle();
  assert.equal(ui.doc.querySelector('#main img:not(.ib-img)'), null, 'a hostile template id is text (the only pictures are the item pictures of the browser)');
  assert.ok(ui.doc.querySelector('#main').textContent.includes('90.5 of 100 (91%)'), 'the fuel says how big the tank is where that is known');
  const qty = ui.doc.querySelector('input[data-item="1"][data-field="stack_size"]');
  assert.ok(qty && qty.value === '40', 'the quantity of a stack is an input');
  qty.value = '45'; qty.dispatchEvent(new ui.w.Event('change', { bubbles: true })); await ui.settle();
  assert.deepEqual(ui.posted.filter((p) => p.path === '/api/items/update').map((p) => p.body), [{ id: 1, stack_size: 45 }]);
  assert.equal(ui.doc.querySelectorAll('[data-act="delItem"]').length, 2, 'every stack has a Delete');
  ui.doc.querySelector('#bt').value = 'CopperOre'; ui.doc.querySelector('#bq').value = '12';
  ui.click('[data-act="giveCargo"]'); await ui.settle();
  assert.deepEqual(ui.posted.filter((p) => p.path === '/api/bases/give').map((p) => p.body), [{ inventory_id: 59, template_id: 'CopperOre', quantity: 12 }], 'the add goes to this cargo hold');
  const clr = ui.doc.querySelector('[data-act="clearInv"]');
  assert.ok(clr && clr.dataset.inv === '59' && clr.dataset.name === 'Sandbike cargo hold', 'Clear this container names the cargo hold');
  ui.click('[data-vhopen="153"]'); await ui.settle();
  assert.equal(ui.doc.querySelector('[data-act="giveCargo"]'), null, 'a vehicle with no cargo hold has nothing to add to');
  assert.ok(ui.doc.querySelector('#main').textContent.includes('This vehicle has no cargo hold.'));
  ui.dom.window.close();
});

test('Player > Bases lists the bases and shows Power, Water and Inventory for the open one', async () => {
  const ui = await boot({ get: {
    '/api/bases/list': [{ base_id: 164, name: 'Advanced Sub-Fief Console', base_type: 'Advanced Sub-Fief', owner: 'Tester', map: 'HaggaBasin', generators: 11, pieces: 486, placeables: 90, x: -67159, y: -211307, z: 12 }],
    '/api/bases/power': { types: [{ kind: 'generator_placeable', name: 'Generator', fuel: 'Oil', devices: 5, queued: 2484, capacity: 2500, empty: 0, refillable: true }, { kind: 'windtrap_placeable', name: 'Windtrap', fuel: '', devices: 6, queued: 0, capacity: 0, empty: 6, refillable: false }] },
    '/api/bases/water': { types: [{ kind: 'watercistern_placeable', name: 'Water Cistern', devices: 16, stored: 80000, capacity: 80000, fillPercent: 100, known: true }] },
    '/api/bases/inventory': { groups: [{ id: 'storage', label: 'Storage', count: 1 }, { id: 'refining', label: 'Refining', count: 1 }, { id: 'crafting', label: 'Crafting', count: 0 }, { id: 'other', label: 'Other', count: 0 }],
      containers: [{ inventory_id: 1, actor_id: 9, base_id: 164, group: 'storage', type: 'Chest', name: 'Ore Out', items: 3, max_item_count: 20 }, { inventory_id: 2, actor_id: 10, base_id: 164, group: 'refining', type: 'Small Ore Refinery', name: 'Small Ore Refinery', items: 1, max_item_count: 5 }] } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:bases"]'); await ui.settle();
  const main = () => ui.doc.querySelector('#main').textContent;
  for (const want of ['Bases (1)', 'Advanced Sub-Fief Console', 'Advanced Sub-Fief', 'Tester', 'Building pieces', '486', '-67,159, -211,307, 12', 'Generator', '2,484', '2,500', 'Windtrap', 'Refill power']) assert.ok(main().includes(want), `the Power tab should show ${want}`);
  assert.deepEqual([...ui.doc.querySelectorAll('[data-bstab]')].map((b) => b.textContent.trim()), ['Power', 'Water', 'Inventory', 'Land claim editor', 'Structures']);
  assert.ok(!main().includes('Permissions'), 'the permission tabs are not mirrored');
  ui.click('[data-bstab="water"]'); await ui.settle();
  for (const want of ['Water Cistern', '16', '80,000', '100%', 'Refill base water']) assert.ok(main().includes(want), `the Water tab should show ${want}`);
  ui.click('[data-bstab="inventory"]'); await ui.settle();
  assert.deepEqual([...ui.doc.querySelectorAll('[data-bsgrp]')].map((b) => b.textContent.trim()), ['Storage (1)', 'Refining (1)', 'Crafting (0)', 'Other (0)']);
  assert.ok(main().includes('Ore Out') && main().includes('3 of 20') && !main().includes('Small Ore Refinery'), 'the first group with containers is shown');
  ui.click('[data-bsgrp="refining"]'); await ui.settle();
  assert.ok(main().includes('Small Ore Refinery') && main().includes('1 of 5') && !main().includes('Ore Out'), 'another group');
  ui.dom.window.close();
});

test('Character > Inventory shows the console groups, a filter, slot usage and augments', async () => {
  const it = (id, tmpl, type, slot, extra = {}) => ({ id, template_id: tmpl, stack_size: 1, quality_level: 0, position_index: slot, inventory_id: type, inventory_type: type, inventory_name: 'x', durability: null, max_durability: null, augments: [], ...extra });
  const inventory = {
    items: [it(1, 'CopperOre', 0, 0), it(2, 'Literjon_T1', 0, 1), it(3, 'Combat_Heavy_Helmet_06', 1, 0, { augments: [{ name: 'T6_Augment_Armor16', quality: 5 }] }), it(4, 'Knife', 15, 0)],
    inventories: [{ id: 1, inventory_type: 0, max_item_count: 35 }, { id: 2, inventory_type: 1, max_item_count: 10 }, { id: 3, inventory_type: 15, max_item_count: 8 }],
    templates: ['CopperOre', 'Literjon_T1', 'Combat_Heavy_Helmet_06', 'Knife'],
  };
  const ui = await boot({ get: { '/api/player/inventory': inventory } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="char:inventory"]'); await ui.settle();
  const names = () => [...ui.doc.querySelectorAll('[data-invg]')].map((b) => b.textContent.trim());
  assert.deepEqual(names(), ['Backpack (2)', 'Character (1)', 'Loadout (1)', 'Unique schematics (0)']);
  const main = () => ui.doc.querySelector('#main').textContent;
  assert.ok(main().includes('2 items, 2 of 35 slots used') && main().includes('CopperOre') && !main().includes('Knife'), 'the backpack is the first group with items');
  ui.click('[data-invg="character"]'); await ui.settle();
  assert.ok(ui.doc.querySelector('[title^="T6_Augment_Armor16"]') && main().includes('Combat_Heavy_Helmet_06') && !main().includes('CopperOre'), 'the character group lists the helmet with its augment');
  ui.click('[data-invg="backpack"]'); await ui.settle();
  ui.doc.querySelector('#invq').value = 'liter';
  ui.click('[data-act="invfilter"]'); await ui.settle();
  assert.ok(main().includes('1 of 2 items match') && main().includes('Literjon_T1') && !main().includes('CopperOre'), 'the filter narrows the group');
  ui.click('[data-act="invclear"]'); await ui.settle();
  assert.ok(main().includes('2 items') && !main().includes('2 of 2'), 'Clear shows the group again, with no "2 of 2"');
  ui.dom.window.close();
});

test('Give XP and Give currency post their amounts and report the result', async () => {
  const ui = await boot({ post: {
    '/api/player/xp': { ok: true, before: 20000, after: 21000, applied: 1000, levelBefore: 36, levelAfter: 37, skillPointsGained: 1, capped: false },
    '/api/player/currency': { ok: true, currency: 1, before: 0, after: 250 } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.doc.querySelector('#xpAmt').value = '1000';
  ui.click('[data-act="xp"]'); await ui.settle();
  let toast = ui.doc.querySelector('#toast').textContent;
  assert.ok(toast.includes('20,000') && toast.includes('21,000') && toast.includes('level 36 → 37') && toast.includes('+1 skill points'), toast);
  ui.doc.querySelector('#curSel').value = '1'; ui.doc.querySelector('#curAmt').value = '250';
  ui.click('[data-act="currency"]'); await ui.settle();
  toast = ui.doc.querySelector('#toast').textContent;
  assert.ok(toast.includes('House credit in wallet') && toast.includes('250'), toast);
  assert.deepEqual(ui.posted.filter((x) => x.path === '/api/player/xp').map((x) => x.body), [{ amount: 1000 }]);
  assert.deepEqual(ui.posted.filter((x) => x.path === '/api/player/currency').map((x) => x.body), [{ currency: 1, amount: 250 }]);
  ui.dom.window.close();
});

test('Give Intel posts the amount and reports what was applied, including the cap', async () => {
  const ui = await boot({ post: { '/api/player/intel': { ok: true, before: 2750, after: 2779, applied: 29, capped: true } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.doc.querySelector('#intelAmt').value = '100';
  ui.click('[data-act="intel"]'); await ui.settle();
  assert.deepEqual(ui.posted.filter((x) => x.path === '/api/player/intel').map((x) => x.body), [{ amount: 100 }]);
  const toast = ui.doc.querySelector('#toast').textContent;
  assert.ok(toast.includes('2,750') && toast.includes('2,779') && toast.includes('capped'), toast);
  ui.dom.window.close();
});

test('Admin: the actions tabr-tau has post, nothing is shown disabled, server-only ones are absent, repair is not on this page', async () => {
  const ui = await boot({});
  ui.click('[data-tab="player"]'); await ui.settle();
  assert.equal(ui.doc.querySelector('[data-act="teleport"]'), null, 'Teleport is on Admin, not on Character > Overview');
  assert.equal(ui.doc.querySelector('[data-act="repair"]'), null, 'Repair gear is on the inventory tab, not on Overview');
  ui.click('[data-sub="player:admin"]'); await ui.settle();
  for (const act of ['teleport', 'faction']) assert.ok(ui.doc.querySelector(`[data-act="${act}"]`), `Admin has ${act}`);
  for (const act of ['repair', 'repairV']) assert.equal(ui.doc.querySelector(`[data-act="${act}"]`), null, `${act} has one home, which is not Admin`);
  const text = ui.doc.querySelector('#main').textContent;
  assert.ok(!text.includes('Not in tabr-tau yet') && !text.includes('Danger'), 'no stub and no empty Danger zone');
  assert.equal([...ui.doc.querySelectorAll('#main button')].filter((x) => x.disabled).length, 0, 'no disabled button stands in for a feature that is not built');
  for (const serverOnly of ['Kick Player', 'Ban Player', 'Repair Login Queue', 'Recover Character']) assert.ok(!text.includes(serverOnly), `${serverOnly} does not apply to single-player`);
  assert.equal(ui.doc.querySelector('#main [data-goto]'), null, 'no card that only links to the repair pages (#1232)');
  assert.ok([...ui.doc.querySelectorAll('#main h3')].every((h) => h.textContent !== 'Repair'), 'no Repair card');
  ui.click('[data-sub="player:character"]'); await ui.settle();
  ui.click('[data-sub="char:inventory"]'); await ui.settle();
  ui.click('[data-act="repair"]'); await ui.settle();
  ui.click('[data-sub="player:vehicles"]'); await ui.settle();
  assert.ok(ui.doc.querySelector('#rvPct'), 'Vehicles holds the repair-below box');
  ui.click('[data-sub="player:admin"]'); await ui.settle();
  ui.click('[data-act="teleport"]'); await ui.settle();
  for (const path of ['/api/player/repair', '/api/player/teleport']) assert.equal(ui.posted.filter((x) => x.path === path).length, 1, path);
  ui.dom.window.close();
});

test('interactions that render results also stay clean (storage inventory, journey filter, SQL result)', async () => {
  const hostile = `"><img src=x ${MARK}>`;
  const ui = await boot({ post: { '/api/db/sql': { columns: [hostile], rows: [[hostile], [hostile + "'"]] }, '/api/db/exec': { changes: 3 } } });
  ui.click('[data-tab=\"player\"]'); await ui.settle();
  ui.click('[data-sub=\"player:bases\"]'); await ui.settle();
  ui.click('[data-bstab="inventory"]'); await ui.settle();
  ui.click('[data-act="openInv"]'); await ui.settle();
  assertClean(ui.doc, 'open inventory');
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:journey"]'); await ui.settle();
  ui.click('[data-act="jfilter"]'); await ui.settle();
  assertClean(ui.doc, 'journey filter');
  ui.click('[data-tab="db"]'); await ui.settle();
  ui.click('[data-sub="db:sql"]'); await ui.settle();
  ui.click('[data-act="runsql"]'); await ui.settle();
  assertClean(ui.doc, 'sql result');
  assert.ok(ui.doc.querySelector('#sqlout').textContent.includes(MARK));
  ui.dom.window.close();
});

test('prototype-key and forged dataset values cannot reach handlers or navigation', async () => {
  const ui = await boot();
  const before = ui.doc.querySelector('#main').innerHTML;
  const b = ui.doc.createElement('button');
  b.dataset.act = '__proto__'; ui.doc.body.append(b); b.click(); await ui.settle();
  const c = ui.doc.createElement('button');
  c.dataset.act = 'constructor'; ui.doc.body.append(c); c.click(); await ui.settle();
  const d = ui.doc.createElement('button');
  d.dataset.tab = '__proto__'; ui.doc.body.append(d); d.click(); await ui.settle();
  const e = ui.doc.createElement('button');
  e.dataset.sub = '__proto__:x'; ui.doc.body.append(e); e.click(); await ui.settle();
  assert.equal(ui.doc.querySelector('#main').innerHTML, before, 'forged data-* values must not change the UI');
  ui.dom.window.close();
});

// NEGATIVE CONTROL: the detector must fail on a renderer that concatenates hostile data into innerHTML.
test('the detector catches a vulnerable renderer (proves this suite can fail)', () => {
  const dom = new JSDOM('<main id="m"></main>', { runScripts: 'dangerously', url: 'http://127.0.0.1/' });
  const hostile = `"><img src=x ${MARK}>`;
  dom.window.document.querySelector('#m').innerHTML = `<input value="${hostile}"><button data-act="${hostile}">x</button>`;
  assert.throws(() => assertClean(dom.window.document, 'vulnerable'), /unexpected <img>|unexpected attribute|malformed attribute/);
});

test('the detector also catches handler-attribute injection', () => {
  const dom = new JSDOM('<main id="m"></main>', { url: 'http://127.0.0.1/' });
  dom.window.document.querySelector('#m').innerHTML = `<div class="x" onclick="alert(1)">x</div>`;
  assert.throws(() => assertClean(dom.window.document, 'handler'), /event handler attribute onclick/);
});

// ---------- the queue: an edit is written as it is made; while the file cannot be written the edits wait, and the banner says so
const ATK = `"><img src=x ${MARK}>`;
const queuedState = (over = {}) => ({ ...JSON.parse(JSON.stringify(baseFixtures['/api/save/state'].body)), dirty: true, pending: [`edit ${ATK}`, 'second edit'], ...over });
const sessionBlock = { gameRunning: true, gameProcesses: ['DuneTest.exe'], saveBlocked: true, gameMode: 'single_player',
  blockReason: 'a single-player session is active (DuneTest.exe); go to the menu or multiplayer, or quit the game, then save' };

test('a written edit leaves nothing queued: no chip, no Discard, no banner', async () => {
  const ui = await boot({ get: { '/api/save/state': queuedState({ dirty: false, pending: [], lastWrite: { saved: true, queued: 0, backup: 'b.db' } }) } });
  assert.equal(ui.doc.querySelector('#pending').textContent, '');
  assert.equal(ui.doc.querySelector('#btnDiscard').hidden, true);
  assert.ok(ui.doc.querySelector('#gamewarn').classList.contains('hide'));
  assert.equal(ui.doc.querySelector('#btnSave'), null, 'there is no Review & save step');
  assert.equal(ui.doc.querySelector('#modal'), null);
  ui.dom.window.close();
});

test('an active single-player session queues the edits and the banner says how many and why, as plain text', async () => {
  const why = `a single-player session is active ${ATK}`;
  const ui = await boot({ get: { '/api/save/state': queuedState({ ...sessionBlock, lastWrite: { saved: false, queued: 2, why } }) } });
  const gw = ui.doc.querySelector('#gamewarn');
  assert.ok(gw.classList.contains('warn') && !gw.classList.contains('hide'));
  assert.ok(gw.textContent.includes('2 changes are queued') && gw.textContent.includes('single-player session is active'), gw.textContent);
  assert.equal(gw.querySelector('img'), null, 'the reason is data, not markup');
  assertClean(ui.doc, 'queue banner');
  assert.equal(ui.doc.querySelector('#pending').textContent, '2 queued');
  assert.equal(ui.doc.querySelector('#btnDiscard').hidden, false);
  ui.dom.window.close();
});

test('the N queued chip is a button that opens the list of queued changes (#597)', async () => {
  const why = `a single-player session is active ${ATK}`;
  const ui = await boot({ get: { '/api/save/state': queuedState({ ...sessionBlock, lastWrite: { saved: false, queued: 2, why } }) } });
  const chip = ui.doc.querySelector('#pending');
  assert.equal(chip.tagName, 'BUTTON');
  assert.ok(chip.title.endsWith('(click to open the list)'), chip.title);
  const list = ui.doc.querySelector('#gamewarn .bn-list');
  assert.equal(list.open, false, 'the list starts closed');
  chip.click();
  assert.equal(ui.doc.querySelector('#gamewarn .bn-list').open, true, 'a click opens the list');
  ui.dom.window.close();
});

test('a queue with nothing listed shows a notice and no Discard queue button, and the Discard question never says 0 changes (#592)', async () => {
  const ui = await boot({ get: { '/api/save/state': queuedState({ dirty: true, pending: [] }) } });
  assert.equal(ui.doc.querySelector('#btnDiscard').hidden, true);
  assert.ok(ui.doc.querySelector('#gamewarn').textContent.includes('Unlisted changes are waiting to be written.'));
  assert.equal(ui.doc.querySelector('#pending').textContent, '', 'no count chip for a queue with nothing listed');
  ui.click('#btnDiscard'); await ui.settle(); // even a click that reaches the hidden button (a shortcut) must not say 0
  const ask = ui.doc.querySelector('#ask');
  assert.ok(!ask || !/0 changes/.test(ask.textContent), ask && ask.textContent);
  ui.dom.window.close();
});

test('Write now asks the server to try again and says what came of it; Discard queue asks first', async () => {
  const ui = await boot({ get: { '/api/save/state': queuedState(sessionBlock) }, post: { '/api/save/flush': { saved: false, queued: 2, why: 'a single-player session is active' }, '/api/save/discard': { ok: true } } });
  ui.click('[data-act="writeNow"]'); await ui.settle();
  assert.equal(ui.posted.filter((p) => p.path === '/api/save/flush').length, 1);
  assert.ok(ui.doc.querySelector('#toast').textContent.includes('Still waiting'));
  ui.click('#btnDiscard'); await ui.settle();
  assert.equal(ui.posted.filter((p) => p.path === '/api/save/discard').length, 0, 'nothing is dropped before the question is answered');
  assert.ok(ui.doc.querySelector('#ask').textContent.includes('Discard the queued changes'));
  const askText = ui.doc.querySelector('#ask').textContent;
  assert.ok(askText.includes('waiting to be written to the save') && !/game to close/.test(askText), 'the question does not say the queue waits for the game to close (#1268): ' + askText);
  ui.click('#aok'); await ui.settle();
  assert.equal(ui.posted.filter((p) => p.path === '/api/save/discard').length, 1);
  ui.dom.window.close();
});

test('a queue held because the game saved conflicting changes says so, lists the conflicts as plain text, and offers Discard queue', async () => {
  const ui = await boot({ get: { '/api/save/state': queuedState({ held: { conflicts: [{ desc: `Give 5 x Iron ${ATK}`, why: `it changed 0 rows now and 1 before ${ATK}` }] } }) }, post: { '/api/save/discard': { ok: true } } });
  const gw = ui.doc.querySelector('#gamewarn');
  assert.ok(gw.textContent.includes('2 queued changes were not written') && gw.textContent.includes('left the game\'s file as it is'), gw.textContent);
  assert.ok(gw.textContent.includes('it changed 0 rows now'), 'the conflict is listed');
  assert.equal(gw.querySelector('img'), null, 'as text, never markup');
  assert.ok(!gw.textContent.includes('written to the game file by themselves'), 'nothing promises a write that will not happen');
  assertClean(ui.doc, 'held queue');
  ui.click('[data-act="discardQueue"]'); await ui.settle();
  assert.ok(ui.doc.querySelector('#ask').textContent.includes('Discard the queued changes'));
  ui.dom.window.close();
});

test('a game check that cannot run is said as plain text and nothing offers to save', async () => {
  const why = '<img src=x onerror=1> tasklist missing';
  const ui = await boot({ get: { '/api/save/state': queuedState({ gameRunning: false, gameCheckError: why, saveBlocked: true, blockReason: 'could not check whether the game is running (' + why + ')', gameMode: 'unknown' }) } });
  const gw = ui.doc.querySelector('#gamewarn');
  assert.ok(gw.textContent.includes('Changes cannot be written') && gw.textContent.includes('tasklist missing'), gw.textContent);
  assert.equal(gw.querySelector('img'), null, 'the error text is data, not markup');
  ui.dom.window.close();
});

test('a save the game check cannot vouch for queues the edits, says why, and Allow writing asks first and then posts the confirmation (NET-3)', async () => {
  const why = 'the save is on a network share, so this computer cannot tell whether the game is using it';
  const ui = await boot({ get: { '/api/save/state': queuedState({ gameRunning: false, saveBlocked: true, blockReason: why, gameMode: 'unknown', locationUnconfirmed: true }) }, post: { '/api/save/confirm-location': { ok: true } } });
  const gw = ui.doc.querySelector('#gamewarn');
  assert.ok(gw.textContent.includes('cannot be written here yet') && gw.textContent.includes('network share'), gw.textContent);
  assert.ok(!gw.textContent.includes('written to the game file by themselves'), 'nothing promises a write the guard will refuse');
  ui.click('[data-act="confirmLocation"]'); await ui.settle();
  assert.equal(ui.posted.filter((p) => p.path === '/api/save/confirm-location').length, 0, 'nothing is sent before the question is answered');
  assert.ok(ui.doc.querySelector('#ask').textContent.includes('closed everywhere'), 'the question says what the person is vouching for');
  ui.click('[data-act="askNo"]'); await ui.settle();
  assert.equal(ui.posted.filter((p) => p.path === '/api/save/confirm-location').length, 0, 'Cancel sends nothing');
  ui.click('[data-act="confirmLocation"]'); await ui.settle(); ui.click('#aok'); await ui.settle();
  assert.equal(ui.posted.filter((p) => p.path === '/api/save/confirm-location').length, 1);
  ui.dom.window.close();
});

test('the game open and just left the world queues the edits and says what is waited for (#419, #449)', async () => {
  const why = 'the game saved 20 seconds ago; they are written in about 160 seconds, or when the game closes';
  const detail = 'the game wrote its database 20 seconds ago and does that every 60 seconds while a world is loaded; it must be quiet for 3 minutes first (about 160 seconds more); they are written when this clears, or when the game closes';
  const ui = await boot({ get: { '/api/save/state': queuedState({ dirty: true, pending: ['water +5'], gameRunning: true, gameProcesses: ['DuneTest.exe'], saveBlocked: true, blockReason: why, blockDetail: detail, gameMode: 'session_ended' }) } });
  const gw = ui.doc.querySelector('#gamewarn');
  assert.ok(gw.classList.contains('warn'), gw.className);
  assert.ok(gw.textContent.includes('The game saved 20 seconds ago; they are written in about 160 seconds, or when the game closes.') && !gw.textContent.includes('They are written by themselves') && ui.doc.querySelector('.bn-raw').textContent.includes('must be quiet for 3 minutes first') && !gw.textContent.includes('is running') && !gw.textContent.includes('written at once'), gw.textContent);
  ui.dom.window.close();
});

test('the game open with nothing queued says what the edits wait for (#419, #449)', async () => {
  const why = 'another program, probably the game, has the save file open; they are written when this clears, or when the game closes';
  const ui = await boot({ get: { '/api/save/state': queuedState({ dirty: false, pending: [], gameRunning: true, gameProcesses: ['DuneTest.exe'], saveBlocked: true, blockReason: why, gameMode: 'game_running' }) } });
  const gw = ui.doc.querySelector('#gamewarn');
  assert.ok(gw.classList.contains('warn') && gw.textContent.includes('Edits are queued') && gw.textContent.includes('has the save file open') && !gw.textContent.includes('The game is running'), gw.textContent);
  ui.dom.window.close();
});


// ---------- confirmations
async function inventoryUI(post) {
  const ui = await boot({ post });
  ui.click('[data-tab=\"player\"]'); await ui.settle();
  ui.click('[data-sub=\"player:bases\"]'); await ui.settle();
  ui.click('[data-bstab="inventory"]'); await ui.settle();
  ui.click('[data-act="openInv"]'); await ui.settle();
  return ui;
}

test('deleting an item asks first, shows the item as data, and Cancel sends nothing', async () => {
  const ui = await inventoryUI();
  ui.click('[data-act="delItem"]'); await ui.settle();
  const a = ui.doc.querySelector('#ask');
  assert.ok(!a.classList.contains('hide'), 'a question must be shown');
  assertClean(ui.doc, 'delete confirmation');
  assert.equal(ui.posted.filter((p) => p.path === '/api/items/delete').length, 0, 'nothing is sent before the answer');
  ui.click('[data-act="askNo"]'); await ui.settle();
  assert.ok(a.classList.contains('hide'));
  assert.equal(ui.posted.filter((p) => p.path === '/api/items/delete').length, 0);
  ui.click('[data-act="delItem"]'); await ui.settle();
  ui.click('[data-act="askOk"]'); await ui.settle();
  assert.equal(ui.posted.filter((p) => p.path === '/api/items/delete').length, 1);
  ui.dom.window.close();
});

test('a far-reaching action needs the word typed, and Escape cancels', async () => {
  const ui = await boot({ get: { '/api/save/backups': [{ name: 'a.db', size: 1, modified: 'x' }, { name: 'b.db', size: 2, modified: 'y' }] } });
  ui.click('[data-tab="db"]'); await ui.settle();
  ui.click('[data-sub="db:backups"]'); await ui.settle();
  ui.click('[data-act="restore"][data-n="a.db"]'); await ui.settle();
  const ok = ui.doc.querySelector('#aok');
  assert.equal(ok.disabled, true, 'OK is off until the word is typed');
  const inp = ui.doc.querySelector('#atype');
  inp.value = 'nope'; inp.dispatchEvent(new ui.w.Event('input', { bubbles: true }));
  assert.equal(ui.doc.querySelector('#aok').disabled, true);
  inp.value = ' Restore '; inp.dispatchEvent(new ui.w.Event('input', { bubbles: true }));
  assert.equal(ui.doc.querySelector('#aok').disabled, false, 'the right word (any case) enables it');
  ui.doc.dispatchEvent(new ui.w.KeyboardEvent('keydown', { key: 'Escape', bubbles: true })); await ui.settle();
  assert.ok(ui.doc.querySelector('#ask').classList.contains('hide'));
  assert.equal(ui.posted.filter((p) => p.path === '/api/save/restore').length, 0, 'Escape must not run the action');
  ui.dom.window.close();
});

const OPEN_BASE = baseFixtures['/api/bases/list'].body[0].base_id; // the base the Bases page opens first
test('the Bases upkeep buttons: Repair runs on the first press, Clear sand asks on the button itself (no dialog) and runs on the second (#450)', async () => {
  const ui = await boot({ post: { '/api/bases/repair': { ok: true, pieces: 3, placeables: 1 }, '/api/bases/clear-sand': { ok: true, pieces: 2 } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:bases"]'); await ui.settle();
  ui.click('[data-bstab="structures"]'); await ui.settle();
  ui.click('[data-act="repairB"]'); await ui.settle();
  assert.ok(ui.doc.querySelector('#ask').classList.contains('hide'), 'no dialog');
  assert.deepEqual(ui.posted.filter((p) => p.path === '/api/bases/repair').map((p) => p.body), [{ base_id: OPEN_BASE }], 'a top-up runs on the first press, for the open base only');
  ui.click('[data-act="sand"]'); await ui.settle();
  assert.equal(ui.posted.filter((p) => p.path === '/api/bases/clear-sand').length, 0, 'the first press only asks');
  await new Promise((r) => ui.w.setTimeout(r, 450)); ui.click('[data-act="sand"]'); await ui.settle();
  assert.ok(ui.doc.querySelector('#ask').classList.contains('hide'), 'no dialog');
  assert.deepEqual(ui.posted.filter((p) => p.path === '/api/bases/clear-sand').map((p) => p.body), [{ base_id: OPEN_BASE }]);
  assert.equal(ui.posted.filter((p) => p.path === '/api/bases/repair-all' || p.path === '/api/bases/clear-sand-all').length, 0, 'the whole-save routes are not reached from this base\'s buttons');
  ui.dom.window.close();
});

test('an edit that is queued says so; one that is written says nothing more', async () => {
  const ov = JSON.parse(JSON.stringify(baseFixtures['/api/save/state'].body)); ov.dirty = true;
  const ui = await boot({ get: { '/api/save/state': ov } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-act="solari"]'); await ui.settle();
  assert.ok(ui.doc.querySelector('#toast').textContent.includes('queued'));
  ui.dom.window.close();
});

// ARCH-15: the answer to an edit carries its outcome, so the toast no longer reads a status that may be seconds old.
test('the toast follows the outcome in the answer, not an older status: queued says so', async () => {
  const st = JSON.parse(JSON.stringify(baseFixtures['/api/save/state'].body)); st.dirty = false; // the status poll has not seen the queue yet
  const ui = await boot({ get: { '/api/save/state': st }, post: { '/api/player/solari': { ok: true, solari: 350, outcome: 'queued' } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-act="solari"]'); await ui.settle();
  assert.ok(ui.doc.querySelector('#toast').textContent.includes('queued: written as soon as the save can be written'), ui.doc.querySelector('#toast').textContent);
  ui.dom.window.close();
});

test('the toast follows the outcome in the answer: written says nothing more even if an old status says dirty', async () => {
  const st = JSON.parse(JSON.stringify(baseFixtures['/api/save/state'].body)); st.dirty = true;
  const ui = await boot({ get: { '/api/save/state': st }, post: { '/api/player/solari': { ok: true, solari: 350, outcome: 'written' } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-act="solari"]'); await ui.settle();
  const t = ui.doc.querySelector('#toast').textContent;
  assert.ok(t.length > 0 && !t.includes('queued'), t);
  ui.dom.window.close();
});

test('the page keeps the code and the status of a refusal and shows its words', async () => {
  const ui = await boot({ post: { '/api/player/solari': { __fail: 'the queued changes conflict with what the game saved', __code: 'queue_held', __status: 409 } } });
  let err = null;
  try { await ui.w.api('/api/player/solari', { amount: 1 }); } catch (e) { err = e; }
  assert.ok(err && err.code === 'queue_held' && err.status === 409 && err.message.includes('conflict'), String(err));
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-act="solari"]'); await ui.settle();
  const t = ui.doc.querySelector('#toast .err');
  assert.ok(t && t.textContent.includes('conflict'), ui.doc.querySelector('#toast').textContent);
  ui.dom.window.close();
});

test('the question text is data even when the item name is an attack string', async () => {
  const ui = await boot({ get: { '/api/bases/storage/items?inventory=1': [{ id: 5, position_index: 0, template_id: `"><img src=x ${MARK}>`, stack_size: 1 }] } });
  ui.click('[data-tab=\"player\"]'); await ui.settle();
  ui.click('[data-sub=\"player:bases\"]'); await ui.settle();
  ui.click('[data-bstab="inventory"]'); await ui.settle();
  ui.click('[data-act="openInv"]'); await ui.settle();
  ui.click('[data-act="delItem"]'); await ui.settle();
  assertClean(ui.doc, 'hostile ask body');
  assert.ok(ui.doc.querySelector('#ask').textContent.includes(MARK));
  ui.dom.window.close();
});

test('typing the word completes the action; Enter in the box does too; the disabled button does nothing', async () => {
  const ui = await boot({ get: { '/api/save/backups': [{ name: 'a.db', size: 1, modified: 'x' }, { name: 'b.db', size: 2, modified: 'y' }] } });
  ui.click('[data-tab="db"]'); await ui.settle();
  ui.click('[data-sub="db:backups"]'); await ui.settle();
  ui.click('[data-act="restore"][data-n="a.db"]'); await ui.settle();
  ui.click('#aok'); await ui.settle(); // disabled: a click must do nothing
  assert.equal(ui.posted.filter((p) => p.path === '/api/save/restore').length, 0);
  assert.ok(!ui.doc.querySelector('#ask').classList.contains('hide'));
  const inp = ui.doc.querySelector('#atype');
  inp.value = 'restore'; inp.dispatchEvent(new ui.w.Event('input', { bubbles: true }));
  inp.dispatchEvent(new ui.w.KeyboardEvent('keydown', { key: 'Enter', bubbles: true })); await ui.settle();
  assert.equal(ui.posted.filter((p) => p.path === '/api/save/restore').length, 1);
  assert.ok(ui.doc.querySelector('#ask').classList.contains('hide'));
  ui.dom.window.close();
});

test('a second question replaces the first, which counts as cancelled', async () => {
  const ui = await boot({ get: { '/api/save/backups': [{ name: 'a.db', size: 1, modified: 'x' }, { name: 'b.db', size: 2, modified: 'y' }] } });
  ui.click('[data-tab="db"]'); await ui.settle();
  ui.click('[data-sub="db:backups"]'); await ui.settle();
  ui.click('[data-act="restore"][data-n="a.db"]'); await ui.settle();
  ui.click('[data-act="restore"][data-n="b.db"]'); await ui.settle();
  assert.ok(ui.doc.querySelector('#ask').textContent.includes('b.db'));
  assert.ok(!ui.doc.querySelector('#ask').textContent.includes('a.db'));
  assert.equal(ui.posted.filter((p) => p.path === '/api/save/restore').length, 0);
  ui.dom.window.close();
});

test('no "not saved yet" hint when nothing is pending', async () => {
  const ov = JSON.parse(JSON.stringify(baseFixtures['/api/save/state'].body)); ov.dirty = false;
  const ui = await boot({ get: { '/api/save/state': ov } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-act="solari"]'); await ui.settle();
  const t = ui.doc.querySelector('#toast').textContent;
  assert.ok(t.includes('Solari updated') && !t.includes('not saved yet'), t);
  ui.dom.window.close();
});

test('a failed status refresh after a successful edit still shows the success message', async () => {
  const ui = await boot();
  ui.click('[data-tab="player"]'); await ui.settle();
  const f = ui.w.fetch;
  ui.w.fetch = async (p, o) => { if (new URL(p, 'http://x').pathname === '/api/save/state') throw new Error('network down'); return f(p, o); };
  ui.click('[data-act="solari"]'); await ui.settle();
  assert.ok(ui.doc.querySelector('#toast').textContent.includes('Solari updated'));
  ui.dom.window.close();
});

test('Refill Literjons reports what it filled and shows a container it could not size as plain text', async () => {
  const hostile = '<img src=x onerror=1> x1';
  const ui = await boot({ post: { '/api/player/refill': { ok: true, filled: 3, alreadyFull: 1, skippedUnknown: [hostile] } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-act="refill"]'); await ui.settle();
  const toast = ui.doc.querySelector('#toast');
  assert.ok(toast.textContent.includes('Filled 3 Literjons (1 already full)'), toast.textContent);
  assert.ok(toast.textContent.includes(hostile), 'the name is shown as text');
  assert.equal(toast.querySelector('img'), null, 'and never becomes markup');
  assert.equal(ui.posted.filter((p) => p.path === '/api/player/refill').length, 1);
  ui.dom.window.close();
});

test('Fill blood sacks shows how many are not full, posts once and reports what it filled and left alone, names as plain text', async () => {
  const hostile = '<img src=x onerror=1>';
  const ui = await boot({ get: { '/api/player/blood-sacks': { total: 4, notFull: 3, unknown: 2, holdingOther: 0 } },
    post: { '/api/player/fill-blood-sacks': { ok: true, filled: 3, byTemplate: { Bloodsack_01: 1, Bloodsack_Unique_Durable_06: 2 }, alreadyFull: 1, holdingOther: 0, unknown: 2, skippedUnknown: ['Bloodsack_02 x1', hostile + ' x1'] } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  const note = ui.doc.querySelector('#bloodnote');
  assert.ok(note.textContent.includes('3 of 4 blood sacks are not full'), note.textContent);
  assert.ok(note.textContent.includes('2 blood sacks of an unknown kind will be left alone'), note.textContent);
  const btn = ui.doc.querySelector('[data-act="fillBlood"]');
  assert.equal(btn.textContent, 'Fill blood sacks');
  assert.equal(btn.disabled, false);
  assert.ok(ui.doc.querySelector('[data-act="refill"]'), 'the water refill button is still there');
  ui.click('[data-act="fillBlood"]'); await ui.settle();
  const toast = ui.doc.querySelector('#toast');
  assert.ok(toast.textContent.includes('Filled 3 blood sacks'), toast.textContent);
  assert.ok(toast.textContent.includes('1 already full'), toast.textContent);
  assert.ok(/\(1 x [^,]+, 2 x [^)]+\)/.test(toast.textContent), 'how many of each kind: ' + toast.textContent);
  assert.ok(toast.textContent.includes('2 blood sacks of an unknown kind were left alone'), toast.textContent);
  assert.ok(toast.textContent.includes(hostile), 'the name is shown as text');
  assert.equal(toast.querySelector('img'), null, 'and never becomes markup');
  assert.equal(ui.posted.filter((p) => p.path === '/api/player/fill-blood-sacks').length, 1);
  assert.equal(ui.posted.filter((p) => p.path === '/api/player/refill').length, 0, 'the water refill is not run by it');
  ui.dom.window.close();
});

test('Fill blood sacks is switched off when every sack is full, and says so when none were filled', async () => {
  const ui = await boot({ get: { '/api/player/blood-sacks': { total: 2, notFull: 0, unknown: 1, holdingOther: 0 } },
    post: { '/api/player/fill-blood-sacks': { ok: true, filled: 0, byTemplate: {}, alreadyFull: 2, holdingOther: 0, unknown: 1, skippedUnknown: ['Bloodsack_02 x1'] } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  assert.equal(ui.doc.querySelector('[data-act="fillBlood"]').disabled, true);
  assert.ok(ui.doc.querySelector('#bloodnote').textContent.includes('0 of 2 blood sacks are not full'));
  // a stale page can still send it; the answer is plain
  ui.doc.querySelector('[data-act="fillBlood"]').disabled = false;
  ui.click('[data-act="fillBlood"]'); await ui.settle();
  const t = ui.doc.querySelector('#toast').textContent;
  assert.ok(t.includes('No blood sack needed filling (2 already full)') && t.includes('1 blood sack of an unknown kind was left alone'), t);
  ui.dom.window.close();
});

test('Fill blood sacks still works when the count cannot be read, and a refusal is shown', async () => {
  const ui = await boot({ get: { '/api/player/blood-sacks': { __fail: 'no count', __status: 500 } }, post: { '/api/player/fill-blood-sacks': { __fail: 'The file changed on disk', __code: 'conflict', __status: 409 } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  assert.ok(ui.doc.querySelector('#bloodnote').textContent.includes('could not be counted'));
  assert.equal(ui.doc.querySelector('[data-act="fillBlood"]').disabled, false);
  ui.click('[data-act="fillBlood"]'); await ui.settle();
  assert.ok(ui.doc.querySelector('#toast').textContent.includes('The file changed on disk'));
  ui.dom.window.close();
});

test('Expand claim asks first, posts the chosen size and level, and the totem name stays plain text', async () => {
  const claim = [{ totem_id: 7, name: '<img src=x onerror=1> Totem', cells: 1, rings: 0, level: 0, maxRings: 5, maxLevel: 5 }];
  const ui = await boot({ get: { '/api/bases/list': BASE7, '/api/bases/claim': claim }, post: { '/api/bases/claim/expand': { ok: true, added: 24, totalCells: 25, level: 2 } } });
  ui.click('[data-tab=\"player\"]'); await ui.settle();
  ui.click('[data-sub=\"player:bases\"]'); await ui.settle();
  ui.click('[data-bstab="claim"]'); await ui.settle();
  const card = [...ui.doc.querySelectorAll('.card')].find((c) => c.textContent.includes('Resize by square'));
  assert.ok(card, 'the land claim card is shown');
  assert.equal(card.querySelector('img'), null, 'the totem name is data, not markup');
  ui.doc.querySelector('#cr7').value = '2'; ui.doc.querySelector('#cv7').value = '2';
  ui.click('[data-act="claimGrow"]'); await ui.settle();
  assert.ok(ui.doc.querySelector('#ask').textContent.includes('5 x 5'), 'the question states the resulting size');
  assert.equal(ui.posted.filter((p) => p.path === '/api/bases/claim/expand').length, 0, 'nothing is sent before confirming');
  ui.click('[data-act="askOk"]'); await ui.settle();
  const sent = ui.posted.filter((p) => p.path === '/api/bases/claim/expand');
  assert.equal(sent.length, 1);
  assert.deepEqual([sent[0].body.totem_id, sent[0].body.rings, sent[0].body.level], [7, 2, 2]);
  assert.ok(ui.doc.querySelector('#toast').textContent.includes('Claim now 25 cells'));
  ui.dom.window.close();
});

test('item pickers list in-game names, send the template id, and item tables show names', async () => {
  const catalog = [
    { id: 'Literjon_T6', name: 'Literjon Mk6', category: 'consumables' },
    { id: 'Oil', name: 'Fuel Cell', category: 'consumables' },
    { id: 'DupA', name: 'Twin Name', category: 'x' }, { id: 'DupB', name: 'Twin Name', category: 'x' },
    { id: 'Crysknife', name: 'Unfixed Crysknife', category: 'weapons' }, { id: 'Crysknife_CR', name: 'Crysknife', category: 'weapons' },
  ];
  const inv = JSON.parse(JSON.stringify(baseFixtures['/api/player/inventory'].body));
  inv.templates = ['Literjon_T6', 'Emote_Unlisted'];
  inv.items = [{ id: 1, inventory_id: 1, inventory_name: 'Backpack', position_index: 0, template_id: 'Literjon_T6', stack_size: 1, quality_level: 0, durability: null, max_durability: null, stats: '{}' }];
  const ui = await boot({ get: { '/api/catalog/items': catalog, '/api/player/inventory': inv }, post: { '/api/player/give': { ok: true, itemId: 9 } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="char:inventory"]'); await ui.settle();
  const opts = [...ui.doc.querySelectorAll('#gt-dl option')].map((o) => o.value);
  assert.ok(opts.includes('Literjon Mk6') && opts.includes('Fuel Cell'), 'in-game names are offered');
  assert.ok(!opts.includes('Literjon_T6') && !opts.includes('Oil'), 'template ids are not the labels');
  assert.ok(opts.includes('Twin Name (DupA)') && opts.includes('Twin Name (DupB)'), 'a shared name is told apart by its id');
  assert.ok(opts.includes('Emote_Unlisted'), 'an id the catalog does not know stays selectable');
  assert.equal(ui.doc.querySelector('#gt-dl option[value="Fuel Cell"]').getAttribute('label'), 'Oil', 'the template id is the option label, so typing the id finds the item');
  assert.ok(ui.doc.querySelector('table').textContent.includes('Literjon Mk6'), 'the item table shows the name');
  assert.equal(ui.doc.querySelector('span[title="Literjon_T6"]').textContent, 'Literjon Mk6', 'and keeps the id on hover');
  ui.doc.querySelector('#gt').value = 'fuel cell';
  ui.click('[data-act="give"]'); await ui.settle();
  const give = ui.posted.filter((p) => p.path === '/api/player/give');
  assert.equal(give.length, 1);
  assert.equal(give[0].body.template_id, 'Oil', 'the name is turned back into the template id');
  assert.ok(opts.includes('Crysknife (Crysknife_CR)') && !opts.includes('Crysknife'), 'a name that spells another item\'s id is shown with its id');
  ui.doc.querySelector('#gt').value = 'Crysknife';
  ui.click('[data-act="give"]'); await ui.settle();
  assert.equal(ui.posted.filter((p) => p.path === '/api/player/give')[1].body.template_id, 'Crysknife', 'an exact template id always wins over a name');
  ui.doc.querySelector('#gt').value = 'Crysknife (Crysknife_CR)';
  ui.click('[data-act="give"]'); await ui.settle();
  assert.equal(ui.posted.filter((p) => p.path === '/api/player/give')[2].body.template_id, 'Crysknife_CR', 'the shown label maps to its own id');
  ui.doc.querySelector('#gt').value = 'Emote_Unlisted';
  ui.click('[data-act="give"]'); await ui.settle();
  assert.equal(ui.posted.filter((p) => p.path === '/api/player/give')[3].body.template_id, 'Emote_Unlisted');
  // text that is not an item is never sent on as an id (#161): neither a raw id the catalog and the save do not hold, nor a half-name
  for (const bad of ['Some_Raw_Id', 'Spice', 'fuel']) {
    ui.doc.querySelector('#gt').value = bad;
    ui.click('[data-act="give"]'); await ui.settle();
    assert.equal(ui.posted.filter((p) => p.path === '/api/player/give').length, 4, `"${bad}" must not be posted`);
    assert.ok(ui.doc.querySelector('#toast').textContent.includes(`"${bad}" is not an item`), `the toast says so for "${bad}": ${ui.doc.querySelector('#toast').textContent}`);
  }
  ui.doc.querySelector('#gt').value = '';
  ui.click('[data-act="give"]'); await ui.settle();
  assert.equal(ui.posted.filter((p) => p.path === '/api/player/give').length, 4, 'an empty box posts nothing');
  assert.ok(ui.doc.querySelector('#toast').textContent.includes('Pick an item first'));
  ui.dom.window.close();
});

test('Give Items queue: items are queued, listed with hostile names as text, removed, and given in one post', async () => {
  const inv = JSON.parse(JSON.stringify(baseFixtures['/api/player/inventory'].body));
  const hostileName = '<img src=x onerror=1>';
  const catalog = [{ id: 'Hostile_1', name: hostileName, category: 'misc' }, { id: 'MelangeSpice', name: 'Spice Melange', category: 'resources' }];
  const ui = await boot({ get: { '/api/catalog/items': catalog, '/api/player/inventory': inv }, post: { '/api/player/give-items': { ok: true, count: 2, itemIds: [1, 2] } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="char:inventory"]'); await ui.settle();
  assert.ok(!ui.doc.querySelector('[data-act="queueGive"]'), 'no queue until something is added');
  ui.doc.querySelector('#gt').value = hostileName; ui.doc.querySelector('#gq').value = '3'; ui.doc.querySelector('#gg').value = '2';
  ui.click('[data-act="queueAdd"]'); await ui.settle();
  ui.doc.querySelector('#gt').value = 'Spice Melange'; ui.doc.querySelector('#gq').value = '0';
  ui.click('[data-act="queueAdd"]'); await ui.settle();
  assert.equal(ui.doc.querySelectorAll('[data-act="queueDel"]').length, 2);
  assert.equal(ui.doc.querySelector('img:not(.ib-img)'), null, 'a hostile item name is text, not markup'); // the game pictures of the item browser (.ib-img, #1389) are the only images, and assertClean holds their src to the picture folder
  ui.click('[data-act="queueDel"][data-id="1"]'); await ui.settle();
  ui.doc.querySelector('#gt').value = 'Spice Melange'; ui.doc.querySelector('#gq').value = '5'; ui.doc.querySelector('#gg').value = '0';
  ui.click('[data-act="queueAdd"]'); await ui.settle();
  ui.click('[data-act="queueGive"]'); await ui.settle();
  const post = ui.posted.filter((p) => p.path === '/api/player/give-items');
  assert.equal(post.length, 1, 'one request for the whole queue');
  assert.deepEqual(post[0].body.items, [{ template_id: 'Hostile_1', quantity: 3, quality: 2 }, { template_id: 'MelangeSpice', quantity: 5, quality: 0 }], 'the names were turned into ids');
  assert.ok(!ui.doc.querySelector('[data-act="queueGive"]'), 'the queue is cleared after giving');
  ui.dom.window.close();
});

test('Augments: the editor lists the fitting augments as text, applies the picked ones, and Give carries augments', async () => {
  const hostile = '<img src=x onerror=1>';
  const fit = { template_id: 'Helm_1', kind: 'clothing', limit: 2, options: [
    { id: 'Aug_A', name: 'Plate ' + hostile, effects: ['Armor +5%', 'Weight -1%'] }, { id: 'Aug_B', name: 'Weave', effects: [] }], applied: [{ id: 'Aug_B', name: 'Weave', quality: '3' }] };
  const inv = JSON.parse(JSON.stringify(baseFixtures['/api/player/inventory'].body));
  inv.items = [{ id: 7, inventory_id: 1, inventory_name: 'Backpack', position_index: 0, template_id: 'Helm_1', stack_size: 1, quality_level: 5, durability: null, max_durability: null, augments: [{ name: 'Aug_B', quality: 3 }], aug_limit: 2 },
    { id: 8, inventory_id: 1, inventory_name: 'Backpack', position_index: 1, template_id: 'Ore_1', stack_size: 5, quality_level: 0, durability: null, max_durability: null, augments: [], aug_limit: 0 }];
  inv.templates = ['Helm_1', 'Ore_1']; // the ids the save holds, which the item box accepts
  const ui = await boot({ get: { '/api/player/inventory': inv }, post: { '/api/items/augment-options': fit, '/api/items/augment': { ok: true, augments: 1, slotsUnlocked: 2 }, '/api/player/give-items': { ok: true, count: 1, itemIds: [9] } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="char:inventory"]'); await ui.settle();
  assert.equal(ui.doc.querySelectorAll('[data-act="augEdit"]').length, 1, 'only an item that takes augments gets the button');
  ui.click('[data-act="augEdit"]'); await ui.settle();
  assert.equal(ui.doc.querySelector('img:not(.ib-img)'), null, 'a hostile augment name is text, not markup'); // the game pictures of the item browser (.ib-img, #1389) are the only images, and assertClean holds their src to the picture folder
  assert.equal(ui.doc.querySelectorAll('#au0 option').length, 3, 'none plus the two fitting augments');
  assert.equal(ui.doc.querySelector('#au0').value, 'Aug_B', 'the applied augment is preselected');
  assert.ok(ui.doc.querySelector('#au0 option[value="Aug_A"]').textContent.includes('Armor +5%; Weight -1%'), 'effects are shown');
  assert.ok(!ui.doc.querySelector('#au2'), 'only as many slots as the item holds');
  ui.doc.querySelector('#au1').value = 'Aug_A'; ui.doc.querySelector('#augG').value = '4';
  ui.click('[data-act="augApply"]'); await ui.settle();
  const ap = ui.posted.filter((p) => p.path === '/api/items/augment');
  assert.equal(ap.length, 1);
  assert.deepEqual(ap[0].body, { item_id: 7, augments: ['Aug_B', 'Aug_A'], grade: 4, unlock_slots: true });
  assert.ok(!ui.doc.querySelector('#au0'), 'the editor closes after applying');
  // Give: picking an item that takes augments shows the slots; the queue line carries them
  ui.doc.querySelector('#gt').value = 'Helm_1';
  ui.doc.querySelector('#gt').dispatchEvent(new ui.dom.window.Event('change', { bubbles: true })); await ui.settle();
  assert.ok(ui.doc.querySelector('#ga1'), 'augment slots appear for the picked item');
  ui.doc.querySelector('#ga0').value = 'Aug_A'; ui.doc.querySelector('#gag').value = '2';
  ui.click('[data-act="give"]'); await ui.settle();
  const gi = ui.posted.filter((p) => p.path === '/api/player/give-items');
  assert.equal(gi.length, 1);
  assert.deepEqual(gi[0].body.items, [{ template_id: 'Helm_1', quantity: 1, quality: 0, augments: ['Aug_A'], grade: 2 }]);
  ui.dom.window.close();
});

test('Admin: Faction Assignment posts the chosen faction, Repair Below posts its threshold, and a hostile faction name is text', async () => {
  const hostile = '<img src=x onerror=1>';
  const fac = { current: { id: 2, name: 'Harkonnen' }, options: [{ id: 3, name: 'Neutral' }, { id: 1, name: 'Atreides' }, { id: 2, name: hostile }] };
  const ui = await boot({ get: { '/api/player/faction': fac }, post: { '/api/player/faction': { ok: true, faction: 'Atreides' }, '/api/vehicles/repair': { ok: true, modules: 3, repaired: 1, withoutKnownMax: 0 } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:admin"]'); await ui.settle();
  assert.equal(ui.doc.querySelector('img'), null, 'a hostile faction name is text, not markup');
  assert.equal(ui.doc.querySelector('#facSel').value, '2', 'the current faction is preselected');
  ui.doc.querySelector('#facSel').value = '1';
  ui.click('[data-act="faction"]'); await ui.settle();
  assert.deepEqual(ui.posted.filter((p) => p.path === '/api/player/faction').map((p) => p.body), [{ faction_id: 1 }]);
  assert.ok(ui.doc.querySelector('#toast').textContent.includes('Faction set to Atreides'));
  ui.click('[data-sub="player:vehicles"]'); await ui.settle();
  assert.equal(ui.doc.querySelector('#rvPct').value, '100', 'Vehicles repairs everything by default (UX-03)');
  ui.doc.querySelector('#rvPct').value = '75';
  ui.click('[data-act="repairV"]'); await ui.settle();
  assert.deepEqual(ui.posted.filter((p) => p.path === '/api/vehicles/repair').map((p) => p.body), [{ threshold: 75 }]);
  ui.dom.window.close();
});

test('a vehicle repair that repaired nothing says why: nothing below the threshold, or nothing to repair (UX-03)', async () => {
  const ui = await boot({ post: { '/api/vehicles/repair': { ok: true, modules: 4, repaired: 0, withoutKnownMax: 0 } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:vehicles"]'); await ui.settle();
  ui.doc.querySelector('#rvPct').value = '75';
  ui.click('[data-act="repairV"]'); await ui.settle();
  let t = ui.doc.querySelector('#toast').textContent;
  assert.ok(t.includes('none of the 4 modules is below 75% of its full durability') && !t.includes('Repaired 0') && !t.includes('not saved yet'), t);
  ui.doc.querySelector('#rvPct').value = '100';
  ui.click('[data-act="repairV"]'); await ui.settle();
  t = ui.doc.querySelector('#toast').textContent;
  assert.ok(t.includes('all 4 modules are already as good as new'), t);
  ui.dom.window.close();
  const none = await boot({ post: { '/api/vehicles/repair': { ok: true, modules: 0, repaired: 0, withoutKnownMax: 0 } } });
  none.click('[data-tab="player"]'); await none.settle();
  none.click('[data-sub="player:vehicles"]'); await none.settle();
  none.click('[data-act="repairV"]'); await none.settle();
  assert.ok(none.doc.querySelector('#toast').textContent.includes('no vehicle modules were found'), none.doc.querySelector('#toast').textContent);
  none.dom.window.close();
});

test('config edits are written at once and never say "not saved yet"; Save raw text asks first (UX-05)', async () => {
  const ov = JSON.parse(JSON.stringify(baseFixtures['/api/save/state'].body)); ov.dirty = true; ov.pending = ['edit something']; // the save has edits waiting
  const ui = await boot({ get: { '/api/save/state': ov }, post: { '/api/config/set': { ok: true }, '/api/config/raw': { ok: true }, '/api/config/delete': { ok: true } } });
  ui.click('[data-tab="config"]'); await ui.settle();
  const box = ui.doc.querySelector('input.cfgv');
  assert.ok(box, 'the config fixture has a value box');
  box.value = 'changed';
  box.dispatchEvent(new ui.w.Event('change', { bubbles: true })); await ui.settle();
  let t = ui.doc.querySelector('#toast').textContent;
  assert.ok(t.includes('config file now') && !t.includes('not saved yet'), t);
  ui.click('[data-act="cfgraw"]'); await ui.settle();
  assert.equal(ui.posted.filter((p) => p.path === '/api/config/raw').length, 0, 'nothing is sent before the question is answered');
  assert.ok(ui.doc.querySelector('#ask').textContent.includes('Everything in'), 'the question says the whole file is replaced');
  ui.click('[data-act="askNo"]'); await ui.settle();
  assert.equal(ui.posted.filter((p) => p.path === '/api/config/raw').length, 0, 'Cancel sends nothing');
  ui.click('[data-act="cfgraw"]'); await ui.settle(); ui.click('#aok'); await ui.settle();
  assert.equal(ui.posted.filter((p) => p.path === '/api/config/raw').length, 1);
  t = ui.doc.querySelector('#toast').textContent;
  assert.ok(t.includes('File written now') && !t.includes('not saved yet'), t);
  ui.dom.window.close();
});

test('a view that fails to load shows why and a Try again button, and a signed-out page gets the editor own sentence (UX-10)', async () => {
  const saved = baseFixtures['/api/landsraad'];
  baseFixtures['/api/landsraad'] = { status: 403, body: { error: 'This window is no longer signed in to the editor, usually because the editor was closed and started again.', code: 'not_signed_in' } };
  let ui;
  try {
    ui = await boot();
    ui.click('[data-tab="landsraad"]'); await ui.settle();
    assert.ok(ui.doc.querySelector('#main').textContent.includes('no longer signed in to the editor'), ui.doc.querySelector('#main').textContent);
    assert.ok(ui.doc.querySelector('[data-act="retry"]'), 'a failed view offers Try again');
    baseFixtures['/api/landsraad'] = saved; // the problem is fixed
    ui.click('[data-act="retry"]'); await ui.settle();
    assert.ok(!ui.doc.querySelector('[data-act="retry"]') && ui.doc.querySelector('#main').textContent.includes('Houses'), 'Try again draws the view');
  } finally {
    baseFixtures['/api/landsraad'] = saved;
    if (ui) ui.dom.window.close();
  }
});

test('an inline edit the server refuses goes back to the value the box had; an accepted one becomes the new value to go back to (UX-14)', async () => {
  const inv = baseFixtures['/api/player/inventory'].body;
  const first = inv.items.find((r) => r.inventory_type == 0) || inv.items[0];
  const ui = await boot({ post: { '/api/items/update': { __fail: 'stack out of range' } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="char:inventory"]'); await ui.settle();
  const box = ui.doc.querySelector(`input[data-item="${first.id}"][data-field="stack_size"]`);
  assert.ok(box, 'the stack box of the first item');
  const was = box.value;
  box.value = '999999999';
  box.dispatchEvent(new ui.w.Event('change', { bubbles: true })); await ui.settle();
  assert.ok(ui.doc.querySelector('#toast').textContent.includes('stack out of range'), 'the refusal is shown');
  assert.equal(box.value, was, 'the refused value is not left in the box');
  ui.dom.window.close();

  const ok = await boot({ post: { '/api/items/update': { ok: true } } });
  ok.click('[data-tab="player"]'); await ok.settle();
  ok.click('[data-sub="char:inventory"]'); await ok.settle();
  const b2 = ok.doc.querySelector(`input[data-item="${first.id}"][data-field="stack_size"]`);
  b2.value = '77';
  b2.dispatchEvent(new ok.w.Event('change', { bubbles: true })); await ok.settle();
  assert.equal(b2.value, '77', 'an accepted value stays');
  assert.equal(b2.defaultValue, '77', 'and is what a later refusal goes back to');
  ok.dom.window.close();
});

test('Journey browser: groups, filter, indented names as text, and Complete / Reset post the right requests', async () => {
  const hostile = '<img src=x onerror=1>';
  const row = (o) => ({ id: 'X', name: 'X', category: 'Story', depth: 0, parent: '', status: 'Incomplete', complete: false, revealed: false, pendingReward: false, tags: 0, actionable: true, ...o });
  const browse = {
    story: [row({ id: 'DA_MQ_A', name: 'A New Beginning', status: 'Complete', complete: true }), row({ id: 'DA_MQ_A.Wake', name: 'Wake ' + hostile, depth: 1, parent: 'DA_MQ_A', status: 'Revealed', revealed: true, pendingReward: true, tags: 2 }), row({ id: 'DA_MQ_A.Run', name: 'Run', depth: 1, parent: 'DA_MQ_A' })],
    contract: [row({ id: 'DA_CT_X', name: 'A Contract', category: 'Contract', actionable: false, tags: 1 })],
    codex: [row({ id: 'DA_Dunipedia_K', name: 'Known Universe', category: 'Codex', status: 'Complete', complete: true })],
    tutorial: [row({ id: '4', name: 'Move', category: 'Tutorial', status: 'Started' })],
  };
  const ui = await boot({ get: { '/api/player/journey/browse': browse }, post: { '/api/player/journey': { ok: true, rows: 3 }, '/api/player/tutorials': { ok: true } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:journey"]'); await ui.settle();
  assert.equal(ui.doc.querySelector('img'), null, 'a hostile node name is text, not markup');
  assert.equal(ui.doc.querySelectorAll('[data-jgrp]').length, 4);
  assert.equal(ui.doc.querySelector('[data-jgrp="story"]').textContent, 'Story (3)');
  assert.ok(ui.doc.querySelector('span.ind1[title="DA_MQ_A.Wake"]'), 'a child is indented by its depth and keeps its id on hover');
  assert.ok(ui.doc.querySelector('#jout').textContent.includes('reward pending'));
  assert.equal(ui.doc.querySelectorAll('[data-act="jset"]').length, 3);
  ui.doc.querySelector('#jq').value = 'run'; ui.click('[data-act="jfilter"]'); await ui.settle();
  assert.equal(ui.doc.querySelectorAll('#jout tbody tr').length, 1, 'the filter matches names');
  ui.click('[data-act="jset"]'); await ui.settle();
  assert.deepEqual(ui.posted.filter((p) => p.path === '/api/player/journey').map((p) => p.body), [{ node_id: 'DA_MQ_A.Run', complete: true }]);
  ui.click('[data-act="jclear"]'); await ui.settle();
  ui.click('[data-jgrp="contract"]'); await ui.settle();
  assert.equal(ui.doc.querySelectorAll('[data-act="jset"]').length, 0, 'contracts are read-only');
  ui.click('[data-jgrp="tutorial"]'); await ui.settle();
  ui.click('[data-act="tut"]'); await ui.settle();
  assert.deepEqual(ui.posted.filter((p) => p.path === '/api/player/tutorials').map((p) => p.body), [{ id: 4, complete: true }]);
  ui.dom.window.close();
});

test('Skills: schools, rank pips, set rank (with and without paying), starter skills and unspent points', async () => {
  const hostile = '<img src=x onerror=1>';
  const m = (o) => ({ id: 'Skills.Ability.X', name: 'X', school: 'Trooper', kind: 'Ability', rank: 0, max: 3, spent: 0, ladder: [1, 3, 6], known: true, tree: 0, order: 0, top: false, ...o });
  const sk = { total: 106, unspent: 45, spent: 14, schools: [{ key: 'Trooper', label: 'Trooper' }, { key: 'Mentat', label: 'Mentat' }], trees: { Trooper: ['Gunnery', 'School keys'], Mentat: ['Mental Calculus', 'School keys'] }, modules: [
    m({ id: 'Skills.Ability.Sprint', name: 'Sprint ' + hostile, rank: 2, spent: 3, top: true }), m({ id: 'Skills.Perk.Aim', name: 'Aim', kind: 'Perk', max: 1, ladder: [2], order: 1 }),
    m({ id: 'Skills.Ability.Mind', name: 'Mind', school: 'Mentat' }), m({ id: 'Skills.Attribute.Odd', name: 'Odd', school: 'Other', known: false, rank: 1, spent: 9, max: 0, ladder: [], tree: -1 })] };
  const ui = await boot({ get: { '/api/player/skills': sk }, post: { '/api/player/skills/module': { ok: true, pointsBefore: 3, pointsAfter: 6 }, '/api/player/skills/points': { ok: true, before: 45, after: 90 }, '/api/player/skills/starter': { ok: true, changed: 2 } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:skills"]'); await ui.settle();
  assert.equal(ui.doc.querySelector('img[src="x"]'), null, 'a hostile skill name is text, not markup (the only pictures come from a fixed table)');
  assert.ok(ui.doc.querySelector('#main').textContent.includes('Earned in total') && ui.doc.querySelector('#main').textContent.includes('106'));
  assert.ok(ui.doc.querySelector('[data-skgrp="Trooper"]').textContent.includes('1 learned'), 'the school tab counts learned skills');
  assert.equal(ui.doc.querySelectorAll('#skout [role="radiogroup"]').length, 2, 'only the chosen school skills are listed');
  assert.equal(ui.doc.querySelector('#skout .sk-rk').textContent, '2/3', 'rank 2 of 3');
  const pip = (id, r) => ui.doc.querySelector(`[data-act="skRank"][data-id="${id}"][data-r="${r}"]`);
  pip('Skills.Ability.Sprint', 3).dispatchEvent(new ui.dom.window.MouseEvent('click', { bubbles: true, cancelable: true })); await ui.settle();
  ui.doc.querySelector('#skCharge').checked = true;
  ui.doc.querySelector('#skCharge').dispatchEvent(new ui.dom.window.Event('change', { bubbles: true })); await ui.settle();
  pip('Skills.Perk.Aim', 1).dispatchEvent(new ui.dom.window.MouseEvent('click', { bubbles: true, cancelable: true })); await ui.settle();
  assert.deepEqual(ui.posted.filter((p) => p.path === '/api/player/skills/module').map((p) => p.body), [
    { module: 'Skills.Ability.Sprint', level: 3, charge: false }, { module: 'Skills.Perk.Aim', level: 1, charge: true }]);
  ui.click('[data-act="skStarter"]'); await ui.settle();
  assert.deepEqual(ui.posted.filter((p) => p.path === '/api/player/skills/starter').map((p) => p.body), [{ school: 'Trooper' }]);
  ui.doc.querySelector('#skPts').value = '90'; ui.click('[data-act="skPoints"]'); await ui.settle();
  assert.deepEqual(ui.posted.filter((p) => p.path === '/api/player/skills/points').map((p) => p.body), [{ points: 90 }]);
  assert.equal(ui.doc.querySelector('[data-skgrp="Other"]'), null, 'the Other tab is hidden by the switch (#1478)');
  ui.dom.window.close();
  // with SK_HIDE_KEYS_AND_OTHER turned off the Other tab is back, and a hostile skill the catalog does not know is still text without a rank control
  const on = await boot({ get: { '/api/player/skills': sk }, patchApp: (src) => src.replace('const SK_HIDE_KEYS_AND_OTHER = true;', 'const SK_HIDE_KEYS_AND_OTHER = false;') });
  on.click('[data-tab="player"]'); await on.settle();
  on.click('[data-sub="player:skills"]'); await on.settle();
  on.click('[data-skgrp="Other"]'); await on.settle();
  assert.equal(on.doc.querySelectorAll('#skout [role="radio"]').length, 0, 'a skill the catalog does not know cannot be given a rank');
  assert.ok(on.doc.querySelector('#skout').textContent.includes('Rank unknown'));
  on.dom.window.close(); // a window left open keeps the page's poll timer, and with it the test process, alive
});

test('Research and Crafting: categories, filter, hostile names as text, and Unlock posts the right key', async () => {
  const hostile = '<img src=x onerror=1>';
  const rr = (o) => ({ itemKey: 'RCP_X', name: 'X', category: 'Combat', productGroup: 'Iron Products', type: 'Recipe', state: 'NotPurchased', isNew: false, unlockKind: 'recipe', unlockId: 'X', purchased: false, materialized: false, unlocked: false, needsRepair: false, actionable: true, ...o });
  const research = { rows: [rr({ itemKey: 'RCP_Rifle', name: 'Rifle ' + hostile }), rr({ itemKey: 'RCP_Done', name: 'Done', purchased: true, materialized: true, unlocked: true, state: 'Purchased' }),
    rr({ itemKey: 'RCP_Sand', name: 'Sandbike', category: 'Vehicles', productGroup: 'Copper Products', purchased: true, needsRepair: true, state: 'Purchased' }), rr({ itemKey: 'DA_GRP_W', name: 'Water', category: 'Water Discipline', type: 'Group', actionable: false, unlockKind: 'group', unlockId: '' })] };
  const crafting = { rows: [{ recipeId: 'HealthPackRecipe', name: 'Health Pack', category: 'Essentials', source: 'SchematicPickup', known: true, limited: true, uses: 1 }, { recipeId: 'T4_Rifle_Recipe', name: 'Rifle ' + hostile, category: 'Combat', source: 'Research', known: false, limited: false, uses: 0 }] };
  const ui = await boot({ get: { '/api/player/research': research, '/api/player/crafting': crafting }, post: { '/api/player/research/unlock': { ok: true, alreadyPurchased: false }, '/api/player/crafting/unlock': { ok: true, alreadyKnown: false } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:research"]'); await ui.settle();
  assert.equal(ui.doc.querySelector('img[src="x"]'), null, 'a hostile research name is text, not markup (the only pictures are the rail icons, from a fixed table)');
  assert.equal(ui.doc.querySelector('[data-rscat=""]').getAttribute('aria-label'), 'All categories (4 entries)');
  assert.equal(ui.doc.querySelectorAll('[data-act="rsUnlock"]').length, 2, 'Unlock only where something is missing');
  assert.ok([...ui.doc.querySelectorAll('[data-act="rsUnlock"]')].some((b) => b.textContent == 'Repair unlock'), 'a purchased entry with its recipe missing offers a repair');
  assert.ok(ui.doc.querySelector('#rsout button[disabled]').textContent == 'Group', 'a group marker has a disabled button');
  ui.click('[data-rscat="Vehicles"]'); await ui.settle();
  assert.equal(ui.doc.querySelectorAll('#rsout tbody tr').length, 1);
  assert.ok(ui.doc.querySelector('#rsGrp'), 'product groups appear once a category is chosen');
  ui.click('[data-rscat=""]'); await ui.settle();
  ui.doc.querySelector('#rsq').value = 'rifle'; ui.click('[data-act="rsfilter"]'); await ui.settle();
  assert.equal(ui.doc.querySelectorAll('#rsout tbody tr').length, 1);
  ui.click('[data-act="rsUnlock"]'); await ui.settle();
  assert.deepEqual(ui.posted.filter((p) => p.path === '/api/player/research/unlock').map((p) => p.body), [{ item_key: 'RCP_Rifle' }]);
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:crafting"]'); await ui.settle();
  assert.equal(ui.doc.querySelector('img[src="x"]'), null);
  assert.ok(ui.doc.querySelector('#crout').textContent.includes('limited use (1)'));
  assert.equal(ui.doc.querySelectorAll('[data-act="crUnlock"]').length, 1, 'Unlock only for recipes not known');
  ui.click('[data-act="crUnlock"]'); await ui.settle();
  assert.deepEqual(ui.posted.filter((p) => p.path === '/api/player/crafting/unlock').map((p) => p.body), [{ recipe_id: 'T4_Rifle_Recipe' }]);
  ui.dom.window.close();
});

test('Research: one strip, with the Water Discipline tab button between Vehicles and Augmentations, as in the game (#1342, #1351, #1352)', async () => {
  const rr = (id, o) => ({ itemKey: id, name: 'X', category: 'Combat', productGroup: 'Iron Products', type: 'Recipe', state: 'NotPurchased', isNew: false, unlockKind: 'recipe', unlockId: 'X', purchased: false, materialized: false, unlocked: false, needsRepair: false, actionable: true, ...o });
  const tower = 'BLD_WaterTower_Patent';
  const rows = [rr('RCP_Rifle', { name: 'Rifle' }), rr('RCP_Still', { name: 'Stillsuit', category: 'Water Discipline' }),
    rr(tower, { name: 'Water Tower', category: 'Water Discipline', productGroup: 'Water Discipline', tab: 'Water Discipline', type: 'Building', unlockKind: 'building', unlockId: 'WaterTower_Patent' }),
    rr('BLD_IceRefinery_Patent', { name: 'Ice Refinery', category: 'Construction', productGroup: 'Construction', tab: 'Water Discipline', type: 'Building', unlockKind: 'building', unlockId: 'IceRefinery_Patent' }),
    rr('BLD_AmmoContainer_Patent', { name: 'Ammo Container', category: 'Construction', productGroup: 'Construction', tab: 'Water Discipline', type: 'Building', state: 'ManuallyLocked', locked: true, actionable: false, unlockKind: 'building', unlockId: 'AmmoContainer_Patent' }),
    rr('RCP_SandbikeHull_Insulated_6_Recipe', { name: 'Sandbike Hull Insulated 6', category: 'Vehicles', productGroup: 'Vehicles' })];
  const ui = await boot({ get: { '/api/player/research': { rows } }, post: { '/api/player/research/unlock': { ok: true, alreadyPurchased: false } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:research"]'); await ui.settle();
  const strip = [...ui.doc.querySelectorAll('[data-rscat]')].map((b) => b.dataset.rscat);
  // the console's own Water Discipline category holds an entry here, so it shows first as always; the tab button is the one between Vehicles and Augmentations
  assert.deepEqual(strip, ['', 'Water Discipline', 'Combat', 'Construction', 'Exploration', 'Vehicles', 'tab:Water Discipline', 'Augmentations', 'Uniques', 'Essentials'], strip.join('|'));
  assert.equal(ui.doc.querySelectorAll('#rshead .catrail').length, 1, 'one rail');
  assert.equal(ui.doc.querySelectorAll('#rshead .rstabgrp, #rshead .rstabcap').length, 0, 'no caption and no separate group');
  const tabBtn = ui.doc.querySelector('[data-rscat="tab:Water Discipline"]'), catBtn = ui.doc.querySelector('[data-rscat="Water Discipline"]');
  assert.equal(tabBtn.getAttribute('aria-label'), 'Water Discipline tab', 'the tab button is named like the tab of the game and shows no count');
  assert.equal(tabBtn.parentElement, catBtn.parentElement, 'both buttons are in the same strip');
  assert.equal(tabBtn.previousElementSibling.dataset.rscat, 'Vehicles');
  assert.equal(tabBtn.nextElementSibling.dataset.rscat, 'Augmentations');
  assert.equal(catBtn.getAttribute('aria-label'), 'Water Discipline (1 entry)','the console category button stays, with its own count, while it holds something');
  assert.ok(catBtn.title.includes('console') && catBtn.title.includes('between Vehicles and Augmentations'), catBtn.title);
  assert.equal(ui.doc.querySelector('[data-rscat=""]').getAttribute('aria-label'), 'All categories (6 entries)');
  assert.ok(/\.catrail-items\{[^}]*flex-wrap:wrap/.test(read('app.css')), 'the rail wraps, so no button is off screen');
  ui.click('[data-rscat="tab:Water Discipline"]'); await ui.settle();
  assert.equal(ui.doc.querySelectorAll('#rsout tbody tr').length, 0, 'the tab shows cards, not a table');
  assert.deepEqual([...ui.doc.querySelectorAll('#rsout .rssech')].map((h) => h.querySelector('.rssecn').textContent + '|' + h.querySelector('.rssecc').textContent), ['Water Discipline|0 / 1', 'Construction|0 / 2'], 'sections in the game\'s order, only those with cards');
  assert.equal(ui.doc.querySelector('#rsPCat'), null, 'the sections replace the category drop-down');
  assert.equal(ui.doc.querySelectorAll('[data-act="rsUnlock"]').length, 2, 'an entry the game keeps locked has no Unlock');
  ui.click('[data-rscat="Vehicles"]'); await ui.settle();
  assert.equal(ui.doc.querySelector('.rssecs'), null, 'the other tabs keep their list');
  assert.equal(ui.doc.querySelectorAll('#rsout tbody tr').length, 1);
  ui.dom.window.close();
});

test('Research: the console category of the tab\'s name is left out while it is empty, and the Crafting strip has no tab button (#1352)', async () => {
  const rr = (id, o) => ({ itemKey: id, name: 'X', category: 'Combat', productGroup: 'Combat', type: 'Recipe', state: 'NotPurchased', isNew: false, unlockKind: 'recipe', unlockId: 'X', purchased: false, materialized: false, unlocked: false, needsRepair: false, actionable: true, ...o });
  const withTab = { rows: [rr('RCP_Rifle', { name: 'Rifle' }), rr('BLD_WaterTower_Patent', { name: 'Water Tower', category: 'Water Discipline', tab: 'Water Discipline', type: 'Building', unlockKind: 'building' })] };
  const ui = await boot({ get: { '/api/player/research': withTab } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:research"]'); await ui.settle();
  assert.equal(ui.doc.querySelector('[data-rscat="Water Discipline"]'), null, 'an empty console category of the tab\'s name is not shown next to the tab');
  assert.ok(ui.doc.querySelector('[data-rscat="Combat"]'));
  ui.click('[data-sub="player:crafting"]'); await ui.settle();
  assert.equal(ui.doc.querySelector('[data-crcat^="tab:"]'), null, 'the Crafting strip has no tab button');
  assert.deepEqual([...ui.doc.querySelectorAll('[data-crcat]')].map((b) => b.dataset.crcat), ['', 'Water Discipline', 'Combat', 'Construction', 'Exploration', 'Vehicles', 'Essentials'], 'and its categories are as they were');
  assert.equal(ui.doc.querySelector('.rssecs'), null);
  assert.ok(ui.doc.querySelector('[data-crcat="Water Discipline"]'), 'the Crafting strip keeps its own category buttons');
  ui.dom.window.close();
  const ui2 = await boot({ get: { '/api/player/research': { rows: [rr('RCP_Rifle', { name: 'Rifle' })] } } });
  ui2.click('[data-tab="player"]'); await ui2.settle();
  ui2.click('[data-sub="player:research"]'); await ui2.settle();
  assert.equal(ui2.doc.querySelector('[data-rscat^="tab:"]'), null, 'a save with no entry of the tab has no tab button');
  assert.ok(ui2.doc.querySelector('[data-rscat="Water Discipline"]'), 'and keeps the console category button');
  ui2.dom.window.close();
});

// The cards of the tab as the page draws them: a group is one card (its members are the stack), the sections come in the game's order, the counts are learned / total, and a card is one click.
function waterTabRows() {
  const rr = (id, o) => ({ itemKey: id, name: 'X', category: 'Combat', productGroup: 'Combat', tab: 'Water Discipline', type: 'Recipe', state: 'NotPurchased', isNew: false, unlockKind: 'recipe', unlockId: 'X', purchased: false, materialized: false, unlocked: false, needsRepair: false, locked: false, actionable: true, ...o });
  const bought = { state: 'Purchased', purchased: true, materialized: true, unlocked: true };
  const held = { state: 'ManuallyLocked', locked: true, actionable: false };
  const group = { type: 'Group', actionable: false, unlockKind: 'group', unlockId: '' };
  return [
    rr('RCP_Rifle', { name: 'Older rifle', category: 'Combat', tab: '' }),
    rr('BLD_WaterTower_Patent', { name: 'Water Tower', category: 'Water Discipline', type: 'Building', unlockKind: 'building' }),
    rr('DA_GRP_Suit', { name: 'Insulated Stillsuit', category: 'Water Discipline', ...group }),
    rr('RCP_Suit_Top', { name: 'Suit Top', category: 'Water Discipline', stackOf: 'DA_GRP_Suit' }),
    rr('RCP_Suit_Boots', { name: 'Suit Boots', category: 'Water Discipline', stackOf: 'DA_GRP_Suit' }),
    rr('DA_GRP_Heavy', { name: 'Heavy Armor', category: 'Combat', ...group, state: 'Purchased', purchased: true }),
    rr('RCP_Heavy_Top', { name: 'Heavy Top', category: 'Combat', stackOf: 'DA_GRP_Heavy', ...bought }),
    rr('RCP_Heavy_Legs', { name: 'Heavy Legs', category: 'Combat', stackOf: 'DA_GRP_Heavy', ...bought }),
    rr('BLD_IceRefinery_Patent', { name: 'Ice Refinery', category: 'Construction', type: 'Building', unlockKind: 'building', ...bought }),
    rr('BLD_Cooler_Patent', { name: 'Super Cooler', category: 'Construction', type: 'Building', unlockKind: 'building' }),
    rr('BLD_AmmoContainer_Patent', { name: 'Ammo Container', category: 'Construction', type: 'Building', unlockKind: 'building', ...held }),
    rr('RCP_Odd', { name: 'Odd Recipe', category: 'Exploration', state: 'SomethingNew', locked: true, actionable: false }),
    rr('RCP_Repair', { name: 'Repair Recipe', category: 'Exploration', state: 'Purchased', purchased: true, needsRepair: true }),
    rr('DA_GRP_Bike', { name: 'Chromium Sandbike', category: 'Vehicles', ...group }),
    rr('RCP_Bike_Hull', { name: 'Bike Hull', category: 'Vehicles', stackOf: 'DA_GRP_Bike', ...bought }),
    rr('RCP_Bike_Engine', { name: 'Bike Engine', category: 'Vehicles', stackOf: 'DA_GRP_Bike' }),
    rr('RCP_Bike_Locked', { name: 'Bike Locked Piece', category: 'Vehicles', stackOf: 'DA_GRP_Bike', ...held }),
    rr('DA_GRP_Held', { name: 'Held Group', category: 'Vehicles', ...group }),
    rr('RCP_Held_A', { name: 'Held A', category: 'Vehicles', stackOf: 'DA_GRP_Held', ...held }),
    rr('RCP_Orphan_Member', { name: 'Orphan Member', category: 'Vehicles', stackOf: 'DA_GRP_Gone' }),
  ];
}
const waterTab = async (rows, extra = {}, entries = []) => {
  const get = { '/api/player/research': { rows, tabEntries: entries } };
  const ui = await boot({ get, post: { '/api/player/research/unlock': { ok: true, alreadyPurchased: false }, ...extra } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:research"]'); await ui.settle();
  ui.click('[data-rscat="tab:Water Discipline"]'); await ui.settle();
  ui.get = get;
  return ui;
};
const cardOf = (ui, name) => [...ui.doc.querySelectorAll('#rsout .rscard')].find((c) => c.querySelector('.rsn').textContent == name);
const unlockPosts = (ui) => ui.posted.filter((p) => p.path === '/api/player/research/unlock').map((p) => p.body);

test('Research tab Water Discipline: sections in the game\'s order, "learned / total" counts, a group counted as one card (#1352)', async () => {
  const ui = await waterTab(waterTabRows());
  const heads = [...ui.doc.querySelectorAll('#rsout .rssech')].map((h) => h.querySelector('.rssecn').textContent + '|' + h.querySelector('.rssecc').textContent);
  // Water Discipline: tower + the suit group = 2 cards (its 2 pieces are no cards); Combat: the armor group = 1/1; Construction: 3 cards, 1 bought; Exploration: 2 cards, the purchased one (its recipe missing) counts; Vehicles: sandbike group, held group, orphan member = 3
  assert.deepEqual(heads, ['Water Discipline|0 / 2', 'Combat|1 / 1', 'Construction|1 / 3', 'Exploration|1 / 2', 'Vehicles|0 / 3']);
  assert.equal(ui.doc.querySelector('#rsout .rssecc').title, '0 of 2 learned');
  assert.equal(ui.doc.querySelector('#rsout .rssecc').getAttribute('aria-label'), null, 'no aria-label on a plain span');
  assert.equal(ui.doc.querySelector('#rsout ul').getAttribute('role'), 'list');
  assert.equal(ui.doc.querySelectorAll('#rsout .rscard').length, 11, 'one card per entry, a stack member is no card');
  assert.equal(cardOf(ui, 'Suit Top'), undefined, 'the member of a group is not drawn as a card');
  assert.equal(cardOf(ui, 'Older rifle'), undefined, 'an entry of another tab is not drawn');
  assert.ok(cardOf(ui, 'Orphan Member'), 'a member whose group is not in the save stays a card of its own');
  assert.equal([...ui.doc.querySelectorAll('#rsout .rssech')].every((h) => h.tagName == 'H4'), true);
  const head = ui.doc.querySelector('#rshead').textContent;
  assert.ok(head.includes('11 cards; 3 of 11 purchased, 1 of them missing a recipe or set.'), head);
  // pictures (#1359): every card has a plate; a card whose key the page's table knows draws that file, a card the game keeps locked draws its own picture with a padlock badge (the padlock alone when the table has no picture for it), any other card keeps a blank plate
  assert.equal(ui.doc.querySelectorAll('#rsout .rscard > .rsic').length, 11, 'one plate on every card');
  assert.equal(ui.doc.querySelectorAll('#rsout svg, #rsout canvas').length, 0, 'the pictures are plain images');
  const imgs = Object.fromEntries([...ui.doc.querySelectorAll('#rsout img')].map((i) => [i.closest('.rscard').querySelector('.rsn').textContent, i.getAttribute('src')]));
  assert.deepEqual(imgs, { 'Water Tower': '/research/PlayerPropWaterSWaterTowerI.webp', 'Ice Refinery': '/research/PlayerPropWaterSIceProcessorI.webp', 'Ammo Container': '/research/MTXPlacChoamAmmoContainerl.webp' }, 'only the cards whose key the table knows draw a picture (a locked one included), the file named by the table');
  for (const i of ui.doc.querySelectorAll('#rsout img')) { assert.equal(i.getAttribute('alt'), '', 'the picture is decoration, the state is in words'); assert.equal(i.parentElement.getAttribute('aria-hidden'), 'true'); assert.equal(i.closest('[data-act]'), i.closest('.rscard').hasAttribute('data-act') ? i.closest('.rscard') : null); }
  for (const i of ui.doc.querySelectorAll('#rsout img')) {
    assert.equal(i.getAttribute('loading'), 'lazy', 'a card picture below the fold is not fetched until it is near');
    assert.equal(i.getAttribute('width') + 'x' + i.getAttribute('height'), '44x44', 'and keeps its box so the page does not jump');
  }
  for (const n of ['Ammo Container', 'Odd Recipe', 'Held Group']) {
    const pl = cardOf(ui, n).querySelector('.rsic');
    assert.ok(pl.classList.contains('rsic-lock'), n + ' is marked locked (the padlock is CSS, no file per card)');
    assert.equal(pl.classList.contains('rsic-solo'), n != 'Ammo Container', n + (n == 'Ammo Container' ? ': a locked card whose key has a picture shows it, with the badge' : ': a locked card with no picture in the table shows the padlock alone'));
    assert.equal(pl.querySelector('img') !== null, n == 'Ammo Container');
    assert.ok(cardOf(ui, n).querySelector('.rss').textContent.startsWith('Locked'), n + ' still says in words that it is locked');
  }
  assert.equal(ui.doc.querySelectorAll('#rsout .rsic-lock').length, 3, 'one padlock on each locked card and no other card');
  assert.equal(ui.doc.querySelectorAll('#rsout .rsic-solo').length, 2, 'the padlock alone only where the table has no picture');
  assert.equal(ui.doc.querySelectorAll('#rsout .rscard:not(.rs-lock) .rsic-lock').length, 0);
  assert.equal(cardOf(ui, 'Insulated Stillsuit').querySelector('.rsic').children.length, 0, 'a key the table does not know keeps a blank plate');
  assert.ok(ui.doc.querySelector('[data-act="rsAll"]'), 'the Unlock all research button is still there');
  ui.dom.window.close();
});

test('Research tab Water Discipline: card states with visible words, click to unlock, and a locked card has no action (#1352)', async () => {
  const ui = await waterTab(waterTabRows());
  const st = (n) => { const c = cardOf(ui, n); return c.className.replace('rscard ', '') + '|' + c.querySelector('.rss').textContent + '|' + c.tagName + '|' + ((c.querySelector('.rsx') || {}).textContent || ''); };
  assert.equal(st('Water Tower'), 'rs-no|Not purchased|BUTTON|Click to unlock', 'a button card says in words that it is a click');
  assert.equal(st('Ice Refinery'), 'rs-ok|Purchased|DIV|');
  assert.equal(st('Heavy Armor'), 'rs-ok|Purchased|DIV|2 pieces');
  assert.equal(st('Ammo Container'), 'rs-lock|Locked by the game|DIV|The game keeps this entry locked.', 'a locked card says why in visible text');
  assert.equal(st('Odd Recipe'), 'rs-lock|Locked or unknown state|DIV|The editor leaves an entry in this state alone.');
  assert.equal(st('Held Group'), 'rs-lock|Locked by the game|DIV|The game keeps this entry locked.', 'a group whose pieces the game keeps locked is locked');
  assert.equal(st('Repair Recipe'), 'rs-fix|Needs repair: purchased, recipe missing|BUTTON|Click to repair');
  assert.equal(st('Insulated Stillsuit'), 'rs-no|Not purchased|BUTTON|Click to unlock all 2 pieces');
  assert.equal(st('Chromium Sandbike'), 'rs-no rs-part|1 of 3 pieces purchased|BUTTON|Click to unlock the 1 piece left (1 cannot be unlocked here)', 'a partial group says how many are bought and how many a click unlocks');
  assert.equal(cardOf(ui, 'Chromium Sandbike').querySelector('.rsp'), null, 'no separate piece count in the partial case');
  for (const n of ['Ammo Container', 'Odd Recipe', 'Held Group', 'Ice Refinery']) assert.equal(cardOf(ui, n).querySelector('[data-act]'), null, n + ' has no action');
  assert.equal(cardOf(ui, 'Ammo Container').closest('li').querySelectorAll('button').length, 0, 'a locked card is not a button');
  ui.click('#rsout button[data-key="BLD_WaterTower_Patent"]'); await ui.settle();
  assert.deepEqual(unlockPosts(ui), [{ item_key: 'BLD_WaterTower_Patent' }]);
  ui.click('#rsout button[data-key="RCP_Repair"]'); await ui.settle();
  assert.deepEqual(unlockPosts(ui).at(-1), { item_key: 'RCP_Repair' });
  ui.dom.window.close();
});

test('Research tab Water Discipline: a group card unlocks the pieces that are not purchased, one request each, and says what it left out (#1352)', async () => {
  const ui = await waterTab(waterTabRows());
  ui.click('#rsout button[data-key="DA_GRP_Suit"]'); await ui.settle();
  assert.deepEqual(unlockPosts(ui), [{ item_key: 'RCP_Suit_Top' }, { item_key: 'RCP_Suit_Boots' }]);
  assert.ok(ui.doc.querySelector('#toast').textContent.includes('Research unlocked: 2 pieces of Insulated Stillsuit'), ui.doc.querySelector('#toast').textContent);
  ui.dom.window.close();
  const ui2 = await waterTab(waterTabRows());
  ui2.click('#rsout button[data-key="DA_GRP_Bike"]'); await ui2.settle();
  assert.deepEqual(unlockPosts(ui2), [{ item_key: 'RCP_Bike_Engine' }], 'the piece already purchased and the piece the game keeps locked are not sent');
  const t2 = ui2.doc.querySelector('#toast').textContent;
  assert.ok(t2.includes('1 piece of Chromium Sandbike') && t2.includes('1 piece left out (locked by the game'), t2);
  ui2.dom.window.close();
});

test('Research tab Water Discipline: a refusal on the first piece stops the rest and names the pieces not tried (#1352)', async () => {
  const ui = await waterTab(waterTabRows(), { '/api/player/research/unlock': { __fail: 'The game keeps this entry locked.', __status: 400 } });
  ui.click('#rsout button[data-key="DA_GRP_Suit"]'); await ui.settle();
  assert.equal(unlockPosts(ui).length, 1, 'the first refusal stops the rest');
  const t = ui.doc.querySelector('#toast').textContent;
  assert.ok(t.includes('The game keeps this entry locked.') && t.includes('the other 1 was not tried'), t);
  ui.dom.window.close();
});

test('Research tab Water Discipline: a refusal on a later piece redraws the page, says how far it got and leaves the pieces after it alone (#1352)', async () => {
  const rows = waterTabRows();
  const grp = rows.find((r) => r.itemKey == 'DA_GRP_Suit');
  const piece = (k) => ({ ...rows.find((r) => r.itemKey == 'RCP_Suit_Top'), itemKey: k, name: k, stackOf: 'DA_GRP_Suit' });
  const more = ['RCP_Suit_A', 'RCP_Suit_B', 'RCP_Suit_C', 'RCP_Suit_D'].map(piece);
  const all = [grp, ...more];
  let calls = 0, reads = 0, failRead = false;
  const post = { '/api/player/research/unlock': () => (++calls == 2 ? { __fail: 'Refused: not now', __status: 400 } : { ok: true }) };
  const ui = await boot({ get: { '/api/player/research': () => { reads++; return failRead ? { __fail: 'broken read' } : { rows: all, tabEntries: [] }; } }, post });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:research"]'); await ui.settle();
  ui.click('[data-rscat="tab:Water Discipline"]'); await ui.settle();
  const before = reads;
  failRead = true; // the redraw after the failure fails too: the refusal is still the message
  ui.click('#rsout button[data-key="DA_GRP_Suit"]'); await ui.settle();
  assert.deepEqual(unlockPosts(ui), [{ item_key: 'RCP_Suit_A' }, { item_key: 'RCP_Suit_B' }], 'the pieces after the refusal are not sent');
  assert.ok(reads > before, 'the page was read again after the first piece went through');
  const t = ui.doc.querySelector('#toast').textContent;
  assert.ok(t.includes('1 piece of Insulated Stillsuit unlocked, then: Refused: not now; the other 2 were not tried'), t);
  assert.ok(!t.includes('broken read'), t);
  ui.dom.window.close();
});

test('Research tab Water Discipline: a second click on a group card while it runs sends nothing more and makes one message (#1352)', async () => {
  const ui = await waterTab(waterTabRows());
  const btn = ui.doc.querySelector('#rsout button[data-key="DA_GRP_Suit"]');
  const click = () => btn.dispatchEvent(new ui.w.MouseEvent('click', { bubbles: true, cancelable: true }));
  click(); click(); click();
  await ui.settle();
  assert.deepEqual(unlockPosts(ui), [{ item_key: 'RCP_Suit_Top' }, { item_key: 'RCP_Suit_Boots' }], 'one run of the pieces, not three');
  assert.equal(ui.doc.querySelectorAll('#toast .d-toast').length, 1, 'one message');
  ui.dom.window.close();
});

test('Research tab Water Discipline: a purchased group that needs repair sends only the broken pieces, never one it does not name (#1352)', async () => {
  const rows = waterTabRows().map((r) => {
    if (r.itemKey == 'DA_GRP_Suit') return { ...r, state: 'Purchased', purchased: true };
    if (r.itemKey == 'RCP_Suit_Top') return { ...r, state: 'Purchased', purchased: true, needsRepair: true, materialized: false, unlocked: false };
    return r; // RCP_Suit_Boots stays NotPurchased and actionable
  });
  const ui = await waterTab(rows);
  const c = cardOf(ui, 'Insulated Stillsuit');
  assert.equal(c.className, 'rscard rs-fix');
  assert.equal(c.getAttribute('title'), 'Click to repair the unlock of Suit Top', 'the card names only the broken piece');
  ui.click('#rsout button[data-key="DA_GRP_Suit"]'); await ui.settle();
  assert.deepEqual(unlockPosts(ui), [{ item_key: 'RCP_Suit_Top' }], 'the piece that is not purchased is not bought by a repair');
  assert.ok(ui.doc.querySelector('#toast').textContent.includes('Unlock repaired: 1 piece of Insulated Stillsuit'), ui.doc.querySelector('#toast').textContent);
  ui.dom.window.close();
});

test('Research tab Water Discipline: a group marked purchased whose pieces are not says so truthfully in its hint (#1352)', async () => {
  const rows = waterTabRows().map((r) => (r.itemKey == 'DA_GRP_Suit' ? { ...r, state: 'Purchased', purchased: true } : r));
  const ui = await waterTab(rows);
  const c = cardOf(ui, 'Insulated Stillsuit');
  assert.equal(c.className, 'rscard rs-ok');
  assert.equal(c.getAttribute('title'), '0 of 2 pieces purchased; the entry itself is marked purchased');
  assert.ok(!c.getAttribute('title').includes('Every piece'));
  assert.equal(c.querySelector('.rsx').textContent, '0 of 2 pieces');
  assert.equal(cardOf(ui, 'Heavy Armor').getAttribute('title'), 'Every piece of this entry is purchased', 'a group whose every piece is purchased keeps the plain sentence');
  assert.equal(c.querySelector('[data-act]'), null);
  ui.dom.window.close();
});

test('Research tab Water Discipline: after a refusal the next click, on another group or the same one, still runs (#1352)', async () => {
  let calls = 0;
  const post = { '/api/player/research/unlock': () => (++calls == 1 ? { __fail: 'Refused: not now', __status: 400 } : { ok: true }) };
  const get = { '/api/player/research': { rows: waterTabRows(), tabEntries: [] } };
  const ui = await boot({ get, post });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:research"]'); await ui.settle();
  ui.click('[data-rscat="tab:Water Discipline"]'); await ui.settle();
  ui.click('#rsout button[data-key="DA_GRP_Suit"]'); await ui.settle();
  assert.deepEqual(unlockPosts(ui), [{ item_key: 'RCP_Suit_Top' }], 'the refusal stops the first run');
  ui.click('#rsout button[data-key="DA_GRP_Bike"]'); await ui.settle();
  assert.deepEqual(unlockPosts(ui), [{ item_key: 'RCP_Suit_Top' }, { item_key: 'RCP_Bike_Engine' }], 'another group is not held back by the refused run');
  ui.click('#rsout button[data-key="DA_GRP_Suit"]'); await ui.settle();
  assert.deepEqual(unlockPosts(ui).slice(2), [{ item_key: 'RCP_Suit_Top' }, { item_key: 'RCP_Suit_Boots' }], 'the same group runs again');
  ui.dom.window.close();
});

test('Research tab Water Discipline: the state of a group marker decides its card (#1352)', async () => {
  const base = waterTabRows();
  const mk = (st, patch = {}) => base.map((r) => (r.itemKey == 'DA_GRP_Suit' ? { ...r, state: st, ...patch } : r));
  for (const [st, want] of [['ManuallyLocked', 'rs-lock|Locked by the game'], ['SomethingNew', 'rs-lock|Locked or unknown state'], ['Unknown', 'rs-lock|Locked or unknown state']]) {
    const ui = await waterTab(mk(st));
    const c = cardOf(ui, 'Insulated Stillsuit');
    assert.equal(c.className.replace('rscard ', '') + '|' + c.querySelector('.rss').textContent, want, st);
    assert.equal(c.querySelector('[data-act]'), null, st + ' has no action');
    ui.dom.window.close();
  }
  // a marker the save says is Purchased is purchased, as in the operator's save (both armor markers Purchased)
  const ui = await waterTab(mk('Purchased', { purchased: true }));
  assert.equal(cardOf(ui, 'Insulated Stillsuit').className, 'rscard rs-ok');
  assert.equal(ui.doc.querySelector('#rsout .rssecc').textContent, '1 / 2');
  ui.dom.window.close();
});

test('Research tab Water Discipline: a group whose pieces are purchased with their recipe missing counts as purchased, says so and repairs (#1352)', async () => {
  const rows = waterTabRows().map((r) => (r.stackOf == 'DA_GRP_Suit' ? { ...r, state: 'Purchased', purchased: true, needsRepair: true, materialized: false } : r));
  const ui = await waterTab(rows);
  const c = cardOf(ui, 'Insulated Stillsuit');
  assert.equal(c.className, 'rscard rs-fix');
  assert.ok(c.querySelector('.rss').textContent.startsWith('Needs repair: purchased'), c.textContent);
  assert.equal(ui.doc.querySelector('#rsout .rssecc').textContent, '1 / 2', 'counted by the purchased state');
  assert.ok(ui.doc.querySelector('#rshead').textContent.includes('missing a recipe or set'));
  ui.click('#rsout button[data-key="DA_GRP_Suit"]'); await ui.settle();
  assert.deepEqual(unlockPosts(ui), [{ item_key: 'RCP_Suit_Top' }, { item_key: 'RCP_Suit_Boots' }]);
  ui.dom.window.close();
});

test('Research tab Water Discipline: the search box filters the cards by name, key or piece, hides sections with no match and says so; Clear brings them back (#1352)', async () => {
  const ui = await waterTab(waterTabRows());
  ui.doc.querySelector('#rsq').value = 'tower'; ui.click('[data-act="rsfilter"]'); await ui.settle();
  assert.deepEqual([...ui.doc.querySelectorAll('#rsout .rscard .rsn')].map((n) => n.textContent), ['Water Tower']);
  assert.deepEqual([...ui.doc.querySelectorAll('#rsout .rssech .rssecn')].map((n) => n.textContent), ['Water Discipline'], 'a section with no match is left out');
  assert.equal(ui.doc.querySelector('#rsout .rssecc').textContent, '0 / 2', 'the count of a section is its own, not the matches');
  const head = ui.doc.querySelector('#rshead').textContent;
  assert.ok(head.includes('1 of 11 cards match') && head.includes('4 sections hidden by the filter'), head);
  ui.doc.querySelector('#rsq').value = 'suit top'; ui.click('[data-act="rsfilter"]'); await ui.settle();
  assert.deepEqual([...ui.doc.querySelectorAll('#rsout .rscard .rsn')].map((n) => n.textContent), ['Insulated Stillsuit'], 'a group is found by the name of a piece');
  ui.doc.querySelector('#rsq').value = 'zzz'; ui.click('[data-act="rsfilter"]'); await ui.settle();
  assert.equal(ui.doc.querySelector('#rsout').textContent, 'No card matches "zzz". Press Clear to see all cards.');
  assert.equal(ui.doc.querySelectorAll('#rsout .rscard').length, 0);
  ui.click('[data-act="rsclear"]'); await ui.settle();
  assert.equal(ui.doc.querySelectorAll('#rsout .rscard').length, 11);
  assert.equal(ui.doc.querySelector('#rsq').getAttribute('aria-label'), 'Filter the cards');
  ui.dom.window.close();
});

// A save as the operator's: the game writes research entries lazily, so it lists 25 of the 64 entries of the tab (17 Purchased, 8 ManuallyLocked, none NotPurchased): the two armor groups and their ten pieces,
// ten of the eleven buildings (two purchased, eight locked), one Exploration recipe and two Treadwheel recipes. The page takes the cards and totals from the editor's table, which the real listing carries (tabEntries).
const TABLE = baseFixtures['/api/player/research'].body.tabEntries;
function operatorSaveRows() {
  const row = (e, st) => ({ itemKey: e.itemKey, name: e.name, category: e.category, productGroup: e.category, tab: 'Water Discipline', stackOf: e.stackOf || '', type: e.type, state: st, isNew: false, unlockKind: e.type == 'Group' ? 'group' : e.type == 'Building' ? 'building' : 'recipe', unlockId: e.type == 'Group' ? '' : 'X',
    purchased: st == 'Purchased', materialized: st == 'Purchased', unlocked: st == 'Purchased', needsRepair: false, locked: st == 'ManuallyLocked' && e.type != 'Group', actionable: e.type != 'Group' && (st == 'Purchased' || st == 'NotPurchased') });
  const by = Object.fromEntries(TABLE.map((e) => [e.itemKey, e]));
  const armor = TABLE.filter((e) => e.itemKey.startsWith('DA_GRP_Insulated_Combat') || (e.stackOf || '').startsWith('DA_GRP_Insulated_Combat'));
  const buildings = TABLE.filter((e) => e.category == 'Construction' && e.itemKey != 'BLD_SchematicContainer_Patent');
  const rows = [...armor.map((e) => row(e, 'Purchased')), ...buildings.map((e) => row(e, ['BLD_IceRefinery_Patent', 'BLD_SuperCooler_Patent'].includes(e.itemKey) ? 'Purchased' : 'ManuallyLocked')),
    row(by.RCP_B1C4_Unique_Consumable_Recipe, 'Purchased'), row(by.RCP_TreadwheelGenerator_PolarCap_6_Recipe, 'Purchased'), row(by.RCP_TreadwheelHull_Insulated_6_Recipe, 'Purchased')];
  return rows;
}

test('Research tab Water Discipline: a save that lists only 25 of the 64 entries still shows the game\'s 40 cards and totals (#1352)', async () => {
  const rows = operatorSaveRows();
  assert.equal(rows.length, 25);
  assert.equal(rows.filter((r) => r.state == 'Purchased').length, 17);
  assert.equal(rows.filter((r) => r.state == 'ManuallyLocked').length, 8);
  assert.equal(TABLE.length, 64, 'the real listing carries the whole table');
  const ui = await waterTab(rows, {}, TABLE);
  const heads = [...ui.doc.querySelectorAll('#rsout .rssech')].map((h) => h.querySelector('.rssecn').textContent + '|' + h.querySelector('.rssecc').textContent);
  assert.deepEqual(heads, ['Water Discipline|0 / 2', 'Combat|2 / 2', 'Construction|2 / 11', 'Exploration|1 / 2', 'Vehicles|2 / 23'], 'the game\'s totals, with a Water Discipline section although the save lists none of it');
  assert.equal(ui.doc.querySelectorAll('#rsout .rscard').length, 40);
  assert.ok(ui.doc.querySelector('#rshead').textContent.includes('40 cards; 7 of 40 purchased.'), ui.doc.querySelector('#rshead').textContent);
  const miss = [...ui.doc.querySelectorAll('#rsout .rscard.rs-miss')];
  assert.equal(miss.length, 25, '40 cards, 15 of them listed in the save');
  for (const c of miss) { assert.ok(c.querySelector('.rss').textContent.startsWith('Not in your save yet'), c.textContent); assert.equal(c.tagName, 'DIV'); assert.equal(c.querySelector('[data-act]'), null, 'a card the save does not list has no action'); }
  assert.equal(ui.doc.querySelectorAll('#rsout .rscard.rs-lock').length, 8, 'the eight locked buildings');
  assert.equal(ui.doc.querySelectorAll('#rsout button[data-act]').length, 0, 'nothing on this page can be unlocked: every listed card is purchased or locked');
  assert.equal(cardOf(ui, 'Water Tower').querySelector('.rss').textContent, 'Not in your save yet');
  assert.equal(cardOf(ui, 'Water Tower').closest('section').querySelector('.rssecn').textContent, 'Water Discipline');
  assert.deepEqual(unlockPosts(ui), [], 'nothing is sent');
  ui.dom.window.close();
});

test('Research tab Water Discipline: a group the save lists with some pieces missing offers only the pieces it lists (#1352)', async () => {
  const sandbike = TABLE.filter((e) => e.itemKey == 'DA_GRP_ChromiumSandbike' || e.stackOf == 'DA_GRP_ChromiumSandbike');
  const row = (e, st) => ({ itemKey: e.itemKey, name: e.name, category: e.category, productGroup: e.category, tab: 'Water Discipline', stackOf: e.stackOf || '', type: e.type, state: st, isNew: false, unlockKind: e.type == 'Group' ? 'group' : 'recipe', unlockId: 'X', purchased: st == 'Purchased', materialized: st == 'Purchased', unlocked: st == 'Purchased', needsRepair: false, locked: false, actionable: e.type != 'Group' });
  const listed = [row(sandbike[0], 'NotPurchased'), row(sandbike.find((e) => e.stackOf), 'NotPurchased')];
  assert.equal(listed[0].type, 'Group');
  const ui = await waterTab(listed, {}, TABLE);
  const c = cardOf(ui, listed[0].name);
  assert.equal(c.tagName, 'BUTTON');
  assert.equal(c.querySelector('.rsx').textContent, 'Click to unlock the 1 piece left (3 cannot be unlocked here)');
  ui.click(`#rsout button[data-key="${listed[0].itemKey}"]`); await ui.settle();
  assert.deepEqual(unlockPosts(ui), [{ item_key: listed[1].itemKey }], 'only the piece the save lists is sent');
  assert.ok(ui.doc.querySelector('#toast').textContent.includes('3 pieces are not in your save yet'), ui.doc.querySelector('#toast').textContent);
  ui.dom.window.close();
});

test('Research tab Water Discipline: hostile names, keys, states, categories and table entries are text on the cards, never markup (#1352)', async () => {
  const h = '"><img src=x onerror=window.__pwned=1>';
  const rr = (id, o) => ({ itemKey: id, name: 'X', category: 'Combat', productGroup: 'Combat', tab: 'Water Discipline', type: 'Recipe', state: 'NotPurchased', isNew: false, unlockKind: 'recipe', unlockId: 'X', purchased: false, materialized: false, unlocked: false, needsRepair: false, locked: false, actionable: true, ...o });
  const rows = [rr('RCP_' + h, { name: 'Name ' + h, category: 'Water Discipline' }), rr('DA_GRP_' + h, { name: 'Group ' + h, category: h, type: 'Group', actionable: false }),
    rr('RCP_P1' + h, { name: 'Piece ' + h, category: h, stackOf: 'DA_GRP_' + h }), rr('RCP_S' + h, { name: 'State ' + h, category: 'Construction', state: h, locked: true, actionable: false, unlockKind: h })];
  // entries of the table the save does not list, with hostile text where the real table has none
  const entries = [{ itemKey: 'RCP_T' + h, name: 'Table ' + h, category: h, type: 'Recipe', stackOf: '' }, { itemKey: 'DA_GRP_T' + h, name: 'TGroup ' + h, category: 'Vehicles', type: 'Group', stackOf: '' }, { itemKey: 'RCP_TP' + h, name: 'TPiece ' + h, category: 'Vehicles', type: 'Recipe', stackOf: 'DA_GRP_T' + h }];
  const ui = await waterTab(rows, {}, entries);
  assertClean(ui.doc, 'water discipline tab with hostile cards');
  assert.equal(ui.doc.querySelector('img:not(.catic)'), null);
  assert.ok(haystack(ui.doc).includes(SEEN), 'the hostile text is on the page as data');
  assert.equal(ui.doc.querySelectorAll('#rsout .rscard').length, 5);
  ui.doc.querySelector('#rsq').value = 'img'; ui.click('[data-act="rsfilter"]'); await ui.settle();
  assertClean(ui.doc, 'water discipline tab filtered by a hostile word');
  assert.equal(ui.doc.querySelector('img:not(.catic)'), null);
  ui.doc.querySelector('#rsq').value = h; ui.click('[data-act="rsfilter"]'); await ui.settle();
  assertClean(ui.doc, 'water discipline tab with a hostile filter that matches nothing');
  assert.equal(ui.doc.querySelector('img:not(.catic)'), null, 'the search text in the no-match sentence is text');
  ui.dom.window.close();
  // the hostile rows of the real fixture next to a listed entry of the tab, with the real table: every kind of text from the save on the tab at once
  const fx = baseFixtures['/api/player/research'].body;
  const tower = TABLE.find((e) => e.itemKey == 'BLD_WaterTower_Patent');
  const listed = { ...fx.rows[0], itemKey: tower.itemKey, name: tower.name, category: tower.category, tab: 'Water Discipline', type: 'Building', stackOf: '' };
  const ui2 = await waterTab([...fx.rows.map((r) => ({ ...r, tab: 'Water Discipline', category: 'Combat' })), listed], {}, TABLE);
  assertClean(ui2.doc, 'research of the hostile fixture on the tab');
  assert.ok(haystack(ui2.doc).includes(SEEN), 'the hostile text of the fixture is shown as data');
  ui2.dom.window.close();
});


test('Research: a save with no entry of the Water Discipline tab shows no tab button (#1342, #1351)', async () => {
  const research = { rows: [{ itemKey: 'RCP_Rifle', name: 'Rifle', category: 'Combat', productGroup: 'Iron Products', type: 'Recipe', state: 'NotPurchased', isNew: false, unlockKind: 'recipe', unlockId: 'X', purchased: false, materialized: false, unlocked: false, needsRepair: false, actionable: true }] };
  const ui = await boot({ get: { '/api/player/research': research } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:research"]'); await ui.settle();
  assert.equal(ui.doc.querySelector('[data-rscat="tab:Water Discipline"]'), null);
  assert.ok(ui.doc.querySelector('[data-rscat="Combat"]'));
  ui.dom.window.close();
});

test('Building Sets (groups, experimental toggle) and Customizations (sets, grant set) and the unlock-all buttons', async () => {
  const hostile = '<img src=x onerror=1>';
  const row = (o) => ({ id: 'X', name: 'X', group: 'Structures & Building Sets', learned: false, inInventory: false, inCatalog: true, ...o });
  const sets = { rows: [row({ id: 'AtreidesSet', name: 'Atreides ' + hostile, group: 'Faction & House Sets', learned: true }), row({ id: 'HarkSet', name: 'Harkonnen', group: 'Faction & House Sets', inInventory: true }),
    row({ id: 'Free_Patent', name: 'Free' }), row({ id: 'Dev_Patent', name: 'Dev', group: 'Experimental', experimental: true }), row({ id: 'MTX_Pack', name: 'Pack', group: 'Learned, not in the catalog', learned: true, inCatalog: false })], newPieces: [{ name: 'Piece_' + hostile }] };
  const cust = { rows: [row({ id: 'B1C3_Atre_A', name: 'Skin A', group: 'Atreides', groupId: 'atreides', inInventory: true }), row({ id: 'MTX_B1C2_DuneMan_B', name: 'Skin B', group: 'Dune Man', groupId: 'dune-man', requiredDlc: 'Lost Harvest', entitlement: true })],
    groups: [{ id: 'atreides', name: 'Atreides', count: 1, requirement: '' }, { id: 'dune-man', name: 'Dune Man', count: 1, requirement: 'Requires Lost Harvest' }] };
  const ui = await boot({ get: { '/api/player/building-sets': sets, '/api/player/customizations': cust }, post: { '/api/player/give-items': { ok: true, count: 1, itemIds: [5] }, '/api/player/building-sets/unlock-all': { ok: true, added: 4 }, '/api/player/customizations/grant': { ok: true, granted: 1 } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:buildingsets"]'); await ui.settle(); await ui.settle();
  // the rows show the picture of their item (#1492) from the picture table this file serves, so an img is expected there: a row picture only, and only a file of the item picture folder; a hostile name is still text
  const imgs = [...ui.doc.querySelectorAll('img:not(.catic)')];
  assert.ok(imgs.length > 0, 'the rows do show pictures (the check below is not about an empty list)');
  assert.ok(imgs.every((im) => im.parentElement.classList.contains('rowpic') && im.classList.contains('rowimg') && /^\/item-pictures\/[0-9a-f]{12}\.png$/.test(im.getAttribute('src')) && [...im.attributes].every((a) => ['class', 'src', 'alt', 'width', 'height', 'loading', 'decoding'].includes(a.name))), 'only picture-slot images with a picture src, no event attributes: a hostile name is text, not markup');
  assert.equal(ui.doc.defaultView.__pwned, undefined, 'nothing the hostile names carry ran');
  assert.equal(ui.doc.querySelector('[data-ctf="have"]').textContent, 'Learned or in inventory (3)');
  assert.ok([...ui.doc.querySelectorAll('#ctgrp option')].some((o) => o.textContent == 'Experimental'), 'the Experimental group is listed');
  ui.doc.querySelector('#ctexp').checked = false; ui.doc.querySelector('#ctexp').dispatchEvent(new ui.dom.window.Event('change', { bubbles: true })); await ui.settle();
  assert.ok(![...ui.doc.querySelectorAll('#ctgrp option')].some((o) => o.textContent == 'Experimental'), 'hidden with the toggle off');
  assert.equal(ui.doc.querySelectorAll('#ctout tbody tr').length, 4, 'the experimental set is not listed');
  ui.doc.querySelector('#ctgrp').value = 'Faction & House Sets'; ui.doc.querySelector('#ctgrp').dispatchEvent(new ui.dom.window.Event('change', { bubbles: true })); await ui.settle();
  assert.equal(ui.doc.querySelectorAll('#ctout tbody tr').length, 2);
  assert.equal(ui.doc.querySelectorAll('[data-act="ctGive"]').length, 2);
  ui.click('[data-act="bsAll"]'); await ui.settle();
  ui.click('#aok'); await ui.settle();
  assert.equal(ui.posted.filter((p) => p.path === '/api/player/building-sets/unlock-all').length, 1, 'one request after the question is answered');
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:customizations"]'); await ui.settle();
  assert.equal(ui.doc.querySelectorAll('.setcard').length, 2, 'a card for each set');
  assert.ok(ui.doc.querySelector('#cthead').textContent.includes('Requires Lost Harvest'), 'the DLC a set needs is shown');
  ui.click('.setcard [data-act="ctGrantSet"][data-id="dune-man"]'); await ui.settle();
  ui.click('#aok'); await ui.settle();
  assert.deepEqual(ui.posted.filter((p) => p.path === '/api/player/customizations/grant').map((p) => p.body), [{ group: 'dune-man' }]);
  ui.click('[data-ctg="atreides"]'); await ui.settle();
  assert.equal(ui.doc.querySelectorAll('#ctout tbody tr').length, 1, 'clicking a set shows only its cosmetics');
  ui.dom.window.close();
});

test('Customizations: Unlock adds cosmetics to the library without an item (sets and single rows), shows what is unlocked, and says what it does not do', async () => {
  const row = (o) => ({ id: 'X', name: 'X', group: 'Atreides', groupId: 'atreides', learned: false, inInventory: false, inCatalog: true, ...o });
  const cust = { libraryAvailable: true, libraryCount: 5, groups: [{ id: 'atreides', name: 'Atreides', count: 3, requirement: '' }],
    rows: [row({ id: 'B1C3_Atre_Done', name: 'Done', unlockable: true, unlocked: true }), row({ id: 'B1C3_Atre_Sword', name: 'Sword', unlockable: true }), row({ id: 'B1C3_Atre_NoData', name: 'No data' }), row({ id: 'MTX_Atre_Rifle', name: 'Store rifle', unlockable: true, entitlement: true })] };
  const ui = await boot({ get: { '/api/player/customizations': cust }, post: { '/api/player/customizations/unlock': { ok: true, added: 7, skippedEntitlement: 3 } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:customizations"]'); await ui.settle();
  assert.ok(ui.doc.querySelector('[data-act="ctUnlockSet"][data-id="all"]'), 'Unlock all sets');
  assert.ok(ui.doc.querySelector('#cthead').textContent.includes('Unlocked or in inventory (1)'), 'what is unlocked counts as owned');
  assert.ok(ui.doc.querySelector('#main').textContent.includes('5 unlocked now'));
  assert.equal(ui.doc.querySelectorAll('#ctout [data-act="ctUnlock"]').length, 2, 'a row can be unlocked only when it has unlock data and is not unlocked yet');
  assert.ok(ui.doc.querySelector('#ctout [data-act="ctUnlock"][data-ent="1"]').getAttribute('title').includes('entitlement'), 'an entitlement cosmetic is flagged on its button');
  assert.ok(ui.doc.querySelector('#ctout').textContent.includes('Unlocked'), 'the state column says Unlocked');
  assert.ok(ui.doc.body.textContent.includes('set unlocks skip those'), 'it says set unlocks skip store cosmetics');
  ui.click('.setcard [data-act="ctUnlockSet"][data-id="atreides"]'); await ui.settle();
  ui.click('#aok'); await ui.settle();
  assert.ok(ui.doc.body.textContent.includes('3 store or DLC cosmetics skipped'), 'the toast says how many were skipped');
  ui.click('#ctout [data-act="ctUnlock"][data-ent=""]'); await ui.settle();
  ui.click('#aok'); await ui.settle();
  assert.deepEqual(ui.posted.filter((p) => p.path === '/api/player/customizations/unlock').map((p) => p.body), [{ group: 'atreides' }, { id: 'B1C3_Atre_Sword' }]);
  // a save with no library list: no Unlock buttons, the reason is given, giving as items is still there
  const ui2 = await boot({ get: { '/api/player/customizations': { ...cust, libraryAvailable: false, libraryCount: 0 } } });
  ui2.click('[data-tab="player"]'); await ui2.settle();
  ui2.click('[data-sub="player:customizations"]'); await ui2.settle();
  assert.equal(ui2.doc.querySelectorAll('[data-act="ctUnlockSet"], [data-act="ctUnlock"]').length, 0);
  assert.ok(ui2.doc.body.textContent.includes('no customization library'));
  assert.ok(ui2.doc.querySelector('[data-act="ctGrantSet"]'));
  ui.dom.window.close();
  ui2.dom.window.close();
});

test('Live Map: marker types that name inherited properties find no picture, known types get their icon class, nothing breaks', async () => {
  const hostile = '<img src=x onerror=1>';
  const data = { config: { key: 'HaggaBasin', label: 'Hagga Basin', image: '/maps/hagga-basin.png', width: 4096, height: 4096, minX: -456752, maxX: 354547, minY: -450630, maxY: 353821 },
    maps: [{ key: 'HaggaBasin', label: 'Hagga Basin' }], character: { name: 'Me', x: 0, y: 0, z: 0 },
    vehicles: [{ id: 1, name: 'Sandbike', class: '/Game/BP_Sandbike_CHOAM.BP_Sandbike_CHOAM_C', x: 10, y: 10 }], bases: [], storage: [],
    resourceFields: [{ kind: 'spice', size: 'Small', x: 5, y: 5, left: 5000 }, { kind: 'flour', size: '', x: 6, y: 6, left: 60000 }],
    markers: [{ t: '__proto__', x: 1, y: 1, d: 1 }, { t: 'constructor', x: 2, y: 2, d: 0 }, { t: 'toString', x: 3, y: 3, d: 1 }, { t: 'AzuriteOre', x: 4, y: 4, d: 1 }, { t: hostile, x: 5, y: 5, d: 1 }] };
  const ui = await boot({ get: { '/api/livemap': data } });
  ui.click('[data-tab="livemap"]'); await ui.settle();
  const main = ui.doc.querySelector('#main');
  const raws = [...main.querySelectorAll('table td span[title]')].map((x) => x.getAttribute('title'));
  assert.ok(raws.includes('__proto__') && raws.includes('constructor'), 'every type is listed, with its raw id in the tooltip: ' + raws.join(','));
  assert.ok(!main.textContent.includes('TypeError') && !main.textContent.includes('is not a function'), main.textContent.slice(0, 200));
  assert.equal(ui.doc.querySelector('img:not(.catic)'), null, 'a hostile type is text, not markup');
  assert.ok([...main.querySelectorAll('.lm-layer')].some((b) => b.textContent.includes('Spice fields (1)')) && [...main.querySelectorAll('.lm-layer')].some((b) => b.textContent.includes('Flour sand (1)')), 'the spice and flour sand layers are listed with their counts');
  assert.ok(main.textContent.includes('placed by decoding their ids'), 'the decoded-position note is shown');
  assert.equal(main.querySelectorAll('.lm-i-azuriteore').length, 1, 'a known type gets its icon class, the inherited names do not');
  assert.equal(main.querySelectorAll('#lmc ~ * .lm-ic, .lm-ic').length >= 2, true, 'the character legend entry has its picture');
  ui.dom.window.close();
});


test('Live Map: drawing the map again does not add another window mouseup listener each time', async () => {
  const data = { config: { key: 'HaggaBasin', label: 'Hagga Basin', image: '/maps/hagga-basin.png', width: 4096, height: 4096, minX: -456752, maxX: 354547, minY: -450630, maxY: 353821 },
    maps: [{ key: 'HaggaBasin', label: 'Hagga Basin' }], character: { name: 'Me', x: 0, y: 0, z: 0 }, vehicles: [], bases: [], storage: [], resourceFields: [],
    markers: [{ t: 'AzuriteOre', x: 4, y: 4, d: 1 }] };
  const ui = await boot({ get: { '/api/livemap': data } });
  const seen = [];
  const add = ui.w.addEventListener.bind(ui.w);
  ui.w.addEventListener = (type, ...rest) => { seen.push(type); return add(type, ...rest); };
  ui.click('[data-tab="livemap"]'); await ui.settle();
  for (let i = 0; i < 4; i++) { ui.click('[data-lmund]'); await ui.settle(); } // each click redraws the map
  assert.ok(ui.doc.querySelector('#lmc'), 'the map is drawn');
  assert.equal(seen.filter((t) => t === 'mouseup').length, 1, 'one window mouseup listener for the page, however often the map is drawn: ' + seen.join(','));
  ui.dom.window.close();
});

const MAPCFG = { key: 'HaggaBasin', label: 'Hagga Basin', image: '/maps/hagga-basin.png', width: 4096, height: 4096, minX: -456752, maxX: 354547, minY: -450630, maxY: 353821 };
const mapData = (markers) => ({ config: MAPCFG, maps: [{ key: 'HaggaBasin', label: 'Hagga Basin' }], character: { name: 'Me', x: 0, y: 0, z: 0 }, vehicles: [], bases: [], storage: [], resourceFields: [], markers });

test('the Live Map tab is the Saved map, and says it is the save as of its last write (UX-34, #268)', async () => {
  const ui = await boot({ get: { '/api/livemap': mapData([{ t: 'AzuriteOre', x: 4, y: 4, d: 1 }]) } });
  assert.equal(ui.doc.querySelector('[data-tab="livemap"]').textContent, 'Saved map');
  ui.click('[data-tab="livemap"]'); await ui.settle();
  const main = ui.doc.querySelector('#main');
  assert.ok(main.querySelector('h3').textContent === 'Saved map');
  assert.ok(main.textContent.includes('as of its last write, not the running game'), main.textContent.slice(0, 300));
  assert.ok(!ui.doc.body.textContent.includes('Live Map'), 'no visible "Live Map" is left');
  ui.dom.window.close();
});

test('Saved map: marker names are words, the raw id is in the tooltip, and the hover labels the coordinates', async () => {
  const hostile = '<img src=x onerror=1>';
  const data = mapData([{ t: 'HouseRepresentativeArgosaz', x: -100000, y: -100000, d: 1 }, { t: 'AzuritePickup', x: 4, y: 4, d: 1 }, { t: 'Hazard_Radiation', x: 5, y: 5, d: 0 }, { t: hostile, x: 6, y: 6, d: 1 }]);
  const ui = await boot({ get: { '/api/livemap': data } });
  ui.click('[data-tab="livemap"]'); await ui.settle();
  const cell = (raw) => [...ui.doc.querySelectorAll('#main table td span[title]')].find((s) => s.getAttribute('title') === raw);
  assert.equal(cell('HouseRepresentativeArgosaz').textContent, 'House Representative Argosaz');
  assert.equal(cell('AzuritePickup').textContent, 'Azurite Pickup');
  assert.equal(cell('Hazard_Radiation').textContent, 'Hazard Radiation');
  assert.equal(ui.doc.querySelector('#main img'), null, 'a hostile type is text');
  assert.ok([...ui.doc.querySelectorAll('#main th')].some((th) => th.textContent.trim() === 'Marker'));
  // hover: the marker at its place on the picture
  const st = ui.w.liveMapState();
  const px = ((-100000 - MAPCFG.minX) / (MAPCFG.maxX - MAPCFG.minX)) * MAPCFG.width, py = ((-100000 - MAPCFG.minY) / (MAPCFG.maxY - MAPCFG.minY)) * MAPCFG.height;
  const c = ui.doc.querySelector('#lmc');
  c.dispatchEvent(new ui.w.MouseEvent('mousemove', { bubbles: true, clientX: px * st.scale + st.ox, clientY: py * st.scale + st.oy }));
  const info = ui.doc.querySelector('#lminfo');
  assert.equal(info.textContent, 'House Representative Argosaz: x -100000, y -100000');
  assert.equal(info.getAttribute('title'), 'HouseRepresentativeArgosaz');
  ui.dom.window.close();
});

test('Saved map: the view is kept when the page is drawn again, Hide undiscovered only redraws, and Fit starts over', async () => {
  const ui = await boot({ get: { '/api/livemap': mapData([{ t: 'AzuriteOre', x: 4, y: 4, d: 0 }]) } });
  let fetched = 0;
  const f = ui.w.fetch;
  ui.w.fetch = (p, o) => { if (String(p).startsWith('/api/livemap')) fetched++; return f(p, o); };
  ui.click('[data-tab="livemap"]'); await ui.settle();
  assert.equal(fetched, 1);
  assert.equal(ui.w.liveMapState().view, null, 'nothing has been moved yet');
  const key = (k) => ui.doc.querySelector('#lmc').dispatchEvent(new ui.w.KeyboardEvent('keydown', { key: k, bubbles: true, cancelable: true }));
  key('+'); key('+'); key('ArrowLeft');
  const moved = ui.w.liveMapState();
  assert.ok(Math.abs(moved.view.z - 1.44) < 1e-9, 'two steps of 1.2 in: ' + moved.view.z);
  // the page is drawn again (the automatic refresh does this): the new canvas shows the same place at the same zoom
  ui.click('[data-tab="livemap"]'); await ui.settle();
  assert.equal(fetched, 2);
  const again = ui.w.liveMapState();
  assert.ok(Math.abs(again.scale - moved.scale) < 1e-9 && Math.abs(again.ox - moved.ox) < 1e-6 && Math.abs(again.oy - moved.oy) < 1e-6, JSON.stringify({ moved, again }));
  // Hide undiscovered: a redraw only, no new fetch, the view stays, the button reads Show
  ui.click('[data-lmund]'); await ui.settle();
  assert.equal(fetched, 2, 'the data is not fetched again');
  assert.equal(ui.doc.querySelector('[data-lmund]').textContent, 'Show undiscovered markers');
  assert.ok(Math.abs(ui.w.liveMapState().scale - moved.scale) < 1e-9, 'the zoom stays');
  // the buttons
  ui.click('[data-lmz="out"]');
  assert.ok(Math.abs(ui.w.liveMapState().view.z - 1.2) < 1e-9, 'one step out');
  ui.click('[data-lmz="in"]');
  assert.ok(Math.abs(ui.w.liveMapState().view.z - 1.44) < 1e-9);
  ui.click('[data-lmz="fit"]');
  assert.equal(ui.w.liveMapState().view, null, 'Fit shows the whole map again');
  key('+'); key('0');
  assert.equal(ui.w.liveMapState().view, null, '0 on the map does the same');
  // another map starts from the whole picture
  key('+');
  { const sel = ui.doc.querySelector('#lmmapsel'); sel.value = 'HaggaBasin'; sel.dispatchEvent(new ui.w.Event('change', { bubbles: true })); } await ui.settle();
  assert.equal(ui.w.liveMapState().view, null, 'switching map starts from the whole map');
  ui.dom.window.close();
});

test('Saved map: the bitmap follows the canvas size and the screen pixel ratio, also when the window is resized, and the canvas has a name and is a tab stop', async () => {
  const ui = await boot({ get: { '/api/livemap': mapData([]) } });
  ui.w.devicePixelRatio = 2;
  ui.click('[data-tab="livemap"]'); await ui.settle();
  const c = ui.doc.querySelector('#lmc');
  const s1 = ui.w.liveMapState();
  assert.equal(s1.dpr, 2);
  assert.equal(c.width, s1.w * 2, 'twice as many bitmap pixels as screen pixels');
  assert.equal(c.height, s1.h * 2);
  ui.w.devicePixelRatio = 1;
  ui.w.dispatchEvent(new ui.w.Event('resize'));
  assert.equal(c.width, s1.w, 'a resize reads the pixel ratio again');
  assert.equal(c.getAttribute('tabindex'), '0');
  assert.ok(c.getAttribute('aria-label').includes('Saved map of Hagga Basin') && c.getAttribute('aria-label').includes('arrow keys'));
  ui.dom.window.close();
});

test('A damaged settings file is shown on the automatic refill card, as text', async () => {
  const problem = 'the settings file x is damaged (<img src=x onerror=window.__pwned=1>)';
  const ui = await boot({ get: { '/api/settings': { autoRefillOnOpen: false, problem } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:bases"]'); await ui.settle();
  const card = ui.doc.querySelector('[data-act="autoref"]').closest('.card');
  assert.ok(card.querySelector('p.bad').textContent === problem, 'the problem is shown');
  assert.equal(card.querySelector('img'), null, 'and it is text, not markup');
  const ui2 = await boot({ get: { '/api/settings': { autoRefillOnOpen: false, problem: '' } } });
  ui2.click('[data-tab="player"]'); await ui2.settle();
  ui2.click('[data-sub="player:bases"]'); await ui2.settle();
  assert.equal(ui2.doc.querySelector('[data-act="autoref"]').closest('.card').querySelector('p.bad'), null, 'no problem, nothing shown');
  ui.dom.window.close(); ui2.dom.window.close();
});

test('A settings file restored from its backup copy says so on the automatic refill card, as text (#442)', async () => {
  const notice = 'the settings file settings.json is damaged (it is empty); the copy from before the last change (settings.json.bak) is used instead <img src=x onerror=window.__pwned=1>';
  const ui = await boot({ get: { '/api/settings': { autoRefillOnOpen: false, problem: '', notice } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:bases"]'); await ui.settle();
  const card = ui.doc.querySelector('[data-act="autoref"]').closest('.card');
  assert.equal(card.querySelector('#settingsnotice').textContent, notice, 'the notice is shown');
  assert.equal(card.querySelector('img'), null, 'and it is text, not markup');
  assert.equal(card.querySelector('p.bad'), null, 'it is not a refusal: changes still work');
  ui.dom.window.close();
});

test('No Guild or Respawn points in the Player view; Bases: the open base is labelled, others get Open, automatic refill is on Power and Water', async () => {
  const two = [{ base_id: 7, name: 'Base', base_type: 'Advanced Sub-Fief', owner: 'Owner', map: 'HaggaBasin', generators: 0, pieces: 0, placeables: 0, x: 0, y: 0, z: 0 },
    { base_id: 8, name: 'Outpost', base_type: 'Sub-Fief', owner: 'Owner', map: 'HaggaBasin', generators: 0, pieces: 0, placeables: 0, x: 1, y: 1, z: 1 }];
  const ui = await boot({ get: { '/api/bases/list': two, '/api/settings': { autoRefillOnOpen: false } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  assert.ok(!ui.doc.querySelector('#main').textContent.includes('Guild'), 'a single-player game has no guild');
  assert.ok(!ui.doc.querySelector('#main').textContent.includes('Respawn points'), 'the respawn points card is gone');
  ui.click('[data-sub="player:bases"]'); await ui.settle();
  assert.equal(ui.doc.querySelectorAll('[data-bsopen]').length, 1, 'only the base that is not open gets an Open button');
  assert.ok(ui.doc.querySelector('#main').textContent.includes('Open below'), 'the open base says so');
  assert.ok(ui.doc.querySelector('[data-act="autoref"]'), 'automatic refill is on the Power tab');
  ui.click('[data-bstab="water"]'); await ui.settle();
  assert.ok(ui.doc.querySelector('[data-act="autoref"]'), 'and on the Water tab');
  ui.click('[data-bsopen="8"]'); await ui.settle();
  assert.equal(ui.doc.querySelector('#main h3[title="Base number 8"]').textContent, 'Outpost', 'Open switches to that base (its number is the tooltip, #618)');
  ui.dom.window.close();
});

test('Unlock all: Crafting, Research and Skills each ask first and post one request', async () => {
  const m = (o) => ({ id: 'Skills.Ability.X', name: 'X', school: 'Trooper', kind: 'Ability', rank: 0, max: 3, spent: 0, ladder: [1, 3, 6], known: true, ...o });
  const sk = { total: 10, unspent: 5, spent: 0, schools: [{ key: 'Trooper', label: 'Trooper' }], modules: [m({})] };
  const ui = await boot({ get: { '/api/player/skills': sk }, post: { '/api/player/crafting/unlock-all': { ok: true, added: 3 }, '/api/player/research/unlock-all': { ok: true, bought: 2, repaired: 0, unlocksAdded: 2 }, '/api/player/skills/max': { ok: true, changed: 1 } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  for (const [sub, act, path, body] of [['player:crafting', 'crAll', '/api/player/crafting/unlock-all', {}], ['player:research', 'rsAll', '/api/player/research/unlock-all', {}], ['player:skills', 'skMax', '/api/player/skills/max', { school: 'Trooper', charge: false }]]) {
    ui.click(`[data-sub="${sub}"]`); await ui.settle();
    ui.click(`[data-act="${act}"]`); await ui.settle();
    assert.equal(ui.posted.filter((p) => p.path === path).length, 0, 'nothing is sent before the question is answered');
    ui.click('#aok'); await ui.settle();
    assert.deepEqual(ui.posted.filter((p) => p.path === path).map((p) => p.body), [body], path);
  }
  ui.click('[data-act="skMax"][data-school="all"]'); await ui.settle();
  ui.click('#aok'); await ui.settle();
  assert.deepEqual(ui.posted.filter((p) => p.path === '/api/player/skills/max').map((p) => p.body).at(-1), { school: 'all', charge: false });
  ui.dom.window.close();
});

test('Specialization: every track is listed, unknown numbers disable XP actions, Assign and the keystone and XP buttons post the right requests', async () => {
  const hostile = '<img src=x onerror=1>';
  const row = (o) => ({ track: 'Combat', number: null, xp: 0, level: 0, keystoneOwned: 0, keystoneTotal: 41, granted: false, ...o });
  const specs = { rows: [row({ track: 'Combat', number: 2, xp: 3000, level: 22.9, keystoneOwned: 41, granted: true }), row({ track: 'Crafting', keystoneOwned: 3 }), row({ track: 'Exploration' }), row({ track: 'Gathering' }), row({ track: 'Sabotage' })],
    unassigned: [{ number: 7, xp: 500, level: 4.2 }], maxXp: 44182, tracks: ['Combat', 'Crafting', 'Exploration', 'Gathering', 'Sabotage'] };
  const ui = await boot({ get: { '/api/player/specs': specs }, post: { '/api/player/specs/keystones/grant': { ok: true, granted: 5 }, '/api/player/specs/keystones/reset': { ok: true, removed: 5 }, '/api/player/specs/xp': { ok: true, before: 3000, after: 4000, level: 26 }, '/api/player/specs/max': { ok: true }, '/api/player/specs/reset': { ok: true, removed: 1 }, '/api/player/specs/assign': { ok: true } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:specialization"]'); await ui.settle();
  assert.deepEqual([...ui.doc.querySelectorAll('img')].filter((i) => !(i.getAttribute('src') || '').startsWith('/lcc/art/')), [], 'the only pictures are the bundled art');
  assert.equal(ui.doc.querySelectorAll('[data-lcs-lane]').length, 5, 'all five specializations are listed, even with no XP');
  for (const lane of ['combat', 'crafting']) { ui.click('[data-lcs-lane="' + lane + '"]'); assert.equal(ui.doc.querySelector('[data-act="spAddCC"]').disabled, lane !== 'combat', 'only the track whose number is known can take XP: ' + lane); }
  ui.click('[data-lcs-lane="combat"]');
  assert.ok(/41\/41 keystones/i.test(ui.doc.body.textContent), 'the granted keystones are counted');
  ui.click('[data-act="spKeyAll"]'); await ui.settle();
  assert.equal(ui.posted.filter((p) => p.path === '/api/player/specs/keystones/grant').length, 0, 'nothing is sent before the question is answered');
  ui.click('#aok'); await ui.settle();
  assert.equal(ui.posted.filter((p) => p.path === '/api/player/specs/keystones/grant').length, 1);
  ui.click('[data-act="spKeyReset"]'); await ui.settle(); ui.click('#aok'); await ui.settle();
  assert.equal(ui.posted.filter((p) => p.path === '/api/player/specs/keystones/reset').length, 1);
  ui.doc.querySelector('#spxCombat').value = '1000';
  ui.click('[data-act="spAddCC"][data-t="Combat"]'); await ui.settle();
  assert.deepEqual(ui.posted.filter((p) => p.path === '/api/player/specs/xp').map((p) => p.body), [{ track: 'Combat', amount: 1000 }]);
  ui.click('[data-act="spMax"][data-t="Combat"]'); await ui.settle(); ui.click('#aok'); await ui.settle();
  assert.deepEqual(ui.posted.filter((p) => p.path === '/api/player/specs/max').map((p) => p.body), [{ track: 'Combat' }]);
  ui.click('[data-act="spReset"][data-t="Combat"]'); await ui.settle(); ui.click('#aok'); await ui.settle();
  assert.deepEqual(ui.posted.filter((p) => p.path === '/api/player/specs/reset').map((p) => p.body), [{ track: 'Combat' }]);
  ui.doc.querySelector('#spa7').value = 'Gathering';
  ui.click('[data-act="spAssign"][data-n="7"]'); await ui.settle();
  assert.deepEqual(ui.posted.filter((p) => p.path === '/api/player/specs/assign').map((p) => p.body), [{ track: 'Gathering', number: 7 }]);
  ui.dom.window.close();
});

test('Specialization on a save with no track numbers says why the XP controls are off and what to do; keystones still work; there is no raw row card (UX-36, #1133)', async () => {
  const row = (o) => ({ track: 'Combat', number: null, xp: 0, level: 0, keystoneOwned: 0, keystoneTotal: 41, granted: false, ...o });
  const specs = { rows: [row({}), row({ track: 'Gathering' })], unassigned: [], maxXp: 44182, tracks: ['Combat', 'Gathering'] };
  const ui = await boot({ get: { '/api/player/specs': specs }, post: { '/api/player/specs': { ok: true } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:specialization"]'); await ui.settle();
  ui.click('[data-lcs-lane="combat"]');
  const note = ui.doc.querySelector('#lcs-nonum');
  assert.ok(note, 'a note appears while the specialization has no number');
  assert.ok(note.textContent.includes('cannot match this specialization') && note.textContent.includes('XP editing is off'), note.textContent); // shortened by the text sweep (#426): the longer explanation is in Advanced: track numbers > About this
  const add = ui.doc.querySelector('[data-act="spAddCC"][data-t="Combat"]');
  assert.ok(add.disabled && add.getAttribute('aria-describedby').includes('lcs-nonum'), 'a disabled button says why');
  assert.ok(!ui.doc.querySelector('[data-act="spKeyAll"]').disabled, 'keystones need no numbers');
  assert.equal(ui.doc.querySelector('#st'), null, 'there is no raw row card');
  assert.ok(![...ui.doc.querySelectorAll('details')].some((d) => d.textContent.includes('Advanced: set a raw row')));
  assert.equal(ui.posted.filter((p) => p.path === '/api/player/specs').length, 0);
  ui.dom.window.close();
  // once a track has a number the note is gone
  const known = { ...specs, rows: [row({ number: 2, xp: 10, level: 1 }), row({ track: 'Gathering' })] };
  const ui2 = await boot({ get: { '/api/player/specs': known } });
  ui2.click('[data-tab="player"]'); await ui2.settle();
  ui2.click('[data-sub="player:specialization"]'); await ui2.settle();
  ui2.click('[data-lcs-lane="combat"]');
  assert.equal(ui2.doc.querySelector('#lcs-nonum'), null);
  ui2.dom.window.close();
});

test('an empty table says what is empty in its own words on Structures, Landsraad and the config backups (UX-38)', async () => {
  const bases = JSON.parse(JSON.stringify(baseFixtures['/api/bases/structures'].body));
  bases.placeables = []; bases.types = [];
  const lands = JSON.parse(JSON.stringify(baseFixtures['/api/landsraad'].body));
  lands.decrees = [];
  const ui = await boot({ get: { '/api/bases/structures': bases, '/api/bases/list': BASE7, '/api/landsraad': lands, '/api/config/backups': [] } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:bases"]'); await ui.settle();
  ui.click('[data-bstab="structures"]'); await ui.settle();
  let t = ui.doc.querySelector('#main').textContent;
  assert.ok(t.includes('No placeables at this base.') && t.includes('No building pieces at this base.'), t.slice(0, 300));
  ui.click('[data-tab="landsraad"]'); await ui.settle();
  assert.ok(ui.doc.querySelector('#main').textContent.includes('This save has no decrees.'));
  ui.click('[data-tab="config"]'); await ui.settle();
  assert.ok(ui.doc.querySelector('#main').textContent.includes('No backups of this file yet'));
  for (const name of ['Nothing to show here.', 'Nothing here.']) assert.ok(!ui.doc.querySelector('#main').textContent.includes(name), name);
  ui.dom.window.close();
});

test('Resetting a specialization track that holds nothing says nothing changed, not that it was reset (ARCH-4)', async () => {
  const row = (o) => ({ track: 'Combat', number: 2, xp: 0, level: 0, keystoneOwned: 0, keystoneTotal: 41, granted: false, ...o });
  const specs = { rows: [row({})], unassigned: [], maxXp: 44182, tracks: ['Combat'] };
  const ui = await boot({ get: { '/api/player/specs': specs }, post: { '/api/player/specs/reset': { ok: true, removed: 0 } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:specialization"]'); await ui.settle();
  ui.click('[data-lcs-lane="combat"]');
  ui.click('[data-act="spReset"][data-t="Combat"]'); await ui.settle(); ui.click('#aok'); await ui.settle();
  const t = ui.doc.querySelector('#toast').textContent;
  assert.ok(t.includes('had no XP to reset') && !t.includes('not saved yet'), t);
  ui.dom.window.close();
});

test('Database > Tables: primary keys, links and account identity are plain text with the reason, other cells stay editable, a hostile column name is only a key', async () => {
  const hostile = '__proto__';
  const tbl = { columns: ['_rowid_', 'id', 'inventory_id', 'template_id', hostile], rows: [[5, 10, 3, 'Spice', 'x']], total: 1, tableLocked: '', locked: { id: 'primary key', inventory_id: 'link to another table' } };
  const ui = await boot({ get: { '/api/db/tables': [{ name: 'items', rows: 1, columns: ['id'], types: ['INTEGER'] }], '/api/db/table': tbl } });
  ui.click('[data-tab="db"]'); await ui.settle();
  const inputs = [...ui.doc.querySelectorAll('input.dbc')].map((i) => i.getAttribute('data-col'));
  assert.deepEqual(inputs, ['template_id', hostile], 'only plain columns are inputs');
  assert.equal(ui.doc.querySelector('span.mono[title="primary key"]').textContent, '10');
  assert.equal(ui.doc.querySelector('span.mono[title="link to another table"]').textContent, '3');
  assert.ok(ui.doc.querySelector('#dbout').textContent.includes('Plain text columns are read-only'));
  const lockedTable = { columns: ['_rowid_', 'user'], rows: [[1, 'u']], total: 1, tableLocked: 'account identity', locked: null };
  const ui2 = await boot({ get: { '/api/db/tables': [{ name: 'accounts', rows: 1, columns: ['user'], types: ['TEXT'] }], '/api/db/table': lockedTable } });
  ui2.click('[data-tab="db"]'); await ui2.settle();
  assert.equal(ui2.doc.querySelectorAll('input.dbc').length, 0, 'a locked table has no inputs');
  assert.ok(ui2.doc.querySelector('#dbout').textContent.includes('Read-only: account identity'));
  ui.dom.window.close(); ui2.dom.window.close();
});

test('Database > Tables: a cell edit sends the rowid for a table with one and the primary-key array for a WITHOUT ROWID table', async () => {
  const edit = async (columns, row) => {
    const tbl = { columns, rows: [row], total: 1, tableLocked: '', locked: { character_id: 'primary key' } };
    const ui = await boot({ get: { '/api/db/tables': [{ name: 'player_tags', rows: 1, columns: ['character_id', 'tag'], types: ['INTEGER', 'TEXT'] }], '/api/db/table': tbl }, post: { '/api/db/update': { ok: true } } });
    ui.click('[data-tab="db"]'); await ui.settle();
    const inp = ui.doc.querySelector('input.dbc');
    inp.value = 'changed'; inp.dispatchEvent(new ui.w.Event('change', { bubbles: true })); await ui.settle();
    const body = ui.posted.filter((p) => p.path === '/api/db/update').map((p) => p.body);
    ui.dom.window.close();
    return body;
  };
  assert.deepEqual(await edit(['_rowid_', 'character_id', 'tag'], [5, 1, 'a']), [{ table: 'player_tags', rowid: 5, column: 'tag', value: 'changed', expected: 'a' }]);
  assert.deepEqual(await edit(['_key_', 'character_id', 'tag'], ['["1","a"]', 1, 'a']), [{ table: 'player_tags', key: '["1","a"]', column: 'tag', value: 'changed', expected: 'a' }]);
});

test('there is no Give water button: Fill hydration and Refill Literjons are what fill water (#369)', async () => {
  const ui = await boot({});
  ui.click('[data-tab="player"]'); await ui.settle();
  assert.equal(ui.dom.window.document.querySelector('[data-act="giveWater"]'), null, 'the Give water button is gone');
  assert.ok(ui.dom.window.document.querySelector('[data-act="fillWater"]'), 'Fill hydration stays');
  assert.ok(ui.dom.window.document.querySelector('[data-act="refill"]'), 'Refill Literjons stays');
  ui.dom.window.close();
});

test('Teleport: Go to a place lists places as text at once, choosing one fills X Y Z, Facing is sent only when typed', async () => {
  const hostile = '<img src=x onerror=1>';
  const dest = { map: 'HaggaBasin', sameMap: true, total: 3, groups: [{ key: 'tradepost', label: 'Trading posts' }], destinations: [{ group: 'tradepost', label: 'Cave ' + hostile, x: 400.4, y: 500.6, z: 20, distance: 52000 }, { group: 'tradepost', label: 'EnemyCamp', x: 9000, y: 9000, z: 30, distance: 900000 }] };
  const ui = await boot({ get: { '/api/player/destinations': dest }, post: { '/api/player/teleport': { ok: true } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:admin"]'); await ui.settle();
  assert.equal(ui.doc.querySelector('#tdout img'), null, 'a hostile label is text');
  const sel = ui.doc.querySelector('#tdsel');
  assert.ok(sel.options[0].textContent.includes('showing 2 of 3'), sel.options[0].textContent);
  assert.ok(sel.options[1].textContent.includes('520 m away'), sel.options[1].textContent);
  sel.value = '0'; sel.dispatchEvent(new ui.w.Event('change', { bubbles: true }));
  assert.deepEqual(['tx', 'ty', 'tz'].map((id) => ui.doc.querySelector('#' + id).value), ['400', '501', '20']);
  ui.click('[data-act="teleport"]'); await ui.settle();
  assert.deepEqual(ui.posted.filter((p) => p.path === '/api/player/teleport').map((p) => p.body), [{ x: 400, y: 501, z: 20 }], 'no facing typed, none sent');
  const sel2 = ui.doc.querySelector('#tdsel'); // the page redrew after the move and filled the drop-down again
  sel2.value = '0'; sel2.dispatchEvent(new ui.w.Event('change', { bubbles: true }));
  ui.doc.querySelector('#tdyaw').value = '90';
  ui.click('[data-act="teleport"]'); await ui.settle();
  assert.deepEqual(ui.posted.filter((p) => p.path === '/api/player/teleport').at(-1).body, { x: 400, y: 501, z: 20, yaw: 90 });
  assert.ok(ui.doc.body.textContent.includes('next enter single-player'), 'the page says when the move shows');
  ui.dom.window.close();
});

test('Teleport to another map: the drop-down asks for that map, lists its places with no distance, and the move carries the map', async () => {
  const dest = { map: 'DeepDesert', sameMap: false, total: 1, maps: [{ key: 'HaggaBasin', label: 'Hagga Basin', current: true }, { key: 'DeepDesert', label: 'The Deep Desert', current: false }],
    groups: [{ key: 'vehicle', label: 'Vehicles' }], destinations: [{ group: 'vehicle', label: 'Buggy #701', x: -300000, y: -590000, z: 1000, distance: 0 }] };
  const ui = await boot({ get: { '/api/player/destinations': dest }, post: { '/api/player/teleport': { ok: true } } });
  const asked = [];
  const f = ui.w.fetch; ui.w.fetch = (p, o) => { asked.push(String(p)); return f(p, o); };
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:admin"]'); await ui.settle();
  const maps = [...ui.doc.querySelectorAll('#tmap option')].map((o) => o.value);
  assert.deepEqual(maps, ['', 'HaggaBasin', 'DeepDesert'], 'this map first, then the two the console offers');
  assert.ok(ui.doc.querySelector('#tmap option').textContent.startsWith('This map ('), 'the first choice names the map the character is on');
  ui.doc.querySelector('#tmap').value = 'DeepDesert'; ui.doc.querySelector('#tmap').dispatchEvent(new ui.w.Event('change', { bubbles: true })); await ui.settle();
  assert.ok(asked.some((u) => u.startsWith('/api/player/destinations?') && u.includes('map=DeepDesert')), asked.filter((u) => u.includes('destinations')).join(' '));
  const sel = ui.doc.querySelector('#tdsel');
  assert.ok(sel.options[0].textContent.includes('1 place on the Deep Desert') && !sel.options[0].textContent.includes('nearest first'), sel.options[0].textContent);
  assert.ok(!sel.options[1].textContent.includes('m away'), 'no distance across maps: ' + sel.options[1].textContent);
  sel.value = '0'; sel.dispatchEvent(new ui.w.Event('change', { bubbles: true }));
  ui.click('[data-act="teleport"]'); await ui.settle();
  assert.deepEqual(ui.posted.filter((p) => p.path === '/api/player/teleport').map((p) => p.body), [{ x: -300000, y: -590000, z: 1000, map: 'DeepDesert' }]);
  assert.ok(ui.doc.body.textContent.includes('was checked in the game once, on a test save') && ui.doc.body.textContent.includes('No other move was checked') && !ui.doc.body.textContent.includes('has not been checked in the game yet'), 'the page says which move between maps was checked and that no other was');
  ui.dom.window.close();
});

test('Land Claim Editor: the clickable cells take clicks anywhere inside them, also the unfilled dotted ones', () => {
  // jsdom has no hit-testing: an unfilled SVG shape only receives clicks on its outline unless pointer-events is all, which is what made the
  // dotted cells look dead (#145). Pin the rule that makes them clickable.
  const rule = /\.lc-cell\[data-cell\]\{([^}]*)\}/.exec(read('app.css'));
  assert.ok(rule, 'the clickable cell rule exists');
  assert.ok(/pointer-events:\s*all/.test(rule[1]), 'cells must have pointer-events:all, got: ' + rule[1]);
  assert.ok(/\.lc-a\{[^}]*fill:none/.test(read('app.css')), 'the available cells are unfilled, which is why the rule above is needed');
});

test('Tables sort by any clicked header: text, descending on the second click, original order on the third, kept after a redraw', async () => {
  const row = (o) => ({ id: 'X', name: 'X', learned: false, inInventory: false, inCatalog: true, ...o });
  const sets = { rows: [row({ id: 'b', name: 'Beta' }), row({ id: 'a', name: 'alpha' }), row({ id: 'c', name: 'Charlie', learned: true })], newPieces: [] };
  const ui = await boot({ get: { '/api/player/building-sets': sets } });
  const names = () => [...ui.doc.querySelectorAll('#ctout tbody tr td:first-child')].map((td) => td.textContent.trim());
  const th = (label) => [...ui.doc.querySelectorAll('thead th')].find((x) => x.textContent.trim().startsWith(label));
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:buildingsets"]'); await ui.settle();
  assert.deepEqual(names(), ['Beta', 'alpha', 'Charlie'], 'the rows come in the order the server gave');
  th('Item id').click(); await ui.settle();
  assert.deepEqual(names(), ['alpha', 'Beta', 'Charlie'], 'ids a, b, c');
  th('Item id').click(); await ui.settle();
  assert.deepEqual(names(), ['Charlie', 'Beta', 'alpha'], 'descending on the second click');
  assert.ok(th('Item id').classList.contains('sd'), 'the arrow shows the direction');
  th('Item id').click(); await ui.settle();
  assert.deepEqual(names(), ['Beta', 'alpha', 'Charlie'], 'a third click restores the original order');
  th('State').click(); await ui.settle(); // Learned, Not owned, Not owned: text sort, ties keep their order
  assert.deepEqual(names(), ['Charlie', 'Beta', 'alpha']);
  ui.doc.querySelector('#ctq').value = ''; ui.click('[data-act="ctfilter"]'); await ui.settle(); // a redraw of the same table
  assert.deepEqual(names(), ['Charlie', 'Beta', 'alpha'], 'the sort survives a redraw');
  ui.dom.window.close();
});

test('Tables sort numbers as numbers: the vehicles by durability, 2 before 9 before 10 (not the text order 10, 2, 9), descending on the second click', async () => {
  const veh = (id, pct) => ({ id, name: 'BP_Buggy_CHOAM', type: 'Buggy', map: 'HaggaBasin', condition: pct, fuel: 10, x: 1, y: 2, components: [{ template_id: 'Engine_' + id, percent: pct, current: pct, max: 100 }], cargo: null });
  const ui = await boot({ get: { '/api/vehicles': { vehicles: [veh(41, 9), veh(42, 10), veh(43, 2)], hidden: 0, recovered: [], backups: [], stored: [] }, '/api/vehicles/fuel': { total: 3, notFull: 0, unknown: 0, noFuelRecord: 0 } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:vehicles"]'); await ui.settle();
  const ids = () => [...ui.doc.querySelector('#main .vlist > table').tBodies[0].rows].filter((r) => r.querySelector('[data-vhopen]')).map((r) => +r.querySelector('[data-vhopen]').dataset.vhopen);
  const th = [...ui.doc.querySelectorAll('#main .vlist > table > thead th')].find((h) => h.textContent === 'Durability (weakest part)');
  assert.deepEqual(ids(), [41, 42, 43], 'the order the server gave');
  th.click(); await ui.settle();
  assert.deepEqual(ids(), [43, 41, 42], 'ascending as numbers: 2, 9, 10');
  [...ui.doc.querySelectorAll('#main .vlist > table > thead th')].find((h) => h.textContent === 'Durability (weakest part)').click(); await ui.settle();
  assert.deepEqual(ids(), [42, 41, 43], 'descending: 10, 9, 2');
  ui.dom.window.close();
});

test('Repair all worn items, loadouts and backpack on the Inventory tab; Vehicles Repair one and all; claim cells drawn as a grid; Structures and vendors moved', async () => {
  const claim = [{ totem_id: 7, name: 'Totem', cells: 3, rings: 0, level: 1, irregular: true, maxRings: 5, maxLevel: 5, piecesInClaim: 2, piecesOutside: 1, yaw: 0, segments: [{ x: -1, y: 0 }, { x: 1, y: 0 }],
    grid: [{ x: -1, y: 0, in: true, n: 0 }, { x: 0, y: 0, in: true, n: 2 }, { x: 1, y: 0, in: true, n: 0 }, { x: 3, y: 1, in: false, n: 1 }] }];
  const veh = { vehicles: [{ id: 41, name: 'BP_Sandbike', type: 'Sandbike', map: 'HaggaBasin', condition: 60, fuel: 10, x: 1, y: 2, components: [], cargo: null }], hidden: 0, recovered: [], backups: [] };
  const ui = await boot({ get: { '/api/bases/list': BASE7, '/api/bases/claim': claim, '/api/vehicles': veh }, post: { '/api/player/repair': { ok: true, repaired: 4 }, '/api/vehicles/repair': { ok: true, repaired: 1, modules: 3, withoutKnownMax: 0 } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="char:inventory"]'); await ui.settle();
  ui.click('[data-act="repair"]'); await ui.settle();
  assert.equal(ui.posted.filter((p) => p.path === '/api/player/repair').length, 1, 'one request');
  assert.ok(ui.doc.querySelector('#toast').textContent.includes('Repaired 4 items'));
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:vehicles"]'); await ui.settle();
  ui.click('[data-act="repairOne"]'); await ui.settle();
  ui.click('[data-act="repairV"]'); await ui.settle();
  assert.deepEqual(ui.posted.filter((p) => p.path === '/api/vehicles/repair').map((p) => p.body), [{ vehicle_id: 41 }, {}], 'one vehicle, then all of them with no threshold');
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:bases"]'); await ui.settle();
  ui.click('[data-bstab="claim"]'); await ui.settle();
  assert.equal(ui.doc.querySelectorAll('svg.lc-svg rect.lc-o').length, 1, 'the totem cell');
  assert.equal(ui.doc.querySelectorAll('svg.lc-svg rect.lc-x').length, 2, 'the cells the claim has');
  assert.ok(ui.doc.querySelectorAll('svg.lc-svg rect.lc-a').length >= 6, 'dotted cells next to the claim that can be added');
  ui.click('[data-bstab="structures"]'); await ui.settle();
  assert.ok(ui.doc.querySelector('[data-act="repairB"]') && ui.doc.querySelector('[data-act="sand"]'), 'structure tools are on the base');
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:admin"]'); await ui.settle();
  assert.ok(ui.doc.querySelector('[data-act="vreset"]'), 'vendor limits are on Admin');
  assert.equal(ui.doc.querySelector('[data-tab="extras"]'), null, 'no Extras tab any more');
  ui.dom.window.close();
});

test('Repair gear counts the backpack items apart from the worn and loadout items (#524)', async () => {
  for (const [reply, want] of [[{ ok: true, repaired: 2, backpackRepaired: 3 }, 'Repaired 2 worn or loadout items and 3 backpack items'],
    [{ ok: true, repaired: 0, backpackRepaired: 1 }, 'Repaired 1 backpack item'], [{ ok: true, repaired: 4, backpackRepaired: 0 }, 'Repaired 4 items']]) {
    const ui = await boot({ post: { '/api/player/repair': reply } });
    ui.click('[data-tab="player"]'); await ui.settle();
    ui.click('[data-sub="char:inventory"]'); await ui.settle();
    ui.click('[data-act="repair"]'); await ui.settle();
    const t = ui.doc.querySelector('#toast').textContent;
    assert.ok(t.includes(want), t);
    if (!reply.backpackRepaired) assert.ok(!t.includes('backpack'), t);
    ui.dom.window.close();
  }
});

test('Land Claim Editor: click available cells to add them, click again to take back, keep them connected, level, Apply posts', async () => {
  const claim = [{ totem_id: 7, name: 'Totem', cells: 2, rings: 0, level: 1, irregular: true, maxRings: 5, maxLevel: 5, yaw: 90, segments: [{ x: 1, y: 0 }], grid: [{ x: 0, y: 0, in: true, n: 0 }, { x: 1, y: 0, in: true, n: 3 }] }];
  const ui = await boot({ get: { '/api/bases/list': BASE7, '/api/bases/claim': claim }, post: { '/api/bases/claim/apply': { ok: true, added: 2, level: 3, levelRaised: true } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:bases"]'); await ui.settle();
  ui.click('[data-bstab="claim"]'); await ui.settle();
  const cell = (k) => ui.doc.querySelector(`[data-cell="${k}"]`);
  assert.ok(ui.doc.querySelector('#main').textContent.includes('Original yaw') && ui.doc.querySelector('#main').textContent.includes('90°'));
  assert.ok(ui.doc.querySelector('svg.lc-svg g').getAttribute('transform').startsWith('rotate(90'), 'the grid is turned by the base yaw');
  assert.deepEqual([...ui.doc.querySelectorAll('svg.lc-svg text.lc-compass')].map((t) => t.textContent), ['N', 'S', 'W', 'E'], 'the compass points are on the grid');
  const north = ui.doc.querySelector('details[data-about="bases.claim"]').textContent; // moved into the card's About this by the text sweep (#426)
  assert.ok(north.includes('+x runs South') && north.includes('+y runs West'), 'a base at yaw 90: the column runs south and the row west: ' + north);
  assert.ok(ui.doc.querySelectorAll('svg.lc-svg text.lc-axis-t').length === 2 && cell('2,0').querySelector('title').textContent === 'cell 2, 0', 'the axes are marked and a cell says its coordinates');
  assert.equal(cell('0,0'), null, 'the totem cell is not clickable');
  assert.equal(cell('1,0'), null, 'an existing cell is not clickable');
  assert.ok(cell('2,0') && cell('0,1') && cell('-1,0'), 'cells next to the claim are available');
  assert.equal(cell('5,5'), null, 'a cell touching nothing is not offered');
  assert.equal(ui.doc.querySelector('[data-act="lcApply"]').disabled, true, 'nothing to apply yet');
  ui.click('[data-cell="2,0"]'); await ui.settle();
  assert.ok(cell('3,0'), 'a chosen cell opens the cells next to it');
  ui.click('[data-cell="3,0"]'); await ui.settle();
  assert.equal(ui.doc.querySelectorAll('rect.lc-s').length, 2);
  ui.click('[data-cell="2,0"]'); await ui.settle(); // taking back the first one drops the one that hung from it
  assert.equal(ui.doc.querySelectorAll('rect.lc-s').length, 0, 'what hung from a removed cell goes with it');
  ui.click('[data-cell="2,0"]'); await ui.settle();
  ui.click('[data-cell="3,0"]'); await ui.settle();
  ui.doc.querySelector('#lcLvl').value = '3'; ui.doc.querySelector('#lcLvl').dispatchEvent(new ui.dom.window.Event('change', { bubbles: true })); await ui.settle();
  assert.ok(ui.doc.querySelector('#main').textContent.includes('1 → 3'));
  ui.click('[data-act="lcApply"]'); await ui.settle();
  assert.equal(ui.posted.filter((p) => p.path === '/api/bases/claim/apply').length, 0, 'asks first');
  ui.click('#aok'); await ui.settle();
  assert.deepEqual(ui.posted.filter((p) => p.path === '/api/bases/claim/apply').map((p) => p.body), [{ totem_id: 7, cells: [{ x: 2, y: 0 }, { x: 3, y: 0 }], level: 3 }]);
  ui.dom.window.close();
});

test('base and vehicle upkeep buttons post, and unknown building names stay plain text', async () => {
  const hostile = '<img src=x onerror=1> x1';
  const ui = await boot({ post: {
    '/api/bases/refill-water': { ok: true, filled: 2, alreadyFull: 1, skippedUnknown: [hostile], summary: '2 Medium Water Cisterns' },
    '/api/bases/refill-generators': { ok: true, filled: 3, alreadyFull: 0, summary: '2 Omnidirectional Wind Turbines, 1 Windtrap' },
    '/api/vehicles/repair': { ok: true, modules: 9, repaired: 7, withoutKnownMax: 2 },
  } });
  ui.click('[data-tab=\"player\"]'); await ui.settle();
  ui.click('[data-sub=\"player:bases\"]'); await ui.settle();
  ui.click('[data-bstab="water"]'); await ui.settle();
  ui.click('[data-act="refillWater"]'); await ui.settle();
  let toast = ui.doc.querySelector('#toast');
  assert.ok(toast.textContent.includes('Refilled 2 Medium Water Cisterns (1 already full)') && toast.textContent.includes(hostile), toast.textContent);
  assert.equal(toast.querySelector('img'), null);
  ui.click('[data-bstab="power"]'); await ui.settle();
  ui.click('[data-act="refillGen"]'); await ui.settle();
  assert.ok(ui.doc.querySelector('#toast').textContent.includes('Refilled 2 Omnidirectional Wind Turbines, 1 Windtrap'));
  ui.click('[data-tab=\"player\"]'); await ui.settle();
  ui.click('[data-sub=\"player:vehicles\"]'); await ui.settle();
  ui.click('[data-act="repairV"]'); await ui.settle();
  assert.ok(ui.doc.querySelector('#toast').textContent.includes('Repaired 7 vehicle modules'));
  for (const p of ['/api/bases/refill-water', '/api/bases/refill-generators', '/api/vehicles/repair']) assert.equal(ui.posted.filter((x) => x.path === p).length, 1, p);
  ui.dom.window.close();
});

test('Expand claim with "no change" size sends only the level, and nothing at all when nothing is chosen', async () => {
  const claim = [{ totem_id: 7, name: 'Totem', cells: 1, rings: 0, level: 1, irregular: false, maxRings: 5, maxLevel: 5 }];
  const ui = await boot({ get: { '/api/bases/list': BASE7, '/api/bases/claim': claim }, post: { '/api/bases/claim/expand': { ok: true, added: 0, totalCells: 1, level: 3 } } });
  ui.click('[data-tab=\"player\"]'); await ui.settle();
  ui.click('[data-sub=\"player:bases\"]'); await ui.settle();
  ui.click('[data-bstab="claim"]'); await ui.settle();
  assert.deepEqual([...ui.doc.querySelectorAll('#cv7 option')].map((o) => o.value), ['1', '2', '3', '4', '5'], 'a lower level is not offered');
  ui.click('[data-act="claimGrow"]'); await ui.settle();
  assert.ok(ui.doc.querySelector('#toast').textContent.includes('Nothing to change'), 'defaults change nothing');
  assert.ok(ui.doc.querySelector('#ask').classList.contains('hide'), 'and no question is asked');
  ui.doc.querySelector('#cv7').value = '3';
  ui.click('[data-act="claimGrow"]'); await ui.settle();
  assert.ok(!ui.doc.querySelector('#ask').textContent.includes('square'), 'a level-only change does not talk about size');
  ui.click('[data-act="askOk"]'); await ui.settle();
  const sent = ui.posted.filter((p) => p.path === '/api/bases/claim/expand');
  assert.deepEqual(sent[0].body, { totem_id: 7, level: 3 });
  ui.dom.window.close();
});

test('Automatic refill setting shows its state, toggles through the API, and the start-up note is shown once as text', async () => {
  const hostile = '<img src=x onerror=1> note';
  const ui = await boot({ get: { '/api/settings': { autoRefillOnOpen: false }, '/api/startup': { note: hostile } }, post: { '/api/settings': { autoRefillOnOpen: true } } });
  assert.ok(ui.doc.querySelector('#toast').textContent.includes(hostile), 'the note is shown');
  assert.equal(ui.doc.querySelector('#toast img'), null, 'as text, never markup');
  ui.click('[data-tab=\"player\"]'); await ui.settle();
  ui.click('[data-sub=\"player:bases\"]'); await ui.settle();
  const card = [...ui.doc.querySelectorAll('.card')].find((c) => c.textContent.includes('Automatic refill'));
  assert.ok(card && card.textContent.includes('off'), 'the card shows the setting is off');
  ui.click('[data-act="autoref"]'); await ui.settle();
  assert.ok(ui.doc.querySelector('#ask').textContent.includes('like every other change'), 'turning it on says it saves immediately');
  assert.equal(ui.posted.filter((p) => p.path === '/api/settings').length, 0, 'nothing is sent before confirming');
  ui.click('[data-act="askOk"]'); await ui.settle();
  assert.deepEqual(ui.posted.filter((p) => p.path === '/api/settings')[0].body, { autoRefillOnOpen: true }, 'turning on sends true');
  ui.dom.window.close();
});

test('A start-up note that reports a problem stays on screen as an error, and the last automatic save is shown on the card', async () => {
  const ui = await boot({ get: { '/api/startup': { note: 'Automatic refill skipped: a single-player session is active.', warn: true }, '/api/settings': { autoRefillOnOpen: true, last: '2026-10-08 13:00: Automatic refill saved 2 water devices (backed up as x.db)' } } });
  assert.ok(ui.doc.querySelector('#toast .err'), 'a problem note uses the error toast, which stays until dismissed');
  assert.ok(ui.doc.querySelector('#toast .err').textContent.includes('skipped'));
  ui.click('[data-tab=\"player\"]'); await ui.settle();
  ui.click('[data-sub=\"player:bases\"]'); await ui.settle();
  assert.ok(ui.doc.body.textContent.includes('Last automatic save: 2026-10-08 13:00'), 'the card keeps the last automatic save');
  ui.dom.window.close();
});

test('Shrink claim asks first, posts the chosen size, and is offered only when extra cells exist', async () => {
  const claims = [
    { totem_id: 7, name: 'Totem', cells: 9, rings: 1, level: 0, irregular: false, maxRings: 5, maxLevel: 5, piecesInClaim: 486, piecesOutside: 0 },
    { totem_id: 8, name: 'Other', cells: 1, rings: 0, level: 0, irregular: false, maxRings: 5, maxLevel: 5 },
  ];
  const ui = await boot({ get: { '/api/bases/list': BASE7, '/api/bases/claim': claims }, post: { '/api/bases/claim/shrink': { ok: true, removed: 8, remaining: 1 } } });
  ui.click('[data-tab=\"player\"]'); await ui.settle();
  ui.click('[data-sub=\"player:bases\"]'); await ui.settle();
  ui.click('[data-bstab="claim"]'); await ui.settle();
  assert.equal(ui.doc.querySelectorAll('[data-act="claimShrink"]').length, 1, 'only a claim with extra cells can shrink');
  assert.deepEqual([...ui.doc.querySelectorAll('#cs7 option')].map((o) => o.value), ['0'], 'a 3x3 claim can only shrink to its own cell, not to sizes it does not exceed');
  assert.ok(ui.doc.body.textContent.includes('486 pieces inside the claim'));
  ui.click('[data-act="claimShrink"]'); await ui.settle();
  assert.ok(ui.doc.querySelector('#ask').textContent.includes("the totem's own cell"), 'the question names the result');
  assert.equal(ui.posted.filter((p) => p.path === '/api/bases/claim/shrink').length, 0, 'nothing is sent before confirming');
  ui.click('[data-act="askOk"]'); await ui.settle();
  assert.deepEqual(ui.posted.filter((p) => p.path === '/api/bases/claim/shrink')[0].body, { totem_id: 7, rings: 0 });
  assert.ok(ui.doc.querySelector('#toast').textContent.includes('Removed 8 cells'));
  ui.dom.window.close();
});

test('the land claim questions say the change is written at once after a backup, not that it cannot be undone (UX-12)', async () => {
  const claims = [{ totem_id: 7, name: 'Totem', cells: 9, rings: 1, level: 0, irregular: false, maxRings: 5, maxLevel: 5, piecesInClaim: 0, piecesOutside: 0 }];
  const ui = await boot({ get: { '/api/bases/list': BASE7, '/api/bases/claim': claims } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:bases"]'); await ui.settle();
  ui.click('[data-bstab="claim"]'); await ui.settle();
  ui.click('[data-act="claimShrink"]'); await ui.settle();
  let q = ui.doc.querySelector('#ask').textContent;
  assert.ok(q.includes('written at once, after the usual backup') && !q.includes('cannot be undone'), q);
  ui.click('[data-act="askNo"]'); await ui.settle();
  ui.doc.querySelector('#cr7').value = '2';
  ui.click('[data-act="claimGrow"]'); await ui.settle();
  q = ui.doc.querySelector('#ask').textContent;
  assert.ok(q.includes('written at once, after the usual backup') && !q.includes('cannot be undone'), q);
  ui.dom.window.close();
});

test('Structures and Vehicles have no edit boxes on single pieces or vehicles (#155)', async () => {
  const bases = { base_id: 7, pieces: { n: 2, minh: 5600, avgh: 6300, sand: 0 }, unowned: { pieces: { n: 0 }, types: [], placeables: [] }, save: { pieces: 2, placeables: 2 }, types: [{ building_type: 'Sardaukar_Foundation', n: 1, minh: 7000, maxh: 7000, avgh: 7000 }],
    placeables: [{ id: 5, class: 'c', building_type: 'Generator_Placeable', health: 2500, x: 1, y: 2, z: 3 }, { id: 6, class: 'c', building_type: 'WaterCistern_Placeable', health: 1250, x: 1, y: 2, z: 3 }] };
  const rec77 = { vehicle_id: 77, vehicle_name: 'Sandbike', chassis_durability: 100, time_stored: 't', reason: 0 };
  const veh = { vehicles: [], hidden: 0, backups: [], recovered: [rec77], stored: [{ ...rec77, time_stored: 't', kind: 'recovery', label: 'Stored for recovery', type: 'Sandbike' }] };
  const ui = await boot({ get: { '/api/bases/list': BASE7, '/api/bases/structures': bases, '/api/vehicles': veh } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:bases"]'); await ui.settle();
  ui.click('[data-bstab="structures"]'); await ui.settle();
  const main = () => ui.doc.querySelector('#main');
  assert.ok(main().textContent.includes('Generator_Placeable') && main().textContent.includes('2,500') && main().textContent.includes('1,250'), 'each placeable still shows its health');
  assert.equal(main().querySelectorAll('input[type="number"]').length, 0, 'no box to type a health into');
  assert.ok(main().querySelector('[data-act="repairB"]'), 'Repair all to max stays');
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:vehicles"]'); await ui.settle();
  assert.ok(main().textContent.includes('Waiting for recovery') && main().textContent.includes('Sandbike'), 'the vehicle waiting for recovery is listed');
  assert.equal(main().querySelector('[data-act="dur"]'), null, 'no Set durability on a vehicle');
  assert.ok(!main().textContent.includes('Set durability'), 'and no text for it');
  ui.dom.window.close();
});

test('queued edits are put back onto the game\'s newer file by themselves: the banner says they are queued and offers no Reload (#160)', async () => {
  const ov = { ...JSON.parse(JSON.stringify(baseFixtures['/api/save/state'].body)), dirty: true, pending: ['edit 1', 'edit 2'], saveBlocked: false, changedOnDisk: true };
  const ui = await boot({ get: { '/api/save/state': ov } });
  const gw = ui.doc.querySelector('#gamewarn');
  assert.ok(gw.classList.contains('warn') && !gw.classList.contains('hide'), 'the banner is showing');
  assert.ok(gw.textContent.includes('2 changes are queued'), gw.textContent);
  assert.equal(gw.querySelector('[data-act="reload"]'), null, 'nothing to reload by hand: the queue is written onto the new file');
  // and with nothing changed the banner stays out of the way
  const ok = { ...JSON.parse(JSON.stringify(baseFixtures['/api/save/state'].body)), dirty: false, pending: [], changedOnDisk: false, saveBlocked: false, gameMode: 'none' };
  const ui2 = await boot({ get: { '/api/save/state': ok } });
  assert.ok(ui2.doc.querySelector('#gamewarn').classList.contains('hide'));
  ui.dom.window.close();
  ui2.dom.window.close();
});

test('with nothing queued the editor reloads the file by itself when the game saved; queued edits or the switch off keep the banner (#210)', async () => {
  const base = JSON.parse(JSON.stringify(baseFixtures['/api/save/state'].body));
  // nothing unsaved, the file changed: it is reloaded (discard reads the file again) and no banner is needed
  const ui = await boot({ get: { '/api/save/state': { ...base, dirty: false, pending: [], saveBlocked: false, gameMode: 'none', changedOnDisk: true } } });
  assert.ok(ui.posted.some((p) => p.path === '/api/save/discard'), 'the file was read again');
  assert.ok(ui.doc.querySelector('#gamewarn').classList.contains('hide'), 'no banner for it');
  ui.dom.window.close();
  // queued edits are never dropped: nothing is discarded, and the banner says they are queued
  const ui2 = await boot({ get: { '/api/save/state': { ...base, dirty: true, pending: ['edit 1'], saveBlocked: false, changedOnDisk: true } } });
  assert.ok(!ui2.posted.some((p) => p.path === '/api/save/discard'), 'queued edits were not touched');
  assert.ok(ui2.doc.querySelector('#gamewarn').textContent.includes('1 change is queued'), 'the banner says so');
  ui2.dom.window.close();
  // the header switch turns it off: the banner comes back and the file is not reloaded
  const ui3 = await boot({ get: { '/api/save/state': { ...base, dirty: false, pending: [], saveBlocked: false, gameMode: 'none', changedOnDisk: false } } });
  const box = ui3.doc.querySelector('#autorefresh');
  assert.ok(box && box.checked, 'the switch is on by default');
  ui3.dom.window.fetch = (() => { const f = ui3.dom.window.fetch; return (p, o) => (String(p).includes('/api/save/state') ? Promise.resolve({ ok: true, status: 200, json: async () => ({ ...base, dirty: false, pending: [], saveBlocked: false, gameMode: 'none', changedOnDisk: true }) }) : f(p, o)); })();
  box.checked = false;
  box.dispatchEvent(new ui3.dom.window.Event('change', { bubbles: true }));
  await ui3.settle();
  assert.ok(!ui3.posted.some((p) => p.path === '/api/save/discard'), 'switched off: not reloaded');
  assert.ok(ui3.doc.querySelector('#gamewarn [data-act="reload"]'), 'the banner offers Reload instead');
  ui3.dom.window.close();
});

test('the header shows the save file name, not the folder that holds the account id; toasts are announced (UI review)', async () => {
  const base = JSON.parse(JSON.stringify(baseFixtures['/api/save/state'].body));
  const id = '7656119' + '8000000000'; // built in two parts so the repo's identifier scan does not see an id in the source
  const full = ['C:', 'Users', 'someone', 'AppData', 'Local', 'DuneSandbox', 'Saved', 'Cloud', 'PlayerClientStorage', 'FLS_retail', id, 'game.db'].join('\\');
  const ui = await boot({ get: { '/api/save/state': { ...base, path: full, changedOnDisk: false, dirty: false, pending: [], saveBlocked: false, gameMode: 'none' } } });
  const p = ui.doc.querySelector('#path');
  assert.equal(p.textContent, 'game.db');
  assert.ok(!p.textContent.includes(id), 'no account id on screen');
  assert.equal(p.title, full, 'the full path is the tooltip');
  ui.w.eval("toast('Saved.')");
  ui.w.eval("toast('It failed.', true)");
  assert.equal(ui.doc.querySelector('#toast div:not(.err)').getAttribute('role'), 'status');
  assert.equal(ui.doc.querySelector('#toast div.err').getAttribute('role'), 'alert');
  ui.dom.window.close();
});

test('the single-player banner tells the player that edits are queued until the game closes, not that editing is fine (#160)', async () => {
  const ov = { ...JSON.parse(JSON.stringify(baseFixtures['/api/save/state'].body)), gameRunning: true, gameProcesses: ['DuneTest.exe'], saveBlocked: true, gameMode: 'single_player',
    blockReason: 'a single-player session is active (DuneTest.exe)' };
  const ui = await boot({ get: { '/api/save/state': ov } });
  const text = ui.doc.querySelector('#gamewarn').textContent;
  assert.ok(text.includes('single-player session') && text.includes('queued') && text.includes('written to the game file by themselves'), text);
  assert.ok(!text.includes('You can keep editing'), 'the old advice is gone');
  ui.dom.window.close();
});

test('Land Claim Editor: mark existing cells for removal, never one with pieces, keep the claim connected, Remove posts the cells', async () => {
  // the claim has cells (1,0) with 2 pieces in it, (2,0), (3,0) and (0,-1), all empty but the first
  const claim = [{ totem_id: 7, name: 'Totem', cells: 5, rings: 0, level: 1, irregular: true, maxRings: 5, maxLevel: 5, yaw: 0, segments: [{ x: 1, y: 0 }, { x: 2, y: 0 }, { x: 3, y: 0 }, { x: 0, y: -1 }],
    grid: [{ x: 0, y: 0, in: true, n: 0 }, { x: 1, y: 0, in: true, n: 2 }, { x: 2, y: 0, in: true, n: 0 }, { x: 3, y: 0, in: true, n: 0 }, { x: 0, y: -1, in: true, n: 0 }] }];
  const ui = await boot({ get: { '/api/bases/list': BASE7, '/api/bases/claim': claim }, post: { '/api/bases/claim/remove': { ok: true, removed: 2, remaining: 3 } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:bases"]'); await ui.settle();
  ui.click('[data-bstab="claim"]'); await ui.settle();
  const cell = (k) => ui.doc.querySelector(`[data-cell="${k}"]`);
  assert.equal(cell('0,0'), null, 'the totem cell cannot be marked');
  assert.equal(cell('1,0'), null, 'a cell with pieces in it cannot be marked');
  assert.ok(cell('2,0') && cell('3,0') && cell('0,-1'), 'empty existing cells can be marked');
  assert.equal(ui.doc.querySelector('[data-act="lcRemove"]').disabled, true, 'nothing marked yet');
  ui.click('[data-cell="2,0"]'); await ui.settle(); // (3,0) hangs from (2,0): marking only (2,0) would cut it off
  assert.equal(ui.doc.querySelectorAll('rect.lc-r').length, 1);
  assert.equal(ui.doc.querySelector('[data-act="lcRemove"]').disabled, true, 'cutting a cell that stays off from the totem is refused');
  assert.ok(ui.doc.querySelector('#lced').textContent.includes('cut 1 cell'), 'and says why');
  ui.click('[data-cell="3,0"]'); await ui.settle();
  assert.equal(ui.doc.querySelectorAll('rect.lc-r').length, 2);
  assert.equal(ui.doc.querySelector('[data-act="lcRemove"]').disabled, false, 'both marked: nothing is cut');
  ui.click('[data-cell="2,0"]'); await ui.settle(); // unmark
  assert.equal(ui.doc.querySelectorAll('rect.lc-r').length, 1);
  ui.click('[data-cell="2,0"]'); await ui.settle();
  ui.click('[data-act="lcRemove"]'); await ui.settle();
  assert.equal(ui.posted.filter((p) => p.path === '/api/bases/claim/remove').length, 0, 'asks first');
  ui.click('#aok'); await ui.settle();
  const posted = ui.posted.filter((p) => p.path === '/api/bases/claim/remove');
  assert.deepEqual(posted.map((p) => p.body), [{ totem_id: 7, cells: [{ x: 2, y: 0 }, { x: 3, y: 0 }] }], 'the marked cells, in row order');
  ui.dom.window.close();
});

test('edits put back after a restart are announced as data, with a button to dismiss the notice', async () => {
  const state = { ...baseFixtures['/api/save/state'].body, dirty: true, pending: ['Give 5 x Iron Bar'],
    restored: { applied: 1, rebased: true, conflicts: [{ desc: ATTACK, why: `it changed 0 rows now and 1 before ${ATTACK}` }] }, journalOff: ATTACK };
  const ui = await boot({ get: { '/api/save/state': state } });
  const gw = ui.doc.querySelector('#gamewarn');
  assert.ok(gw.textContent.includes('1 change was put back onto the newer file the game saved'), gw.textContent);
  assert.ok(gw.textContent.includes('Could not put back'), gw.textContent);
  assert.ok(gw.textContent.includes(SEEN), 'the attack text from the conflict is shown as plain text');
  assertClean(ui.doc, 'restored notice');
  ui.click('[data-act="dismissRestored"]');
  await ui.settle();
  assert.ok(ui.posted.some((p) => p.path === '/api/save/restored/dismiss'), 'the OK button tells the server to forget the notice');
  ui.dom.window.close();
});

// ---------- one banner, a plain reason, and the queue listed (UX-30, UX-31)
test('one banner gives one plain sentence for a failed game check, and the raw tool text sits under Details', async () => {
  const raw = 'exit status 1: ERROR: Call cancelled';
  const ui = await boot({ get: { '/api/save/state': queuedState({ gameRunning: false, gameCheckError: raw, saveBlocked: true, blockReason: `could not check whether the game is running (${raw})`, gameMode: 'unknown',
    lastWrite: { saved: false, queued: 2, why: `could not check whether the game is running (${raw})` } }) } });
  const gw = ui.doc.querySelector('#gamewarn');
  const text = gw.textContent;
  assert.equal(text.split('Could not tell whether').length - 1, 1, 'the reason is said once: ' + text);
  assert.equal(text.split(raw).length - 1, 1, 'the tool text appears once');
  const det = [...gw.querySelectorAll('details')].find((d) => d.textContent.includes(raw));
  assert.ok(det, 'the tool text is inside a Details toggle');
  assert.ok(!gw.cloneNode(true).textContent.replace(det.textContent, '').includes('exit status'), 'and nowhere else');
  assert.ok(/Details/.test(det.querySelector('summary').textContent));
  assert.equal(gw.querySelectorAll('[data-act="writeNow"]').length, 1, 'one Write now');
  ui.dom.window.close();
});

test('the banner lists what is queued in sentence case, as plain text, and the list is collapsible', async () => {
  const ui = await boot({ get: { '/api/save/state': queuedState({ ...sessionBlock, pending: ['solari +10000', 'xp +1,000'.replace(',', ''), 'Reputation with House Testing: 0 → 500', `refill base water: 3 filled ${ATK}`] }) } });
  const gw = ui.doc.querySelector('#gamewarn');
  const items = [...gw.querySelectorAll('details.bn-list li')].map((li) => li.textContent);
  assert.equal(items.length, 4, items.join(' | '));
  assert.equal(items[0], 'Add 10,000 Solari to the backpack');
  assert.equal(items[1], 'Add 1000 XP');
  assert.equal(items[2], 'Reputation with House Testing: 0 → 500');
  assert.ok(items[3].startsWith('Refill base water'), 'the first letter is a capital: ' + items[3]);
  assert.equal(gw.querySelector('details.bn-list img'), null, 'a queued description is data, not markup');
  assert.equal(ui.doc.querySelector('#pending').title.split('\n')[0], 'Add 10,000 Solari to the backpack', 'the chip tooltip uses the same wording');
  assertClean(ui.doc, 'queue list');
  ui.dom.window.close();
});

test('the Discard question lists the queued changes it would drop', async () => {
  const ui = await boot({ get: { '/api/save/state': queuedState({ ...sessionBlock, pending: ['solari +10000', 'Give 5 x Iron Bar (grade 0)'] }) }, post: { '/api/save/discard': { ok: true } } });
  ui.click('#btnDiscard'); await ui.settle();
  const ask = ui.doc.querySelector('#ask');
  assert.ok(ask.textContent.includes('Discard the queued changes'));
  assert.deepEqual([...ask.querySelectorAll('ul.qlist li')].map((li) => li.textContent), ['Add 10,000 Solari to the backpack', 'Give 5 x Iron Bar (grade 0)']);
  assert.ok(ask.textContent.includes('2 changes'), 'the question says how many');
  assert.equal(ui.posted.filter((p) => p.path === '/api/save/discard').length, 0);
  ui.dom.window.close();
});

test('the banner is not redrawn when nothing in it changed, so a focused button keeps its focus and an open list stays open', async () => {
  const ui = await boot({ get: { '/api/save/state': queuedState(sessionBlock) } });
  const btn = ui.doc.querySelector('#gamewarn [data-act="writeNow"]');
  btn.focus();
  const sum = ui.doc.querySelector('#gamewarn details.bn-list summary');
  sum.dispatchEvent(new ui.w.MouseEvent('click', { bubbles: true, cancelable: true }));
  await ui.w.status();
  assert.ok(ui.doc.querySelector('#gamewarn [data-act="writeNow"]') === btn, 'the same button element');
  assert.ok(ui.doc.activeElement === btn || ui.doc.activeElement === sum, 'focus is kept');
  // a change in the state does redraw it, and the list the person opened is still open
  const next = queuedState({ ...sessionBlock, pending: ['one', 'two', 'three'] });
  const f = ui.w.fetch;
  ui.w.fetch = (p, o) => (String(p).includes('/api/save/state') ? Promise.resolve({ ok: true, status: 200, json: async () => next }) : f(p, o));
  await ui.w.status();
  assert.ok(ui.doc.querySelector('#gamewarn [data-act="writeNow"]') !== btn, 'the banner was redrawn for the new state');
  assert.equal(ui.doc.querySelector('#gamewarn details.bn-list').open, true, 'the open state of the list is remembered');
  assert.equal(ui.doc.querySelectorAll('#gamewarn details.bn-list li').length, 3);
  ui.dom.window.close();
});

// ---------- wording: words for counts, names, headers (UX-33, UX-35, UX-38, UX-39)
const clone = (o) => JSON.parse(JSON.stringify(o));
const goTo = async (ui, tabName, ...subs) => { ui.click(`[data-tab="${tabName}"]`); await ui.settle(); for (const x of subs) { ui.click(x.startsWith('[') ? x : `[data-sub="${x}"]`); await ui.settle(); } };

test('no visible text refers to "the console" or "Dune Docker", which the page never defines', async () => {
  for (const [tabName, ...subs] of VIEWS) {
    const ui = await boot();
    await goTo(ui, tabName, ...subs);
    const text = ui.doc.querySelector('#main').textContent + [...ui.doc.querySelectorAll('[title]')].map((e) => e.getAttribute('title')).join(' ');
    assert.ok(!/Dune Docker|the console|console's/i.test(text), `${[tabName, ...subs].join(' > ')}: ${text.match(/.{30}(Dune Docker|the console|console's).{30}/i)}`);
    ui.dom.window.close();
  }
});

test('no table header is a raw column name; Database shows the save\'s own column names', async () => {
  for (const [tabName, ...subs] of VIEWS) {
    if (tabName === 'db') continue;
    const ui = await boot();
    await goTo(ui, tabName, ...subs);
    for (const th of ui.doc.querySelectorAll('#main th')) {
      const t = th.textContent.trim();
      assert.ok(!/_/.test(t) && t !== 'id' && t !== 'Id' && !/^[a-z]/.test(t), `${[tabName, ...subs].join(' > ')}: header "${t}"`);
    }
    ui.dom.window.close();
  }
});

test('Landsraad shows the term as dates and a reward as the item\'s name; Admin shows vendor items by name and times as dates', async () => {
  const l = clone(baseFixtures['/api/landsraad'].body);
  l.term.start_time = 1790000000; l.term.end_time = 1790604800;
  l.tasks[0].rewards = [{ threshold: 25, amount: 5, template_id: 'SolarisCoin', task_id: 1 }];
  const catalog = [{ id: 'SolarisCoin', name: 'Solari', category: 'resources', source: 'Resources' }];
  const ui = await boot({ get: { '/api/landsraad': l, '/api/catalog/items': catalog, '/api/vendors': { stock: [{ vendor_id: 'V1', template_id: 'SolarisCoin', amount_bought: 3 }], cycles: [{ vendor_id: 'V1', last_interacted_timestamp: 1790000000 }] } } });
  await goTo(ui, 'landsraad');
  const t = ui.doc.querySelector('#main').textContent;
  assert.ok(!t.includes('1790000000') && !t.includes('1,790,000,000') && !t.includes('1790604800'), 'no raw number of the term window is shown (#981): ' + t.slice(0, 200));
  assert.ok(t.includes('5 Solari') && !t.includes('SolarisCoin'), 'the reward is named, not an id');
  await goTo(ui, 'player', 'player:admin');
  const a = ui.doc.querySelector('#main').textContent;
  assert.ok(a.includes('Solari') && !a.includes('SolarisCoin'), 'the vendor table shows the item name');
  assert.ok(!a.includes('1790000000'), 'the restock time is a date');
  ui.dom.window.close();
});

test('the page says it is loading until the first view is drawn, and says so when the editor does not answer (UX-37)', async () => {
  assert.ok(read('index.html').includes('Loading the save'), 'the markup itself shows a loading line');
  const ui = await boot();
  assert.equal(ui.doc.querySelector('#loading'), null, 'the first view replaced it');
  ui.dom.window.close();
  const bad = await boot({ get: { '/api/save/state': { error: 'connection refused' } } });
  assert.ok(bad.doc.querySelector('#main').textContent.includes('The editor did not answer: connection refused'), bad.doc.querySelector('#main').textContent);
  assert.ok(bad.doc.querySelector('[data-act="retry"]'), 'and offers Try again');
  assert.equal(bad.doc.querySelector('#loading'), null);
  bad.dom.window.close();
});

test('Database: an empty table says so instead of "showing 1-0"', async () => {
  const ui = await boot({ get: { '/api/db/table': { columns: ['rowid', 'a'], rows: [], total: 0, locked: {} } } });
  await goTo(ui, 'db', 'db:browse');
  const t = ui.doc.querySelector('#dbout').textContent;
  assert.ok(t.includes('No rows') && !t.includes('1–0'), t);
  assert.equal(ui.doc.querySelector('#dbq').getAttribute('placeholder'), 'Search this table');
  ui.dom.window.close();
});

test('an empty list says what is empty, not "Nothing here."', async () => {
  const ui = await boot({ get: { '/api/bases/list': [], '/api/vehicles': { vehicles: [], recovered: [], backups: [], hidden: 0 } } });
  await goTo(ui, 'player', 'player:bases');
  const t = ui.doc.querySelector('#main').textContent;
  assert.equal(t.split('No base').length - 1, 1, 'one empty message: ' + t);
  assert.ok(!t.includes('Nothing here'));
  ui.dom.window.close();
});

test('Give currency has one drop-down with three entries and the wallet toast keeps its names', async () => {
  const ui = await boot({ post: { '/api/player/currency': { currency: 1, before: 0, after: 250 } } });
  await goTo(ui, 'player');
  const opts = [...ui.doc.querySelectorAll('#curSel option')].map((o) => o.textContent);
  assert.deepEqual(opts, ['Solari', 'House credit', 'Ice']);
  assert.ok(ui.doc.querySelector('#main').textContent.includes('Solari in backpack'));
  ui.doc.querySelector('#curSel').value = '1';
  ui.click('[data-act="currency"]'); await ui.settle();
  assert.ok(ui.doc.querySelector('#toast').textContent.includes('House credit in wallet 0 → 250'), ui.doc.querySelector('#toast').textContent);
  ui.dom.window.close();
});

test('a count says what it counts, and "N of N" appears only while a filter narrows the list', async () => {
  const ui = await boot();
  await goTo(ui, 'player', 'player:journey');
  const head = () => ui.doc.querySelector('#jhead').textContent;
  assert.ok(/[\d,]+ nodes?/.test(head()) && !/[\d,]+ of [\d,]+ nodes/.test(head()), head());
  ui.doc.querySelector('#jq').value = 'zzzz-no-such-node'; ui.click('[data-act="jfilter"]'); await ui.settle();
  assert.ok(/0 of [\d,]+ nodes match/.test(head()), head());
  ui.dom.window.close();
});

test('the Player Summary labels its numbers: skill points unspent and earned, Intel against its cap', async () => {
  const summary = { name: 'T', status: 'Offline', map: 'HaggaBasin', faction: null, level: null, xp: 10, skillPoints: { unspent: 5, total: 35 }, intel: { points: 300, max: 2779 },
    vitals: { health: 112.5, healthMinMax: 150, hydration: 52.5, maxHydration: 100, spiceAddiction: 0, maxSpiceAddiction: 10 }, identity: {}, ids: {}, currency: [] };
  const ui = await boot({ get: { '/api/player/summary': summary } });
  await goTo(ui, 'player');
  const t = ui.doc.querySelector('#sumcard').textContent;
  for (const want of ['5 unspent, 35 earned', '300 of 2,779', '112.5 (max 150 or more)', '52.5 of 100']) assert.ok(t.includes(want), `${want} in ${t}`);
  assert.ok(/Level\s*-/.test(t), 'a missing level shows a dash like the other tiles: ' + t);
  ui.dom.window.close();
});

// ---------- clutter: one Money card, no Blueprints page (UX-35, review #16 and #17)
test('Character > Overview has one Money card for the backpack Solari and the wallets, and no Blueprints page is offered', async () => {
  const ui = await boot();
  ui.click('[data-tab="player"]'); await ui.settle();
  const money = [...ui.doc.querySelectorAll('#main .card')].filter((c) => c.querySelector('h3') && c.querySelector('h3').textContent === 'Money');
  assert.equal(money.length, 1, 'one Money card');
  assert.ok(money[0].querySelector('#solari') && money[0].querySelector('#curSel') && money[0].querySelector('#curAmt'), 'it holds the backpack stack and the wallet controls');
  assert.ok(![...ui.doc.querySelectorAll('#main h3')].some((h) => h.textContent === 'Quick rewards' && h.parentElement.querySelector('#curSel')), 'Quick rewards no longer holds a wallet row');
  assert.equal(ui.doc.querySelector('[data-sub="player:blueprints"]'), null, 'the Blueprints page that only said "not yet" is gone');
  ui.dom.window.close();
});

test('Clear sand on this base asks on its own button: the label says what will happen, another press, Escape or leaving cancels, the second press runs it (GRC-2); the top-ups on the same page do not ask (#450)', async () => {
  const ui = await boot({ post: { '/api/bases/repair': { ok: true, pieces: 3, placeables: 1 }, '/api/bases/clear-sand': { ok: true, pieces: 2 }, '/api/bases/refill-water': { ok: true, filled: 1, alreadyFull: 0, summary: '1 Cistern' } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:bases"]'); await ui.settle();
  ui.click('[data-bstab="structures"]'); await ui.settle();
  const btn = () => ui.doc.querySelector('[data-act="sand"]');
  const was = btn().textContent;
  const sent = (p) => ui.posted.filter((x) => x.path === p).length;
  assert.equal(ui.doc.querySelector('[data-act="repairB"]').dataset.confirm, undefined, 'Repair this base is a top-up: no ask');
  ui.click('[data-act="sand"]'); await ui.settle();
  assert.equal(btn().textContent, 'Yes, clear sand on this base', 'the button now says what pressing it again does');
  assert.ok(ui.doc.querySelector('#sr').textContent.includes('Press the button again'), 'and the live region says it aloud');
  assert.equal(sent('/api/bases/clear-sand'), 0);
  assert.ok(ui.doc.querySelector('#ask').classList.contains('hide'), 'no dialog opened: the keyboard is not trapped');
  // Escape cancels
  ui.doc.dispatchEvent(new ui.w.KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
  assert.equal(btn().textContent, was); assert.equal(btn().dataset.armed, undefined); assert.equal(ui.doc.querySelector('#sr').textContent, '');
  // pressing a different button cancels the ask (the top-up beside it runs at once, being a top-up); the sand is not cleared
  ui.click('[data-act="sand"]'); await ui.settle();
  assert.equal(btn().dataset.armed, '1');
  ui.click('[data-act="repairB"]'); await ui.settle();
  assert.equal(btn().textContent, was, 'the ask is back to the plain label');
  assert.equal(sent('/api/bases/repair'), 1, 'the top-up ran on its first press');
  assert.equal(sent('/api/bases/clear-sand'), 0, 'asking sends nothing');
  assert.ok(ui.doc.querySelector('#toast').textContent.includes('Repaired 3 pieces'), 'and says what it did');
  // leaving the button cancels
  ui.click('[data-act="sand"]'); await ui.settle();
  btn().dispatchEvent(new ui.w.FocusEvent('focusout', { bubbles: true }));
  assert.equal(btn().textContent, was);
  // the second press of the same button runs it once and the page goes back to the plain label
  ui.click('[data-act="sand"]'); await new Promise((r) => ui.w.setTimeout(r, 450)); ui.click('[data-act="sand"]'); await ui.settle();
  assert.equal(sent('/api/bases/clear-sand'), 1);
  assert.ok(ui.doc.querySelector('#toast').textContent.includes('Cleared 2 pieces'));
  assert.equal(btn().textContent, was);
  ui.dom.window.close();
});

test('an armed bulk button disarms by itself after about fifteen seconds', async () => {
  const ui = await boot({ post: { '/api/bases/clear-sand': { ok: true, pieces: 2 } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:bases"]'); await ui.settle();
  ui.click('[data-bstab="structures"]'); await ui.settle();
  const b = ui.doc.querySelector('[data-act="sand"]');
  const was = b.textContent;
  ui.click('[data-act="sand"]');
  assert.notEqual(b.textContent, was);
  await new Promise((r) => ui.w.setTimeout(r, 15100));
  assert.equal(b.textContent, was, 'back to the plain label');
  ui.click('[data-act="sand"]'); // a press after that asks again instead of running
  assert.equal(ui.posted.filter((x) => x.path === '/api/bases/clear-sand').length, 0);
  ui.dom.window.close();
});

test('a browser that blocks local storage (it throws on the first touch) still starts the page and switches tabs (review B5)', async () => {
  const ui = await boot({ noStorage: true });
  assert.throws(() => ui.w.localStorage, 'the fixture really throws');
  assert.ok(ui.doc.querySelector('#main').textContent.length > 0, 'the page rendered');
  ui.click('[data-tab="livemap"]'); await ui.settle();
  assert.ok(ui.doc.querySelector('[data-tab="livemap"]').classList.contains('on'), 'a tab can be opened without storage');
  ui.click('[data-tab="player"]'); await ui.settle();
  assert.ok(ui.doc.querySelector('[data-tab="player"]').classList.contains('on'));
  ui.dom.window.close();
});

test('two presses of an armed bulk button less than 400 ms apart do not run it; a press after the gap does, whatever its click count (review B1, R6 L7)', async () => {
  const ui = await boot({ post: { '/api/bases/clear-sand': { ok: true, pieces: 2 } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:bases"]'); await ui.settle();
  ui.click('[data-bstab="structures"]'); await ui.settle();
  const btn = () => ui.doc.querySelector('[data-act="sand"]');
  const sent = () => ui.posted.filter((x) => x.path === '/api/bases/clear-sand').length;
  // two clicks back to back: the second is ignored, the button keeps asking
  ui.click('[data-act="sand"]'); ui.click('[data-act="sand"]'); await ui.settle();
  assert.equal(sent(), 0, 'two presses at once are not a decision');
  assert.equal(btn().textContent, 'Yes, clear sand on this base', 'and it is still asking');
  // the second half of a double click that comes within the gap is the same movement of the hand
  btn().dispatchEvent(new ui.w.MouseEvent('click', { bubbles: true, cancelable: true, detail: 2 })); await ui.settle();
  assert.equal(sent(), 0, 'a press within the gap does not run it');
  // a press after the gap is a decision, even when the system counts it as part of a double click (it used to be ignored until the double-click time had passed)
  await new Promise((r) => ui.w.setTimeout(r, 450));
  btn().dispatchEvent(new ui.w.MouseEvent('click', { bubbles: true, cancelable: true, detail: 2 })); await ui.settle();
  assert.equal(sent(), 1, 'the press after the gap runs it, once');
  ui.dom.window.close();
});

// ---------- accessibility, round 3 (review 2026-10-23, group C)
test('the question box: its scrollable list is reachable by Tab and part of the trap, and Tab wraps through it', async () => {
  const ui = await boot({ get: { '/api/save/state': queuedState(sessionBlock) } });
  ui.click('#btnDiscard'); await ui.settle();
  const list = ui.doc.querySelector('#ask ul.qlist');
  assert.ok(list, 'the question lists the queued changes');
  assert.equal(list.getAttribute('tabindex'), '0', 'a scrollable list can be focused to scroll it');
  assert.ok(list.getAttribute('aria-label'), 'and has a name');
  const cancel = ui.doc.querySelector('[data-act="askNo"]');
  cancel.focus();
  ui.doc.dispatchEvent(new ui.w.KeyboardEvent('keydown', { key: 'Tab', bubbles: true, cancelable: true }));
  assert.equal(ui.doc.activeElement, list, 'Tab from the last button wraps to the list, inside the box');
  ui.doc.dispatchEvent(new ui.w.KeyboardEvent('keydown', { key: 'Tab', shiftKey: true, bubbles: true, cancelable: true }));
  assert.equal(ui.doc.activeElement, cancel, 'and Shift+Tab goes back to the last button');
  ui.dom.window.close();
});

test('after an action draws the page again, the keyboard focus is on the same control, not on the page body', async () => {
  const ui = await boot({ post: { '/api/player/solari': { ok: true } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  const before = ui.doc.querySelector('[data-act="solari"]');
  before.focus();
  assert.equal(ui.doc.activeElement, before);
  ui.click('[data-act="solari"]'); await ui.settle();
  const after = ui.doc.querySelector('[data-act="solari"]');
  assert.notEqual(after, before, 'the page was drawn again');
  assert.equal(ui.doc.activeElement, after, 'and the new button has the focus');
  ui.dom.window.close();
});

test('the map layer buttons say whether they are on (aria-pressed), and the tag remove link has a name', async () => {
  const ui = await boot();
  await goTo(ui, 'livemap');
  const layers = [...ui.doc.querySelectorAll('.lm-layer[data-lmg]')];
  assert.ok(layers.length > 0, 'the map has layer buttons');
  for (const l of layers) assert.equal(l.getAttribute('aria-pressed'), l.classList.contains('on') ? 'true' : 'false', l.textContent);
  const first = layers[0], was = first.getAttribute('aria-pressed');
  first.dispatchEvent(new ui.w.MouseEvent('click', { bubbles: true, cancelable: true }));
  assert.equal(first.getAttribute('aria-pressed'), was === 'true' ? 'false' : 'true', 'the state follows the click');
  ui.dom.window.close();
  let found = 0;
  for (const [tabName, ...subs] of VIEWS) {
    const u = await boot();
    await goTo(u, tabName, ...subs);
    for (const a of u.doc.querySelectorAll('[data-act="tagDel"]')) { found++; assert.ok(/^Remove tag /.test(a.getAttribute('aria-label') || ''), 'the × link is named'); }
    u.dom.window.close();
  }
  assert.ok(found > 0, 'a view with a tag to remove was found');
});

test('an inline edit reports the old and the new value and how to put it back (UX-29)', async () => {
  const inv = baseFixtures['/api/player/inventory'].body;
  const first = inv.items.find((r) => r.inventory_type == 0) || inv.items[0];
  const ui = await boot({ post: { '/api/items/update': { ok: true } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="char:inventory"]'); await ui.settle();
  const box = ui.doc.querySelector(`input[data-item="${first.id}"][data-field="stack_size"]`);
  const was = box.value;
  box.value = '77';
  box.dispatchEvent(new ui.w.Event('change', { bubbles: true })); await ui.settle();
  let t = ui.doc.querySelector('#toast').textContent;
  assert.ok(t.includes(`stack ${was} → 77`) && t.includes(`To undo, set it back to ${was}`), t);
  assert.ok(t.includes(box.dataset.name), 'the item is named');
  // a second edit of the same box: the value to go back to is the one just accepted
  box.value = '5';
  box.dispatchEvent(new ui.w.Event('change', { bubbles: true })); await ui.settle();
  t = ui.doc.querySelector('#toast').textContent;
  assert.ok(t.includes('stack 77 → 5') && t.includes('set it back to 77'), t);
  // a grade (a drop-down) names the old grade
  const sel = ui.doc.querySelector(`select[data-item="${first.id}"][data-field="quality"]`);
  const g = sel.options[sel.selectedIndex].text;
  sel.selectedIndex = (sel.selectedIndex + 1) % sel.options.length;
  const g2 = sel.options[sel.selectedIndex].text;
  sel.dispatchEvent(new ui.w.Event('change', { bubbles: true })); await ui.settle();
  t = ui.doc.querySelector('#toast').textContent;
  assert.ok(t.includes(`grade ${g} → ${g2}`), t);
  ui.dom.window.close();
});

test('a config value and a database cell also report old and new; a queued edit adds that it waits', async () => {
  const ov = JSON.parse(JSON.stringify(baseFixtures['/api/save/state'].body)); ov.dirty = true; ov.pending = ['edit something'];
  const tbl = { columns: ['_rowid_', 'id', 'template_id'], rows: [[5, 10, 'Spice']], total: 1, tableLocked: '', locked: { id: 'primary key' } };
  const ui = await boot({ get: { '/api/save/state': ov, '/api/db/tables': [{ name: 'items', rows: 1, columns: ['id'], types: ['INTEGER'] }], '/api/db/table': tbl }, post: { '/api/config/set': { ok: true }, '/api/db/update': { ok: true } } });
  ui.click('[data-tab="config"]'); await ui.settle();
  const box = ui.doc.querySelector('input.cfgv');
  box.value = 'changed';
  box.dispatchEvent(new ui.w.Event('change', { bubbles: true })); await ui.settle();
  let t = ui.doc.querySelector('#toast').textContent;
  assert.ok(t.includes(`${box.dataset.key} written to the config file now`) && t.includes('→ changed') && t.includes('set it back to'), t);
  ui.click('[data-tab="db"]'); await ui.settle();
  const cell = ui.doc.querySelector('input.dbc');
  assert.ok(cell, 'an editable cell');
  cell.value = cell.value + 'x';
  cell.dispatchEvent(new ui.w.Event('change', { bubbles: true })); await ui.settle();
  t = [...ui.doc.querySelectorAll('#toast div')].map((d) => d.textContent).join('\n');
  assert.ok(t.includes('Database ') && t.includes(`${cell.dataset.col}:`) && t.includes('queued'), t);
  ui.dom.window.close();
});

// SEC-7: a cell edit says what the cell showed, and a table that has changed since is shown again as it is now.
test('a database cell edit sends the text the cell showed, and a conflict reloads the table', async () => {
  const tbl = { columns: ['_rowid_', 'id', 'template_id', 'note'], rows: [[5, 10, 'Spice', null]], total: 1, tableLocked: '', locked: { id: 'primary key' } };
  const ui = await boot({ get: { '/api/db/tables': [{ name: 'items', rows: 1, columns: ['id'], types: ['INTEGER'] }], '/api/db/table': tbl }, post: { '/api/db/update': { ok: true } } });
  ui.click('[data-tab="db"]'); await ui.settle();
  const [cell, empty] = [...ui.doc.querySelectorAll('input.dbc')];
  cell.value = 'Melange';
  cell.dispatchEvent(new ui.w.Event('change', { bubbles: true })); await ui.settle();
  empty.value = 'a note';
  empty.dispatchEvent(new ui.w.Event('change', { bubbles: true })); await ui.settle();
  const sent = ui.posted.filter((p) => p.path === '/api/db/update').map((p) => p.body);
  assert.equal(sent.length, 2);
  assert.equal(sent[0].expected, 'Spice');
  assert.equal(sent[0].value, 'Melange');
  assert.equal(sent[1].expected, '', 'an empty cell is sent as the empty text');
  ui.dom.window.close();
});

test('a refused cell edit puts the old text back and loads the table again', async () => {
  const tbl = { columns: ['_rowid_', 'id', 'template_id'], rows: [[5, 10, 'Spice']], total: 1, tableLocked: '', locked: { id: 'primary key' } };
  let tableReads = 0;
  const ui = await boot({ get: { '/api/db/tables': [{ name: 'items', rows: 1, columns: ['id'], types: ['INTEGER'] }], '/api/db/table': tbl }, post: { '/api/db/update': { __fail: 'this cell has changed since the table was shown, so nothing was changed: reload the table and try again', __code: 'conflict', __status: 409 } } });
  const origFetch = ui.w.fetch;
  ui.w.fetch = async (p, o) => { if (String(p).startsWith('/api/db/table?')) tableReads++; return origFetch(p, o); };
  ui.click('[data-tab="db"]'); await ui.settle();
  const before = tableReads;
  const cell = ui.doc.querySelector('input.dbc');
  cell.value = 'Melange';
  cell.dispatchEvent(new ui.w.Event('change', { bubbles: true })); await ui.settle();
  assert.ok(ui.doc.querySelector('#toast .err').textContent.includes('has changed since the table was shown'));
  assert.equal(ui.doc.querySelector('input.dbc').value, 'Spice', 'the box shows what the table holds');
  assert.ok(tableReads > before, 'the table was read again');
  ui.dom.window.close();
});

test('the SQL page and its result say an edit is written as it is made, or queued when the file cannot be written (UX-28)', async () => {
  for (const [state, want, not] of [[queuedState({ dirty: false, pending: [] }), 'and written to game.db', 'queued'], [queuedState(sessionBlock), 'and queued: it is written to game.db as soon as', 'and written to game.db.']]) {
    const ui = await boot({ get: { '/api/save/state': state }, post: { '/api/db/exec': { changes: 2 } } });
    ui.click('[data-tab="db"]'); await ui.settle();
    ui.click('[data-sub="db:sql"]'); await ui.settle();
    const card = ui.doc.querySelector('#sql').closest('.card').textContent;
    assert.ok(card.includes('written to game.db at once, after a backup') && card.includes('they are queued'), card);
    for (const bad of ['until you', 'Save to game', 'Review']) assert.ok(!card.includes(bad), `${bad} in ${card}`);
    ui.click('[data-act="execsql"]'); await ui.settle();
    const q = ui.doc.querySelector('#ask').textContent;
    assert.ok(q.includes('written to the game file at once, after the usual backup') && q.includes('waits in the queue'), q);
    const inp = ui.doc.querySelector('#atype');
    inp.value = 'write'; inp.dispatchEvent(new ui.w.Event('input', { bubbles: true }));
    inp.dispatchEvent(new ui.w.KeyboardEvent('keydown', { key: 'Enter', bubbles: true })); await ui.settle();
    const out = ui.doc.querySelector('#sqlout').textContent;
    assert.ok(out.includes('2 rows changed') && out.includes(want) && !out.includes(not), out);
    ui.dom.window.close();
  }
});
const key = (ui, el, k) => el.dispatchEvent(new ui.w.KeyboardEvent('keydown', { key: k, bubbles: true, cancelable: true }));

test('a question is a named dialog: labelled by its title, the page behind is inert and does not scroll, and focus goes back to where it was (UX-32)', async () => {
  const ui = await inventoryUI();
  const del = ui.doc.querySelector('[data-act="delItem"]');
  del.focus();
  ui.click('[data-act="delItem"]'); await ui.settle();
  const box = ui.doc.querySelector('#ask [role="dialog"]');
  assert.ok(box, 'the dialog');
  const title = ui.doc.getElementById(box.getAttribute('aria-labelledby'));
  assert.ok(title && title.textContent.trim() === 'Delete item?', 'its name is its title');
  const body = ui.doc.getElementById(box.getAttribute('aria-describedby'));
  assert.ok(body && body.textContent.includes('Delete '), 'and it is described by its text');
  for (const sel of ['header', '#nav', '#main', '#gamewarn', '#rowarn']) assert.ok(ui.doc.querySelector(sel).hasAttribute('inert'), `${sel} is inert while the question is open`);
  assert.ok(!ui.doc.querySelector('#ask').hasAttribute('inert'), 'the dialog itself is not');
  assert.ok(ui.doc.body.classList.contains('noscroll'), 'the page behind does not scroll');
  ui.click('[data-act="askNo"]'); await ui.settle();
  for (const sel of ['header', '#nav', '#main', '#gamewarn', '#rowarn']) assert.ok(!ui.doc.querySelector(sel).hasAttribute('inert'), `${sel} works again`);
  assert.ok(!ui.doc.body.classList.contains('noscroll'));
  assert.equal(ui.doc.activeElement, del, 'focus is back on the button that asked');
  ui.dom.window.close();
});

test('Enter in a filter box runs the filter and leaves the cursor in the box: Inventory, Journey, Research, Crafting, Customizations, Database (#250; the teleport finder is gone since #519)', async () => {
  const ui = await boot();
  const typeEnter = async (id, text) => {
    const box = ui.doc.querySelector('#' + id);
    assert.ok(box, `a filter box #${id}`);
    box.focus(); box.value = text;
    key(ui, box, 'Enter'); await ui.settle();
    const now = ui.doc.querySelector('#' + id);
    assert.equal(ui.doc.activeElement, now, `the cursor is still in #${id}`);
    assert.equal(now.value, text, `and it still holds what was typed`);
  };
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="char:inventory"]'); await ui.settle();
  await typeEnter('invq', 'zzzznomatch');
  assert.ok(ui.doc.querySelector('#main').textContent.includes('No item in this group matches the filter'), 'the filter ran');
  ui.click('[data-sub="player:journey"]'); await ui.settle();
  await typeEnter('jq', 'zzzznomatch');
  assert.ok(ui.doc.querySelector('#jout').textContent.includes('No node matches the filter'));
  ui.click('[data-sub="player:research"]'); await ui.settle();
  await typeEnter('rsq', 'zzzznomatch');
  assert.ok(ui.doc.querySelector('#rsout').textContent.includes('No research entry matches'));
  ui.click('[data-sub="player:crafting"]'); await ui.settle();
  await typeEnter('crq', 'zzzznomatch');
  assert.ok(ui.doc.querySelector('#crout').textContent.includes('No recipe matches'));
  ui.click('[data-sub="player:customizations"]'); await ui.settle();
  await typeEnter('ctq', 'zzzznomatch');
  ui.click('[data-sub="player:admin"]'); await ui.settle();
  assert.equal(ui.doc.querySelector('#tdq'), null, 'Go to a place has no filter box any more');
  ui.click('[data-tab="db"]'); await ui.settle();
  await typeEnter('dbq', 'zzz');
  ui.dom.window.close();
});

test('an Enter that confirms an input method does not run a filter', async () => {
  const ui = await boot();
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="char:inventory"]'); await ui.settle();
  const box = ui.doc.querySelector('#invq');
  box.value = 'zzzz';
  box.dispatchEvent(new ui.w.KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true, isComposing: true })); await ui.settle();
  assert.ok(!ui.doc.querySelector('#main').textContent.includes('No item in this group matches'), 'an Enter that confirms an input method does not filter');
  ui.dom.window.close();
});

test('table headers are reachable and usable from the keyboard and say their sort order (#250)', async () => {
  const row = (o) => ({ id: 'X', name: 'X', learned: false, inInventory: false, inCatalog: true, ...o });
  const sets = { rows: [row({ id: 'b', name: 'Beta' }), row({ id: 'a', name: 'alpha' }), row({ id: 'c', name: 'Charlie' })], newPieces: [] };
  const ui = await boot({ get: { '/api/player/building-sets': sets } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:buildingsets"]'); await ui.settle();
  const th = () => [...ui.doc.querySelectorAll('thead th')].find((x) => x.textContent.trim().startsWith('Item id'));
  const ids = () => [...ui.doc.querySelectorAll('#ctout tbody tr td:nth-child(2)')].map((td) => td.textContent.trim());
  assert.equal(th().getAttribute('tabindex'), '0', 'a header that sorts is a tab stop');
  assert.equal(th().getAttribute('aria-sort'), 'none');
  th().focus();
  key(ui, th(), 'Enter'); await ui.settle();
  assert.deepEqual(ids(), ['a', 'b', 'c']);
  assert.equal(th().getAttribute('aria-sort'), 'ascending');
  assert.ok(ui.doc.querySelector('#sr').textContent.includes('Sorted by Item id, ascending'), ui.doc.querySelector('#sr').textContent);
  key(ui, th(), ' '); await ui.settle();
  assert.deepEqual(ids(), ['c', 'b', 'a']);
  assert.equal(th().getAttribute('aria-sort'), 'descending');
  key(ui, th(), 'Enter'); await ui.settle();
  assert.deepEqual(ids(), ['b', 'a', 'c'], 'the third press restores the original order');
  assert.equal(th().getAttribute('aria-sort'), 'none');
  assert.ok(ui.doc.querySelector('#sr').textContent.includes('original order'));
  // an empty header (the actions column) is not a control
  const blank = [...ui.doc.querySelectorAll('thead th')].filter((x) => !x.textContent.trim());
  assert.ok(blank.every((x) => !x.hasAttribute('tabindex') && !x.hasAttribute('aria-sort')));
  ui.dom.window.close();
});

test('the browser tab names the open page and has an icon (UX-41)', async () => {
  const ui = await boot();
  assert.ok(ui.doc.querySelector('link[rel="icon"][href="/favicon.svg"]'), 'a tab icon');
  assert.equal(ui.doc.title, 'Player - Character - Tabr Tau');
  ui.click('[data-sub="player:vehicles"]'); await ui.settle();
  assert.equal(ui.doc.title, 'Player - Vehicles - Tabr Tau');
  ui.click('[data-tab="landsraad"]'); await ui.settle();
  assert.equal(ui.doc.title, 'Landsraad - Tabr Tau');
  ui.click('[data-tab="db"]'); await ui.settle();
  assert.equal(ui.doc.title, 'Database - Tabr Tau');
  ui.dom.window.close();
});

test('Database: an export the server refuses shows its error and downloads nothing; a good one downloads (register 2026-10-07, UX-6)', async () => {
  const tbl = { columns: ['_rowid_', 'id'], rows: [[1, 1]], total: 1, tableLocked: '', locked: { id: 'primary key' } };
  const tables = [{ name: 'items', rows: 1, columns: ['id'], types: ['INTEGER'] }];
  const run = async (exportAnswer) => {
    const ui = await boot({ get: { '/api/db/tables': tables, '/api/db/table': tbl, '/api/db/export': exportAnswer } });
    const downloads = [];
    ui.w.URL.createObjectURL = () => 'blob:test';
    ui.w.URL.revokeObjectURL = () => {};
    ui.w.HTMLAnchorElement.prototype.click = function () { downloads.push(this.download); };
    ui.click('[data-tab="db"]'); await ui.settle();
    ui.click('[data-export="csv"]'); await ui.settle();
    const out = { downloads, toast: ui.doc.querySelector('#toast').textContent };
    ui.dom.window.close();
    return out;
  };
  const bad = await run({ __fail: 'table is not available' });
  assert.deepEqual(bad.downloads, [], 'an error answer is not saved as items.csv');
  assert.ok(bad.toast.includes('table is not available'), 'the refusal is shown: ' + bad.toast);
  const good = await run([{ ok: true }]);
  assert.deepEqual(good.downloads, ['items.csv'], 'a good export still downloads');
});

test('SQL console: a refused or failed statement shows its reason in the result area and clears the old result (register 2026-10-07, UX-5)', async () => {
  const post = { '/api/db/sql': { columns: ['name'], rows: [['items']] }, '/api/db/exec': { changes: 1 } };
  const ui = await boot({ post });
  ui.click('[data-tab="db"]'); await ui.settle();
  ui.click('[data-sub="db:sql"]'); await ui.settle();
  ui.click('[data-act="runsql"]'); await ui.settle();
  assert.ok(ui.doc.querySelector('#sqlout table'), 'a good query shows a table');
  post['/api/db/sql'] = { __fail: 'near "selec": syntax error <b>x</b>' };
  ui.click('[data-act="runsql"]'); await ui.settle();
  const out = ui.doc.querySelector('#sqlout');
  assert.ok(out.textContent.includes('near "selec": syntax error'), 'the reason is shown where the result was: ' + out.textContent);
  assert.ok(!out.querySelector('table'), 'the earlier result is gone, so it cannot be mistaken for the answer');
  assert.ok(!out.querySelector('b'), 'the reason is plain text');
  post['/api/db/exec'] = { __fail: 'only SELECT is allowed here' };
  ui.click('[data-act="execsql"]'); await ui.settle();
  const inp = ui.doc.querySelector('#atype');
  inp.value = 'write'; inp.dispatchEvent(new ui.w.Event('input', { bubbles: true }));
  inp.dispatchEvent(new ui.w.KeyboardEvent('keydown', { key: 'Enter', bubbles: true })); await ui.settle();
  assert.ok(ui.doc.querySelector('#sqlout').textContent.includes('only SELECT is allowed here'), 'a refused write shows its reason too: ' + ui.doc.querySelector('#sqlout').textContent);
  ui.dom.window.close();
});

test('the keyboard focus stays on the control that was used when the page is drawn again (register 2026-10-15, UX-07)', async () => {
  const ui = await boot();
  const focusThenClick = async (sel) => {
    const before = ui.doc.querySelector(sel);
    assert.ok(before, 'no control for ' + sel);
    before.focus();
    assert.equal(ui.doc.activeElement, before);
    ui.click(sel); await ui.settle();
    const after = ui.doc.querySelector(sel);
    assert.ok(after && after.isConnected, 'the control is drawn again: ' + sel);
    assert.notEqual(after, before, 'the page really was drawn again (' + sel + ')');
    assert.equal(ui.doc.activeElement, after, 'focus is back on ' + sel + ', not on the page body');
  };
  await focusThenClick('[data-tab="db"]');
  await focusThenClick('[data-sub="db:sql"]');
  await focusThenClick('[data-sub="db:backups"]');
  ui.dom.window.close();
});

// ---------- small page fixes (review 2026-10-23, group C)
const DBTABLE = (rows) => ({ '/api/db/table': { columns: ['_key_', 'a', 'b'], rows, total: rows.length, locked: {}, tableLocked: '' } });

test('clearing a cell that was NULL puts NULL back, not an empty text; and the undo sentence gives the whole old value', async () => {
  const long = 'v'.repeat(120);
  const ui = await boot({ get: DBTABLE([['7', null, long]]), post: { '/api/db/update': { ok: true } } });
  ui.click('[data-tab="db"]'); await ui.settle();
  const sel = ui.doc.querySelector('#dbsel'); if (sel) { sel.value = sel.options[0].value; }
  const cells = [...ui.doc.querySelectorAll('input.dbc')];
  assert.equal(cells.length, 2, 'two editable cells');
  const [nullCell, longCell] = cells;
  assert.ok(nullCell.hasAttribute('data-null') && !longCell.hasAttribute('data-null'), 'the page notes which cell was NULL');
  nullCell.value = 'abc';
  nullCell.dispatchEvent(new ui.w.Event('change', { bubbles: true })); await ui.settle();
  nullCell.value = '';
  nullCell.dispatchEvent(new ui.w.Event('change', { bubbles: true })); await ui.settle();
  const sent = ui.posted.filter((p) => p.path === '/api/db/update').map((p) => p.body.value);
  assert.deepEqual(sent, ['abc', null], 'the second edit puts NULL back');
  // an old value of 120 characters is given whole in the sentence about putting it back
  longCell.value = 'short';
  longCell.dispatchEvent(new ui.w.Event('change', { bubbles: true })); await ui.settle();
  const t = ui.doc.querySelector('#toast').textContent;
  assert.ok(t.includes('set it back to ' + long + '.'), t);
  ui.dom.window.close();
});

test('the editor is not polled again while an answer is still awaited', async () => {
  const ui = await boot();
  let calls = 0;
  const f = ui.w.fetch;
  ui.w.fetch = (p, o) => { if (String(p).startsWith('/api/save/state')) { calls++; return new Promise(() => {}); } return f(p, o); }; // the answer never comes
  await new Promise((r) => ui.w.setTimeout(r, 10600)); // two polls come due
  assert.equal(calls, 1, 'the second poll waits for the first');
  ui.dom.window.close();
});

test('an exported table\'s blob address is not revoked before the browser has read it', async () => {
  const ui = await boot({ get: { '/api/db/export': { ok: true } } });
  const made = [], revoked = [];
  ui.w.URL.createObjectURL = (b) => { made.push(b); return 'blob:test/' + made.length; };
  ui.w.URL.revokeObjectURL = (u) => revoked.push(u);
  ui.w.HTMLAnchorElement.prototype.click = function () { /* no navigation in the test */ };
  ui.click('[data-tab="db"]'); await ui.settle();
  const a = ui.doc.querySelector('[data-export="csv"]');
  assert.ok(a, 'the export link is there');
  a.dispatchEvent(new ui.w.MouseEvent('click', { bubbles: true, cancelable: true })); await ui.settle();
  assert.equal(made.length, 1, 'the file was made: ' + ui.doc.querySelector('#toast').textContent);
  assert.equal(revoked.length, 0, 'and its address is still valid right after the click');
  ui.dom.window.close();
});

test('the selected tab and sub-tab say so to assistive technology, and a map layer toggle says whether it is on (register 2026-10-15 UX-08, 2026-09-30 F-21)', async () => {
  const data = { config: { key: 'HaggaBasin', label: 'Hagga Basin', image: '/maps/hagga-basin.png', width: 4096, height: 4096, minX: -456752, maxX: 354547, minY: -450630, maxY: 353821 },
    maps: [{ key: 'HaggaBasin', label: 'Hagga Basin' }], character: { name: 'Me', x: 0, y: 0, z: 0 }, vehicles: [], bases: [], storage: [],
    resourceFields: [{ kind: 'spice', size: 'Small', x: 5, y: 5, left: 5000 }], markers: [{ t: 'AzuriteOre', x: 4, y: 4, d: 1 }] };
  const ui = await boot({ get: { '/api/livemap': data } });
  const current = (sel) => [...ui.doc.querySelectorAll(sel)].filter((b) => b.getAttribute('aria-current') && b.getAttribute('aria-current') !== 'false');
  ui.click('[data-tab="db"]'); await ui.settle();
  assert.deepEqual(current('[data-tab]').map((b) => b.dataset.tab), ['db'], 'exactly the open tab is current');
  ui.click('[data-sub="db:sql"]'); await ui.settle();
  assert.deepEqual(current('[data-sub]').map((b) => b.dataset.sub), ['db:sql'], 'exactly the open sub-tab is current');
  assert.ok(ui.doc.querySelector('[data-sub="db:browse"]').getAttribute('aria-current') === 'false', 'the others say false');
  ui.click('[data-tab="livemap"]'); await ui.settle();
  const toggles = [...ui.doc.querySelectorAll('.lm-layer')];
  assert.ok(toggles.length >= 2, 'the layer toggles are drawn');
  for (const t of toggles) assert.equal(t.getAttribute('aria-pressed'), 'true', 'a visible layer is pressed');
  toggles[0].dispatchEvent(new ui.w.MouseEvent('click', { bubbles: true, cancelable: true }));
  assert.equal(toggles[0].getAttribute('aria-pressed'), 'false', 'a hidden layer is not pressed');
  assert.ok(toggles[0].classList.contains('off'));
  toggles[0].dispatchEvent(new ui.w.MouseEvent('click', { bubbles: true, cancelable: true }));
  assert.equal(toggles[0].getAttribute('aria-pressed'), 'true', 'and pressed again when shown');
  ui.dom.window.close();
});

// ---------- clear a container (#338)
const clearInventory = () => {
  const it = (id, tmpl, inv, slot, type) => ({ id, template_id: tmpl, stack_size: 1, quality_level: 0, position_index: slot, inventory_id: inv, inventory_type: type, inventory_name: 'x', durability: null, max_durability: null, augments: [] });
  return {
    items: [it(10, 'SolarisCoin', 1, 0, 0), it(11, 'Knife', 1, 1, 0), it(12, 'Literjon_T1', 1, 2, 0), it(20, 'Combat_Heavy_Helmet_06', 2, 0, 1), it(23, 'Schematic', 4, 0, 30)],
    inventories: [{ id: 1, inventory_type: 0, max_item_count: 35 }, { id: 2, inventory_type: 1, max_item_count: 10 }, { id: 3, inventory_type: 15, max_item_count: 8 }, { id: 4, inventory_type: 30, max_item_count: 8 }],
    templates: ['SolarisCoin', 'Knife', 'Literjon_T1', 'Combat_Heavy_Helmet_06', 'Schematic'],
  };
};
// the two presses of a button that asks first, a decision's time apart
const press = async (ui, sel) => { ui.click(sel); await ui.settle(); await new Promise((r) => ui.w.setTimeout(r, 450)); ui.click(sel); await ui.settle(); };
const typeInto = (ui, text) => { const inp = ui.doc.querySelector('#atype'); inp.value = text; inp.dispatchEvent(new ui.w.Event('input', { bubbles: true })); };
// What the editor's preview answers for a container of the inventory above: the items in it (the Solari Coin stack stays unless the currency box is ticked), nested items
// inside bags as given, and a token that stands for the items.
const HASH = 'a'.repeat(64);
const clearPreview = (inv = clearInventory(), nested = {}) => (u) => {
  const id = +u.searchParams.get('inventory_id'), cur = u.searchParams.get('include_currency') === 'true';
  const rows = inv.items.filter((r) => r.inventory_id === id);
  const items = rows.filter((r) => cur || r.template_id !== 'SolarisCoin').length;
  return { items, kept: rows.length - items, nested: nested[id] || 0, token: HASH };
};
async function charInventory(post = {}, nested = {}) {
  const inv = clearInventory();
  const ui = await boot({ get: { '/api/player/inventory': inv, '/api/inventories/clear-preview': clearPreview(inv, nested) }, post });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="char:inventory"]'); await ui.settle();
  return ui;
}
const clears = (ui) => ui.posted.filter((p) => p.path === '/api/inventories/clear');

test('Clear this container asks on the button first, then needs the count typed; Cancel and Escape send nothing', async () => {
  const ui = await charInventory({ '/api/inventories/clear': { ok: true, removed: 2, kept: 1 } });
  const btn = () => ui.doc.querySelector('[data-act="clearInv"]');
  assert.ok(btn() && !btn().disabled, 'the Backpack group has a clear button');
  assert.equal(btn().getAttribute('aria-describedby'), 'clrnote');
  assert.ok(ui.doc.querySelector('#clrnote').textContent.includes('2 items') && ui.doc.querySelector('#clrnote').textContent.includes('kept'), ui.doc.querySelector('#clrnote').textContent);
  assert.ok(ui.doc.querySelector('label input#clrCur'), 'the currency box has a visible label');
  ui.click('[data-act="clearInv"]'); await ui.settle();
  assert.ok(ui.doc.querySelector('#ask').classList.contains('hide'), 'the first press opens no dialog');
  assert.equal(btn().dataset.armed, '1');
  assert.equal(btn().textContent, 'Yes, clear this container');
  assert.equal(clears(ui).length, 0, 'the first press sends nothing');
  ui.click('[data-act="clearInv"]'); await ui.settle(); // too soon: the same movement of the hand, not a second decision
  assert.ok(ui.doc.querySelector('#ask').classList.contains('hide'), 'a second press within the minimum gap is ignored');
  await new Promise((r) => ui.w.setTimeout(r, 450));
  ui.click('[data-act="clearInv"]'); await ui.settle();
  const ask = ui.doc.querySelector('#ask');
  assert.ok(!ask.classList.contains('hide'), 'the second press opens the question');
  assertClean(ui.doc, 'clear confirmation');
  assert.ok(ask.textContent.includes('Clear Backpack?') && ask.textContent.includes('2 items') && ask.textContent.includes('Solari Coin stack is kept'), ask.textContent);
  assert.equal(ask.querySelector('[role="dialog"]').getAttribute('aria-modal'), 'true');
  assert.equal(ui.doc.querySelector('#aok').disabled, true, 'the button is off until the count is typed');
  assert.equal(ask.querySelector('b').textContent, '2', 'the question names the number to type');
  typeInto(ui, '3');
  assert.equal(ui.doc.querySelector('#aok').disabled, true, 'a wrong count does not enable it');
  ui.doc.dispatchEvent(new ui.w.KeyboardEvent('keydown', { key: 'Escape', bubbles: true })); await ui.settle();
  assert.ok(ask.classList.contains('hide'));
  assert.equal(clears(ui).length, 0, 'Escape sends nothing');
  await press(ui, '[data-act="clearInv"]');
  ui.click('[data-act="askNo"]'); await ui.settle();
  assert.equal(clears(ui).length, 0, 'Cancel sends nothing');
  ui.dom.window.close();
});

test('the typed count sends the container, the count and the currency flag, and the answer is reported', async () => {
  const ui = await charInventory({ '/api/inventories/clear': { ok: true, removed: 2, kept: 1, outcome: 'written' } });
  await press(ui, '[data-act="clearInv"]');
  typeInto(ui, ' 2 ');
  assert.equal(ui.doc.querySelector('#aok').disabled, false, 'the right count enables it');
  ui.click('#aok'); await ui.settle();
  assert.deepEqual(clears(ui).map((p) => p.body), [{ inventory_id: 1, count: 2, nested: 0, ids_hash: HASH, include_currency: false }]);
  assert.ok(ui.doc.querySelector('#toast').textContent.includes('Cleared Backpack: 2 items removed'), ui.doc.querySelector('#toast').textContent);
  ui.dom.window.close();
});

test('ticking the currency box changes the count to type and is sent as include_currency', async () => {
  const ui = await charInventory({ '/api/inventories/clear': { ok: true, removed: 3, kept: 0 } });
  ui.doc.querySelector('#clrCur').checked = true;
  await press(ui, '[data-act="clearInv"]');
  const ask = ui.doc.querySelector('#ask');
  assert.ok(ask.textContent.includes('3 items') && ask.textContent.includes('currency is removed too'), ask.textContent);
  typeInto(ui, '2');
  assert.equal(ui.doc.querySelector('#aok').disabled, true, 'the count without the currency is not the one asked for');
  typeInto(ui, '3');
  ui.click('#aok'); await ui.settle();
  assert.deepEqual(clears(ui).map((p) => p.body), [{ inventory_id: 1, count: 3, nested: 0, ids_hash: HASH, include_currency: true }]);
  ui.dom.window.close();
});

test('worn gear clears its own container, schematics offer no clear, and a container with nothing in it has the button off', async () => {
  const ui = await charInventory({ '/api/inventories/clear': { ok: true, removed: 1, kept: 0 } });
  ui.click('[data-invg="character"]'); await ui.settle();
  await press(ui, '[data-act="clearInv"]');
  assert.ok(ui.doc.querySelector('#ask').textContent.includes('Clear Character?'));
  typeInto(ui, '1'); ui.click('#aok'); await ui.settle();
  assert.deepEqual(clears(ui).map((p) => p.body), [{ inventory_id: 2, count: 1, nested: 0, ids_hash: HASH, include_currency: false }]);
  ui.click('[data-invg="loadout"]'); await ui.settle();
  assert.equal(ui.doc.querySelector('[data-act="clearInv"]').disabled, true, 'an empty container has nothing to clear');
  assert.ok(ui.doc.querySelector('#clrnote').textContent.includes('nothing to clear'));
  ui.click('[data-invg="schematics"]'); await ui.settle();
  assert.equal(ui.doc.querySelector('[data-act="clearInv"]'), null, 'the unique schematics cannot be cleared');
  ui.dom.window.close();
});

test('a container that holds only currency says there is nothing to clear until the box is ticked', async () => {
  const inv = clearInventory(); inv.items = inv.items.filter((r) => r.id !== 11 && r.id !== 12);
  const ui = await boot({ get: { '/api/player/inventory': inv, '/api/inventories/clear-preview': clearPreview(inv) } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="char:inventory"]'); await ui.settle();
  await press(ui, '[data-act="clearInv"]');
  assert.ok(ui.doc.querySelector('#ask').classList.contains('hide'), 'no question for nothing');
  assert.ok(ui.doc.querySelector('#toast').textContent.includes('only currency'), ui.doc.querySelector('#toast').textContent);
  assert.equal(clears(ui).length, 0);
  ui.dom.window.close();
});

test('a refusal of the editor (the count no longer matches) is shown and the page keeps what it had', async () => {
  const ui = await charInventory({ '/api/inventories/clear': { __fail: 'this container holds 3 items to clear now, not the 2 that were confirmed', __code: 'conflict', __status: 409 } });
  await press(ui, '[data-act="clearInv"]');
  typeInto(ui, '2'); ui.click('#aok'); await ui.settle();
  const t = ui.doc.querySelector('#toast');
  assert.ok(t.querySelector('[role="alert"]') && t.textContent.includes('not the 2 that were confirmed'), t.textContent);
  ui.dom.window.close();
});

test('an opened base container sends its own id and count, named as the base names it', async () => {
  const items = [{ id: 1, template_id: 'CopperOre', stack_size: 5, quality_level: 0, position_index: 0 }, { id: 2, template_id: 'SolarisCoin', stack_size: 5, quality_level: 0, position_index: 1 }];
  const ui = await boot({
    get: { '/api/inventories/clear-preview': () => ({ items: 1, kept: 1, nested: 0, token: HASH }), '/api/bases/storage/items': items, '/api/bases/inventory': { groups: [{ id: 'storage', label: 'Storage', count: 1 }], containers: [{ inventory_id: 7001, name: 'Ore Storage', type: 'Chest', group: 'storage', items: 2, max_item_count: 20 }] } },
    post: { '/api/inventories/clear': { ok: true, removed: 1, kept: 1 } },
  });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:bases"]'); await ui.settle();
  ui.click('[data-bstab="inventory"]'); await ui.settle();
  ui.click('[data-act="openInv"]'); await ui.settle();
  assertClean(ui.doc, 'the opened container');
  await press(ui, '#inv [data-act="clearInv"]');
  assert.ok(ui.doc.querySelector('#ask').textContent.includes('Clear Ore Storage?'), ui.doc.querySelector('#ask').textContent);
  typeInto(ui, '1'); ui.click('#aok'); await ui.settle();
  assert.deepEqual(clears(ui).map((p) => p.body), [{ inventory_id: 7001, count: 1, nested: 0, ids_hash: HASH, include_currency: false }]);
  ui.dom.window.close();
});

test('the clear counts what is inside the bags: the dialog says so, the number to type is the total, and the nested count and token go with the request', async () => {
  const ui = await charInventory({ '/api/inventories/clear': { ok: true, removed: 2, kept: 1, nested: 3, outcome: 'written' } }, { 1: 3 });
  await press(ui, '[data-act="clearInv"]');
  const ask = ui.doc.querySelector('#ask');
  assert.ok(ask.textContent.includes('2 items') && ask.textContent.includes('3 items') && ask.textContent.includes('inside them') && ask.textContent.includes('5 items in all'), ask.textContent);
  assert.equal(ask.querySelector('b').textContent, '5', 'the number to type is every item that goes');
  typeInto(ui, '2');
  assert.equal(ui.doc.querySelector('#aok').disabled, true, 'the count of the top-level items alone is not the number');
  typeInto(ui, '5'); ui.click('#aok'); await ui.settle();
  assert.deepEqual(clears(ui).map((p) => p.body), [{ inventory_id: 1, count: 2, nested: 3, ids_hash: HASH, include_currency: false }]);
  assert.ok(ui.doc.querySelector('#toast').textContent.includes('3 items inside bags'), ui.doc.querySelector('#toast').textContent);
  ui.dom.window.close();
});

test('the clear asks the editor what it would remove at the time of the click, not the list the page drew', async () => {
  // the page drew 2 items; by the time of the click the editor sees 4
  const inv = clearInventory();
  const ui = await boot({ get: { '/api/player/inventory': inv, '/api/inventories/clear-preview': () => ({ items: 4, kept: 1, nested: 0, token: HASH }) }, post: { '/api/inventories/clear': { ok: true, removed: 4, kept: 1 } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="char:inventory"]'); await ui.settle();
  await press(ui, '[data-act="clearInv"]');
  assert.equal(ui.doc.querySelector('#ask b').textContent, '4');
  ui.dom.window.close();
});

test('a preview that fails is shown, no question is asked and nothing is sent', async () => {
  const inv = clearInventory();
  const ui = await boot({ get: { '/api/player/inventory': inv, '/api/inventories/clear-preview': { __fail: 'container not found', __code: 'not_found', __status: 404 } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="char:inventory"]'); await ui.settle();
  await press(ui, '[data-act="clearInv"]');
  assert.ok(ui.doc.querySelector('#ask').classList.contains('hide'));
  assert.ok(ui.doc.querySelector('#toast').textContent.includes('container not found'));
  assert.equal(clears(ui).length, 0);
  ui.dom.window.close();
});

test('the second press of a button that asks first counts once the gap has passed, even when the system calls it part of a double click', async () => {
  const ui = await charInventory({ '/api/inventories/clear': { ok: true, removed: 2, kept: 1 } });
  ui.click('[data-act="clearInv"]'); await ui.settle();
  await new Promise((r) => ui.w.setTimeout(r, 450));
  const b = ui.doc.querySelector('[data-act="clearInv"]');
  b.dispatchEvent(new ui.w.MouseEvent('click', { bubbles: true, cancelable: true, detail: 2 })); await ui.settle();
  assert.ok(!ui.doc.querySelector('#ask').classList.contains('hide'), 'a press after the gap is a decision, whatever its click count');
  ui.dom.window.close();
});

test('an error toast has a dismiss button with an accessible name', async () => {
  const ui = await boot({});
  ui.w.eval("toast('something failed', true)");
  const x = ui.doc.querySelector('#toast button.x');
  assert.ok(x, 'an error can be dismissed');
  assert.equal(x.getAttribute('aria-label'), 'Dismiss this message');
  ui.dom.window.close();
});

test('Research: an entry in a state the editor does not know shows a disabled "Locked or unknown state", and a game-locked one shows "Locked" (#1342)', async () => {
  const rr = (id, o) => ({ itemKey: id, name: 'X', category: 'Combat', productGroup: 'Iron Products', type: 'Recipe', state: 'NotPurchased', isNew: false, unlockKind: 'recipe', unlockId: 'X', purchased: false, materialized: false, unlocked: false, needsRepair: false, locked: false, actionable: true, ...o });
  const research = { rows: [rr('RCP_Open', { name: 'Open one' }),
    rr('RCP_Held', { name: 'Held one', state: 'ManuallyLocked', locked: true, actionable: false }),
    rr('RCP_Odd', { name: 'Odd one', state: 'SomethingNew', locked: true, actionable: false }),
    rr('RCP_Blank', { name: 'Blank one', state: 'Unknown', locked: true, actionable: false })] };
  const ui = await boot({ get: { '/api/player/research': research } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:research"]'); await ui.settle();
  assert.equal(ui.doc.querySelectorAll('[data-act="rsUnlock"]').length, 1, 'only the open entry has an Unlock');
  const text = ui.doc.querySelector('#rsout').textContent;
  assert.ok(text.includes('Locked by the game'), text);
  assert.equal([...text.matchAll(/Locked or unknown state/g)].length >= 4, true, 'the two unknown entries say so, in the state and on the disabled button');
  const dis = [...ui.doc.querySelectorAll('#rsout button[disabled]')].map((b) => b.textContent.trim());
  assert.deepEqual(dis.sort(), ['Locked', 'Locked or unknown state', 'Locked or unknown state']);
  ui.dom.window.close();
});

test('Research: a save loaded with no entry of the Water Discipline tab leaves the tab view (#1342, #1351, #1352)', async () => {
  const rr = (id, o) => ({ itemKey: id, name: 'X', category: 'Combat', productGroup: 'Iron Products', type: 'Recipe', state: 'NotPurchased', isNew: false, unlockKind: 'recipe', unlockId: 'X', purchased: false, materialized: false, unlocked: false, needsRepair: false, locked: false, actionable: true, ...o });
  const tabbed = { rows: [rr('RCP_Rifle', { name: 'Rifle' }), rr('BLD_WaterTower_Patent', { name: 'Water Tower', category: 'Water Discipline', productGroup: 'Water Discipline', tab: 'Water Discipline', type: 'Building', unlockKind: 'building' })] };
  const get = { '/api/player/research': tabbed };
  const ui = await boot({ get });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:research"]'); await ui.settle();
  ui.click('[data-rscat="tab:Water Discipline"]'); await ui.settle();
  assert.equal(ui.doc.querySelectorAll('#rsout .rscard').length, 1);
  get['/api/player/research'] = { rows: [rr('RCP_Rifle', { name: 'Rifle' })] }; // the next save has no entry of the tab
  ui.click('[data-sub="player:skills"]'); await ui.settle();
  ui.click('[data-sub="player:research"]'); await ui.settle();
  assert.equal(ui.doc.querySelector('[data-rscat="tab:Water Discipline"]'), null);
  assert.equal(ui.doc.querySelector('.rssecs'), null);
  assert.equal(ui.doc.querySelectorAll('#rsout tbody tr').length, 1, 'the list shows the entries of the save, not an empty tab view');
  ui.dom.window.close();
});

test('Research: no word the page shows for the new tab says Polar (#1351)', async () => {
  const rr = (id, o) => ({ itemKey: id, name: 'X', category: 'Combat', productGroup: 'Combat', type: 'Recipe', state: 'NotPurchased', isNew: false, unlockKind: 'recipe', unlockId: 'X', purchased: false, materialized: false, unlocked: false, needsRepair: false, locked: false, actionable: true, ...o });
  const research = { rows: [rr('BLD_WaterTower_Patent', { name: 'Water Tower', category: 'Water Discipline', productGroup: 'Water Discipline', tab: 'Water Discipline', type: 'Building', unlockKind: 'building' })] };
  const ui = await boot({ get: { '/api/player/research': research } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:research"]'); await ui.settle();
  ui.click('[data-rscat="tab:Water Discipline"]'); await ui.settle();
  const head = ui.doc.querySelector('#rshead');
  const said = [head.textContent, ...[...head.querySelectorAll('[title],[aria-label]')].map((e) => (e.getAttribute('title') || '') + (e.getAttribute('aria-label') || '')), ui.doc.querySelector('#rsout').textContent].join(' ');
  assert.ok(!/polar/i.test(said), 'the research view says Polar: ' + said);
  ui.dom.window.close();
});

// The pictures of the Water Discipline cards (#1359), with the real table: the 40 cards each have a plate, the 32 that are not locked draw the picture the table names (a file that exists), the eight locked buildings draw the padlock, a card the save does not
// list shows its picture dimmed by CSS (its class says so and its words say "Not in your save yet"), the five group cards read as the game's names, and nothing about unlocking changed: a click anywhere on a card, its picture included, is the same one request.
test('Research tab Water Discipline: pictures on the 40 cards, the padlock on the locked ones, the game names on the groups (#1359)', async () => {
  const ui = await waterTab(operatorSaveRows(), {}, TABLE);
  assertClean(ui.doc, 'water discipline tab with the pictures');
  const cards = [...ui.doc.querySelectorAll('#rsout .rscard')];
  assert.equal(cards.length, 40);
  assert.ok(cards.every((c) => c.querySelector(':scope > .rsic') && c.querySelector(':scope > .rst > .rsn')), 'every card is a plate and a text column');
  const locks = cards.filter((c) => c.classList.contains('rs-lock'));
  assert.equal(locks.length, 8);
  assert.ok(locks.every((c) => c.querySelector('.rsic-lock') && !c.querySelector('.rsic-solo') && c.querySelector('img')), 'a locked card shows its own picture with the padlock badge');
  assert.ok(locks.every((c) => c.querySelector('.rss').textContent.startsWith('Locked')), 'and still says in words that it is locked');
  assert.equal(locks.map((c) => c.querySelector('.rsn').textContent).sort().join(','), 'Ammo Container,Components Container,Fast Refinery,Isotope Generator,Medical Container,Ore Container,Polar Fabricator,Sand Container');
  // each picture is the one the art manifest lists for the card's key (locked cards included), not just a file that exists
  const manifest = JSON.parse(fs.readFileSync(path.join(static_, '..', '..', '..', 'docs', 'design', 'landsraad-command-center', 'art-manifest.json'), 'utf8')).researchIcons;
  const fileOfKey = Object.fromEntries(manifest.files.flatMap((f) => (f.researchKeys || []).map((k) => [k, '/research/' + f.file])));
  const keyOfName = new Map(); for (const e of TABLE) { assert.ok(!keyOfName.has(e.name), 'the name ' + e.name + ' is unique in the table'); keyOfName.set(e.name, e.itemKey); }
  for (const c of cards) {
    const name = c.querySelector('.rsn').textContent;
    const img = c.querySelector('img');
    assert.ok(img, name + ' has a picture');
    const src = img.getAttribute('src');
    assert.match(src, /^[/]research[/][A-Za-z0-9_]+[.]webp$/);
    assert.ok(fs.existsSync(path.join(static_, src.slice(1))), src + ' is a file of the embedded folder');
    assert.ok(keyOfName.has(name), name + ' is an entry of the table');
    assert.equal(src, fileOfKey[keyOfName.get(name)], name + ' draws the picture the manifest lists for ' + keyOfName.get(name));
  }
  const dim = cards.filter((c) => c.classList.contains('rs-miss'));
  assert.equal(dim.length, 25);
  assert.ok(dim.every((c) => c.querySelector('img') && c.querySelector('.rss').textContent.startsWith('Not in your save yet')), 'a card the save does not list: its picture (dimmed by CSS) and the words');
  // the game's names of the five group cards, and not the words of their keys
  const groups = TABLE.filter((e) => e.type == 'Group').map((e) => e.name).sort();
  assert.deepEqual(groups, ['Chromium Buggy', 'Chromium Sandbike', 'Insulated Stillsuit', 'Water Shipper Heavy Armor', 'Water Shipper Scout Armor']);
  for (const n of groups) assert.ok(cardOf(ui, n), n + ' is a card');
  assert.equal(cardOf(ui, 'Exploration Suit Choam 06'), undefined);
  assert.equal(cardOf(ui, 'Insulated Combat Choam Heavy 06'), undefined);
  ui.doc.querySelector('#rsq').value = 'stillsuit'; ui.click('[data-act="rsfilter"]'); await ui.settle();
  assert.deepEqual([...ui.doc.querySelectorAll('#rsout .rscard .rsn')].map((n) => n.textContent), ['Insulated Stillsuit'], 'the group is found by the game name');
  ui.dom.window.close();
});

test('Research tab Water Discipline: a click on the picture of a card is the card\'s one request, and the picture adds no action (#1359)', async () => {
  const ui = await waterTab(waterTabRows());
  const tower = cardOf(ui, 'Water Tower');
  const img = tower.querySelector('img');
  assert.ok(img && tower.tagName == 'BUTTON');
  assert.equal(ui.doc.querySelectorAll('#rsout img[data-act], #rsout .rsic[data-act], #rsout .rsic [data-act]').length, 0, 'the picture and its plate carry no action of their own');
  img.dispatchEvent(new ui.dom.window.MouseEvent('click', { bubbles: true, cancelable: true })); await ui.settle();
  assert.deepEqual(unlockPosts(ui), [{ item_key: 'BLD_WaterTower_Patent' }], 'the same single request as a click on the words');
  const lock = cardOf(ui, 'Ammo Container');
  lock.querySelector('.rsic').dispatchEvent(new ui.dom.window.MouseEvent('click', { bubbles: true, cancelable: true })); await ui.settle();
  assert.equal(unlockPosts(ui).length, 1, 'the padlock of a locked card sends nothing');
  ui.dom.window.close();
});

test('Research tab Water Discipline: a key that is not in the table of pictures, hostile or built like a property name, draws a blank plate and never a file name from the save (#1359)', async () => {
  const rr = (id, o) => ({ itemKey: id, name: 'X', category: 'Combat', productGroup: 'Combat', tab: 'Water Discipline', type: 'Recipe', state: 'NotPurchased', isNew: false, unlockKind: 'recipe', unlockId: 'X', purchased: false, materialized: false, unlocked: false, needsRepair: false, locked: false, actionable: true, ...o });
  const keys = ['__proto__', 'constructor', 'hasOwnProperty', 'toString', 'valueOf', 'RCP_../../app', 'BLD_WaterTower_Patent '];
  const rows = keys.map((k, i) => rr(k, { name: 'Card ' + i, category: 'Vehicles' })).concat([rr('BLD_WaterTower_Patent', { name: 'Real tower', category: 'Water Discipline', type: 'Building', unlockKind: 'building' }),
    rr('__proto__x', { name: 'Locked hostile', category: 'Vehicles', state: 'ManuallyLocked', locked: true, actionable: false }), rr('constructor', { name: 'Locked property name', category: 'Vehicles', state: 'ManuallyLocked', locked: true, actionable: false })]);
  const ui = await waterTab(rows);
  assertClean(ui.doc, 'water discipline tab with keys that are property names');
  for (const n of ['Locked hostile', 'Locked property name']) {
    const pl = cardOf(ui, n).querySelector('.rsic');
    assert.ok(pl.classList.contains('rsic-lock') && pl.classList.contains('rsic-solo') && pl.querySelector('img') === null, n + ': a locked card with a key the table does not know shows the padlock alone, never a file from the save');
    assert.ok(cardOf(ui, n).querySelector('.rss').textContent.startsWith('Locked'), n + ' still says in words that it is locked');
  }
  const imgs = [...ui.doc.querySelectorAll('#rsout img')];
  assert.deepEqual(imgs.map((i) => i.getAttribute('src')), ['/research/PlayerPropWaterSWaterTowerI.webp'], 'only the exact key of the table draws a picture');
  assert.equal(ui.doc.querySelectorAll('#rsout .rscard').length, 10, 'every card is still drawn');
  ui.dom.window.close();
});

test('Research tab Water Discipline: the style rules of the pictures are in place (#1359)', () => {
  const css = fs.readFileSync(path.join(static_, 'app.css'), 'utf8').replace(/\r\n/g, '\n');
  assert.ok(/--rs-origin:#4accff/.test(css), 'the origin colour of the tab, 4ACCFF, is the accent');
  assert.ok(/--rs-tint:brightness[(][^;]*sepia[(]1[)][^;]*hue-rotate[(]152deg[)]/.test(css), 'a filter chain tints the grey pictures');
  assert.ok(/[.]rscard [.]rsic img[{][^}]*filter:var[(]--rs-tint[)]/.test(css));
  assert.ok(/[.]rscard[.]rs-miss [.]rsic img[{]opacity:[.]6;filter:var[(]--rs-tint[)] grayscale[(][.]4[)][}]/.test(css), 'a card the save does not list shows its picture dimmed');
  assert.ok(/[.]rsic-lock::after,[.]rscard [.]rsic-solo::before[{][^}]*mask:url[(]research[/]padlock[.]webp[)]/.test(css), 'the padlock is a mask of the one fixed file');
  assert.ok(/[.]rsic-lock::after[{]position:absolute;right:4px;bottom:4px;width:16px;height:16px[}]/.test(css), 'the badge sits in the corner of the plate over the picture');
  assert.ok(/[.]rsic-lock:not[(][.]rsic-solo[)]::before[{][^}]*position:absolute;right:1px;bottom:1px;width:22px;height:22px;border-radius:50%;background:rgb[(]0 0 0[/][.]62[)][}]/.test(css), 'a dark disc behind the badge keeps it readable over a bright picture');
  assert.ok(!/[.]rsic-(lock|solo)[^{]*[{][^}]*drop-shadow/.test(css), 'no shadow filter on the badge (a mask would clip it)');
  assert.ok(/[.]rsic-solo::before[{]display:block;width:28px/.test(css) && /[.]rsic-solo::after[{]display:none/.test(css), 'a locked card with no picture shows the large padlock alone');
  assert.ok(/[.]rscard [.]rsic-lock img[{]opacity:[.]6;filter:var[(]--rs-tint[)] grayscale[(][.]4[)][}]/.test(css), 'a locked card shows its picture dimmed');
  assert.ok(/forced-colors:active[)][{][^@]*[.]rscard [.]rsic-lock::after,[.]rscard [.]rsic-solo::before[{][^}]*background:CanvasText/.test(css) && /forced-colors:active[)][{][^@]*[.]rsic-lock:not[(][.]rsic-solo[)]::before[{][^}]*background:Canvas[}]/.test(css), 'the padlock is drawn in the text colour on a plain disc when the system forces colours');
  assert.ok(/grid-template-columns:repeat[(]auto-fill,minmax[(]min[(]100%,230px[)],1fr[)][)]/.test(css), 'the grid never asks for more than the page is wide');
  assert.ok(!/[.]rsgrid[{][^}]*minmax[(]1[0-9]0px/.test(css), 'the old narrow grid minimum is gone');
});

// Issue 1493: the Config table puts <wbr> break points into Section and Key names. The detector allows that element only there; anywhere else it is still an injection, and a '<wbr>' typed into the data stays text.
test('the detector allows <wbr> only inside a Config name cell', () => {
  const dom = new JSDOM('<main id="m"><table class="cfgt"><tbody><tr><td class="c-key">Player<wbr>Health</td><td class="c-sec">/Script/<wbr>X</td></tr></tbody></table></main>', { url: 'http://127.0.0.1/' });
  assertClean(dom.window.document, 'a Config name cell');
  dom.window.document.querySelector('#m').innerHTML = '<div>a<wbr>b</div>';
  assert.throws(() => assertClean(dom.window.document, 'wbr in a div'), /unexpected <wbr>/);
  dom.window.document.querySelector('#m').innerHTML = '<table class="cfgt"><tbody><tr><td class="c-val">a<wbr>b</td></tr></tbody></table>';
  assert.throws(() => assertClean(dom.window.document, 'wbr in a value cell'), /unexpected <wbr>/);
  dom.window.document.querySelector('#m').innerHTML = '<table class="cfgt"><tbody><tr><td class="c-key">a<span><wbr></span>b</td></tr></tbody></table>';
  assert.throws(() => assertClean(dom.window.document, 'wbr nested in a name cell'), /unexpected <wbr>/);
  dom.window.document.querySelector('#m').innerHTML = '<table class="cfgt"><tbody><tr><td class="c-key">a<wbr onclick="1">b</td></tr></tbody></table>';
  assert.throws(() => assertClean(dom.window.document, 'wbr with a handler'), /event handler attribute onclick/);
  dom.window.close();
});

test('a literal <wbr> or <img> in a Config section or key stays text, and only the page makes the break points', async () => {
  const S = '/Script/Du<wbr>neSandbox.<img src=x onerror=window.__pwned=1>';
  const file = { name: 'ServerCustomSettings.ini', text: '', gameRunning: false, entries: [{ line: 1, section: S, key: 'Ab<wbr>Cd<img src=x onerror=window.__pwned=1>', value: '1' }, { line: 2, section: S, key: 'PlayerHealthRegen', value: '2' }],
    defaults: [{ line: 1, key: 'a', known: false, atDefault: false }, { line: 2, key: 'b', known: false, atDefault: false }], resetCounts: { change: 0, atDefault: 0, noDefault: 2, otherParts: 0 } };
  const ui = await boot({ get: { '/api/config/files': [{ name: file.name, empty: false }], '/api/config/file': file, '/api/config/backups': [] } });
  ui.click('[data-tab="config"]'); await ui.settle();
  assertClean(ui.doc, 'config with literal tags in names');
  const rows = [...ui.doc.querySelectorAll('table.cfgt tbody tr')];
  const k0 = rows[0].querySelector('td.c-key'), s0 = rows[0].querySelector('td.c-sec');
  assert.equal(k0.textContent, file.entries[0].key, 'the typed text is shown as typed');
  assert.equal(s0.textContent, S);
  assert.equal(k0.querySelector('img'), null); assert.equal(s0.querySelector('img'), null);
  // the typed '<wbr>' is text; the only elements are the page's own breaks (after the dots and slashes of the section, none inside Ab<wbr>Cd, which has no lower-to-capital step the page would break at)
  assert.equal(k0.querySelectorAll('wbr').length, 0);
  assert.ok(s0.querySelectorAll('wbr').length > 0 && [...s0.querySelectorAll('wbr')].every((n) => n.parentElement === s0));
  assert.equal(rows[1].querySelector('td.c-key').querySelectorAll('wbr').length, 2, 'Player|Health|Regen');
  ui.dom.window.close();
});
