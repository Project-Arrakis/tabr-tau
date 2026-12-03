// The skin reader, the storage of skins and the apply before the first paint (#1472, slice 1): hostile input. skin-boot.js is the only gate for a skin that comes from a file, from the browser's storage or
// from the dialog, so every way in is tried here with the real file in jsdom (no browser window, nothing fetched): oversize and deeply nested text, unknown and prototype keys, bad colours, link and code
// payloads in every text field, wrong types, NaN and Infinity, duplicate profile names, and a stored blob that is corrupt or hostile at load (the standard look must show, nothing may throw).
// Payloads that look like markup are built from character codes (the repository's static checks refuse such literals in a test).
import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { JSDOM } from 'jsdom';

const here = path.dirname(fileURLToPath(import.meta.url));
const static_ = path.join(here, '..', 'internal', 'web', 'static');
const read = (n) => fs.readFileSync(path.join(static_, n), 'utf8');
const BOOT = read('skin-boot.js');
const LOOK = read('look-boot.js');
const LT = String.fromCharCode(60);
const GT = String.fromCharCode(62);
const QUOTE = String.fromCharCode(34);
const TAG = LT + 'scr' + 'ipt' + GT;
const open = [];
test.after(() => { while (open.length) open.pop().close(); });

// a page with the head scripts only: opts.store is what storage holds before the scripts run; opts.light the system's theme; opts.blocked every touch of storage throws; opts.noSet only writing throws
function page(opts = {}) {
  const dom = new JSDOM('<!doctype html><html><head></head><body></body></html>', { url: 'http://127.0.0.1:8090/', runScripts: 'outside-only', pretendToBeVisual: true });
  const w = dom.window;
  open.push(w);
  w.matchMedia = (q) => ({ matches: q.includes('prefers-color-scheme: light') ? !!opts.light : false, addEventListener() {}, removeEventListener() {} });
  for (const [k, v] of Object.entries(opts.store || {})) w.localStorage.setItem(k, v);
  if (opts.blocked) Object.defineProperty(w, 'localStorage', { get() { throw new Error('storage is blocked'); } });
  if (opts.noSet) w.Storage.prototype.setItem = function () { throw new Error('quota'); };
  const parses = { n: 0 };
  const real = w.JSON.parse;
  w.JSON.parse = function (...a) { parses.n += 1; return real.apply(this, a); };
  if (opts.look !== false) w.eval(LOOK);
  w.eval(BOOT);
  const html = w.document.documentElement;
  const props = () => { const out = {}; for (let i = 0; i < html.style.length; i++) out[html.style[i]] = html.style.getPropertyValue(html.style[i]); return out; };
  return { w, T: w.TauSkin, html, props, parses, store: opts.blocked ? null : w.localStorage };
}
// objects made inside the page's realm are copied before they are compared
const plain = (v) => JSON.parse(JSON.stringify(v));
const good = () => ({
  format: 'tau-skin', version: 1, name: 'Harbour Dusk', author: 'A friend', description: 'Slate blue with a pale gold accent.',
  colours: { custom: true, appearance: 'dark', background: '#10161c', panel: '#19212a', accent: '#d2a84c', secondary: '#c9d3dd', overrides: {} },
  type: { bodyFont: 'system', headingFont: 'body', textScale: 1.05, headingTracking: 0.03, headingUppercase: false },
  shape: { radius: 5, density: 'standard', shadow: 'standard' },
});
const text = (o) => JSON.stringify(o);
// a copy of o with the value at the dotted path replaced (built with Maps, so no computed assignment)
const setIn = (o, parts, v) => { const m = new Map(Object.entries(o)); m.set(parts[0], parts.length > 1 ? setIn(m.get(parts[0]), parts.slice(1), v) : v); return Object.fromEntries(m); };
const withPath = (o, p, v) => setIn(JSON.parse(JSON.stringify(o)), p.split('.'), v);
const KNOWN_PATHS = ['format', 'version', 'name', 'author', 'description', 'colours', 'type', 'shape', 'colours.custom', 'colours.appearance', 'colours.background', 'colours.panel', 'colours.accent', 'colours.secondary', 'colours.overrides',
  'type.bodyFont', 'type.headingFont', 'type.textScale', 'type.headingTracking', 'type.headingUppercase', 'shape.radius', 'shape.density', 'shape.shadow'];
const ALLOWED_PROPS = (T) => new Set(plain(Object.keys(T.ALLOWED)));
// every property on the root must be on the fixed list and hold a value of the fixed shapes
const assertCleanRoot = (p) => {
  const allowed = ALLOWED_PROPS(p.T);
  for (const [k, v] of Object.entries(p.props())) {
    assert.ok(allowed.has(k), 'a property that is not on the list: ' + k);
    assert.ok(!/(url\s*\(|javascript|expression|[;{}<>\\/@])/i.test(v), k + ' holds ' + v);
  }
};

test('a good skin is read, and every one of the six presets reads back from its own export and passes all nine checks', () => {
  const p = page();
  const r = p.T.validate(text(good()));
  assert.equal(r.ok, true, JSON.stringify(plain(r.errors)));
  assert.deepEqual(plain(r.skin), good());
  assert.equal(p.T.PRESETS.length, 6);
  assert.deepEqual(plain(p.T.PRESETS.map((x) => x.skin.name)), ['Dust Line', 'Night Watch', 'Salt Flat', 'Basalt Quiet', 'Lantern Hall', 'Copper Ledger']);
  for (const x of p.T.PRESETS) {
    const d = p.T.derive(x.skin);
    assert.equal(d.checks.length, 9, x.skin.name);
    assert.deepEqual(plain(d.checks.filter((c) => !c.pass)), [], x.skin.name);
    const again = p.T.validate(p.T.exportText(x.skin));
    assert.equal(again.ok, true, x.skin.name);
    assert.equal(p.T.exportText(again.skin), p.T.exportText(x.skin));
  }
  assert.ok(Object.isFrozen(p.T.PRESETS) && Object.isFrozen(p.T.PRESETS[0].skin.colours), 'the presets cannot be changed by another script');
  assert.ok(Object.isFrozen(p.T.ALLOWED), 'nor the list of property names');
});

test('Dune Rise is a valid heading font, listed first, carried by the presets, and the export and import round trip keeps it', () => {
  const p = page();
  assert.deepEqual(plain(Object.keys(p.T.HEAD_FONTS)), ['dune-rise', 'body'], 'Dune Rise first');
  assert.equal(p.T.HEAD_FONTS['dune-rise'][0], "Dune Rise, the editor's heading font");
  assert.deepEqual(plain(Object.keys(p.T.BODY_FONTS)), ['tau', 'system', 'serif', 'mono']);
  const dune = withPath(good(), 'type.headingFont', 'dune-rise');
  const r = p.T.validate(text(dune));
  assert.equal(r.ok, true);
  assert.equal(r.skin.type.headingFont, 'dune-rise');
  assert.equal(p.T.validate(p.T.exportText(r.skin)).skin.type.headingFont, 'dune-rise');
  for (const v of ['Dune Rise', 'DUNE-RISE', 'dune_rise', 'duneRise', 'dune-rise ']) assert.equal(p.T.validate(text(withPath(good(), 'type.headingFont', v))).ok, false, v);
  const carried = p.T.PRESETS.filter((x) => x.skin.type.headingFont === 'dune-rise').map((x) => x.skin.name);
  assert.deepEqual(plain(carried), ['Dust Line', 'Night Watch', 'Lantern Hall'], 'three presets keep the editor heading font, three use the body font');
  for (const x of p.T.PRESETS) assert.equal(p.T.validate(p.T.exportText(x.skin)).skin.type.headingFont, x.skin.type.headingFont, x.skin.name);
  // applied: Dune Rise leaves the look's own choice (html[data-heading-font], Theme menu > Font) in charge; the body font sets the two heading tokens
  p.T.setActive(p.T.PRESETS[1].skin, 'night-watch');
  assert.equal(p.props()['--t-heading'], undefined);
  p.T.setActive(p.T.PRESETS[3].skin, 'basalt-quiet');
  assert.match(p.props()['--t-heading'], /system-ui|Segoe/);
  assert.match(p.T.shapeTokens(r.skin, 'dark', true)['--t-heading'], /^"Dune Rise"/);
});

test('oversize text is refused before it is parsed, by bytes and not by characters', () => {
  const p = page();
  const big = ' '.repeat(p.T.MAX_BYTES + 1) + text(good());
  const r = p.T.validate(big);
  assert.equal(r.ok, false);
  assert.match(r.errors[0].msg, /limit|KB/);
  assert.equal(p.parses.n, 0, 'JSON.parse was not called on oversize text');
  const wide = text({ ...good(), description: '€'.repeat(100) });
  assert.equal(p.T.validate(wide).ok, false, 'a character outside the allowed text is refused');
  p.parses.n = 0;
  // 6000 three-byte characters are 6000 characters but 18000 bytes
  const bytes = '{"name":"' + '€'.repeat(6000) + '"}';
  const r2 = p.T.validate(bytes);
  assert.equal(r2.ok, false);
  assert.match(r2.errors[0].msg, /KB/);
  assert.equal(p.parses.n, 0);
  const huge = 'x'.repeat(5_000_000);
  assert.equal(p.T.validate(huge).ok, false);
  assert.equal(p.parses.n, 0);
  // exactly at the limit is read (and then judged on what it holds)
  const edge = text(good());
  assert.ok(edge.length < p.T.MAX_BYTES);
  assert.equal(p.T.validate(edge + ' '.repeat(p.T.MAX_BYTES - edge.length)).ok, true);
  assert.equal(p.T.validate(edge + ' '.repeat(p.T.MAX_BYTES - edge.length + 1)).ok, false);
});

test('deep nesting does not throw and is refused', () => {
  const p = page();
  const arrays = '['.repeat(8000) + ']'.repeat(8000);
  const objects = '{"a":'.repeat(2500) + '1' + '}'.repeat(2500);
  const inKey = '{"colours":' + '{"overrides":'.repeat(1000) + '{}' + '}'.repeat(1000) + '}';
  for (const t of [arrays, objects, inKey, '{"name":' + arrays + '}']) {
    assert.ok(t.length <= p.T.MAX_BYTES, 'inside the size cap, so the parser sees it');
    let r;
    assert.doesNotThrow(() => { r = p.T.validate(t); });
    assert.equal(r.ok, false);
    assert.equal(r.skin, null);
  }
});

test('not JSON, not an object, empty and non-text input are refused with a sentence, never a throw', () => {
  const p = page();
  for (const t of ['', '   ', 'not json', '{', '{"a":}', '[]', 'null', '1', '"x"', 'true', '[{"format":"tau-skin"}]', '{} {}', 'NaN', 'Infinity', '{"a":NaN}', "{'format':'tau-skin'}", undefined, null, 5, {}, [], () => 1, Symbol('x')]) {
    let r;
    assert.doesNotThrow(() => { r = p.T.validate(t); });
    assert.equal(r.ok, false, String(t));
    assert.ok(r.errors.length >= 1 && typeof r.errors[0].msg === 'string');
  }
});

test('an unknown key is an error at every level, and the allowed keys are named; later-slice keys say so', () => {
  const p = page();
  for (const [where, at] of [['', 'top'], ['colours', 'colours'], ['colours.overrides', 'colours.overrides'], ['type', 'type'], ['shape', 'shape']]) {
    const o = good();
    const t = where ? where.split('.').reduce((a, k) => a[k], o) : o;
    t.backgroundImage = 'x';
    const r = p.T.validate(text(o));
    assert.equal(r.ok, false, at);
    const e = r.errors.find((x) => x.path.endsWith('backgroundImage'));
    assert.ok(e, at);
    assert.match(e.msg, /Unknown key\. Allowed here/);
  }
  for (const k of ['shell', 'navigation', 'widgets']) {
    const r = p.T.validate(text({ ...good(), [k]: {} }));
    assert.equal(r.ok, false);
    assert.match(r.errors.find((x) => x.path === k).msg, /later slice/);
  }
  assert.equal(p.T.validate(text({ ...good(), colours: { ...good().colours, overrides: { text: '#ffffff', dim: '#e0e0e0', rule: '#cccccc', heading: '#eeeeee', focus: '#ffffff' } } })).ok, true, 'the five named overrides are allowed');
  assert.equal(p.T.validate(text({ ...good(), colours: { ...good().colours, overrides: { glow: '#ffffff' } } })).ok, false, 'a sixth is not');
});

test('a missing required key is named, and the description may be left out', () => {
  const p = page();
  for (const k of ['format', 'version', 'name', 'author', 'colours', 'type', 'shape']) {
    const o = good(); delete o[k];
    const r = p.T.validate(text(o));
    assert.equal(r.ok, false, k);
    assert.ok(r.errors.some((e) => e.path === k && e.msg === 'Missing.'), k);
  }
  const o = good(); delete o.description;
  const r = p.T.validate(text(o));
  assert.equal(r.ok, true);
  assert.equal(r.skin.description, '');
  for (const k of ['custom', 'appearance', 'background', 'panel', 'accent', 'secondary']) {
    const c = good(); delete c.colours[k];
    assert.equal(p.T.validate(text(c)).ok, false, 'colours.' + k);
  }
});

test('prototype keys are refused wherever they stand, and nothing is polluted in either realm', () => {
  const p = page();
  const marks = ['{"__proto__":{"polluted":1}}', '{"constructor":{"prototype":{"polluted":1}}}'];
  const g = good();
  const raw = (o) => text(o).replace(/^\{/, '');
  const variants = [
    ...marks,
    '{"__proto__":{"polluted":1},' + raw(g),
    '{"constructor":{},' + raw(g),
    '{"prototype":{},' + raw(g),
    text(g).replace('"colours":{', '"colours":{"__proto__":{"polluted":1},'),
    text(g).replace('"overrides":{}', '"overrides":{"__proto__":{"polluted":1}}'),
    text(g).replace('"type":{', '"type":{"constructor":1,'),
    text(g).replace('"shape":{', '"shape":{"prototype":1,'),
    text(g).replace('"name":"Harbour Dusk"', '"name":"Harbour Dusk","__proto__":"x"'),
  ];
  for (const t of variants) {
    const r = p.T.validate(t);
    assert.equal(r.ok, false, t.slice(0, 60));
    assert.ok(r.errors.some((e) => /__proto__|constructor|prototype/.test(e.path) && /not allowed/.test(e.msg)) || r.errors.length, t.slice(0, 60));
    assert.equal(r.skin, null);
  }
  assert.equal(p.w.eval('({}).polluted'), undefined, 'the page realm is not polluted');
  assert.equal(({}).polluted, undefined, 'this realm is not either');
  // a stored blob with a prototype key falls back (below) and the values of a good file never come from the prototype chain
  const own = p.T.validate(text(good()));
  assert.equal(Object.getPrototypeOf(own.skin), p.w.Object.prototype);
  assert.deepEqual(plain(Object.keys(own.skin)), ['format', 'version', 'name', 'author', 'description', 'colours', 'type', 'shape']);
  // a value read through the prototype chain is not a value: toString is not a key of the file
  const t = Object.create({ name: 'Inherited', author: '', colours: good().colours, type: good().type, shape: good().shape, format: 'tau-skin', version: 1 });
  assert.equal(p.T.validateValue(t).ok, false, 'inherited properties are not read');
});

test('colours must be exactly a hash and six hex digits, in every colour field', () => {
  const p = page();
  const bad = ['red', 'RED', '#fff', '#ffff', '#12345', '#1234567', '#12345g', '12345a', '#12345a ', ' #12345a', '#12345a\n', '\n#12345a', '#12345A\u0000', 'rgb(1,2,3)', 'hsl(0,0%,0%)', 'var(--c-text)', 'url(x)', '#ff0000;', '#ff0000}', '', 5, null, true, [], {}, ['#aabbcc'], { toString: () => '#aabbcc' }, '＃aabbcc', '#١٢٣٤٥٦'];
  const fields = ['colours.background', 'colours.panel', 'colours.accent', 'colours.secondary'];
  for (const f of fields) for (const v of bad) {
    const r = p.T.validate(text(withPath(good(), f, v)));
    assert.equal(r.ok, false, f + ' = ' + JSON.stringify(v));
  }
  for (const k of ['text', 'dim', 'rule', 'heading', 'focus']) for (const v of bad) {
    const r = p.T.validate(text(withPath(good(), 'colours.overrides.' + k, v)));
    assert.equal(r.ok, false, k + ' = ' + JSON.stringify(v));
  }
  // upper case is accepted and stored in lower case
  const r = p.T.validate(text(withPath(good(), 'colours.accent', '#D2A84C')));
  assert.equal(r.ok, true);
  assert.equal(r.skin.colours.accent, '#d2a84c');
});

test('a link, markup or code in any text field is refused, whatever it is wrapped in', () => {
  const p = page();
  const payloads = [
    'url(http://example.invalid/x.png)', 'URL (x)', 'a url ( b', 'javascript:alert(1)', 'JaVaScRiPt:1', 'java' + 'script', 'expression(alert(1))', 'EXPRESSION (1)', "@import 'x'", '@import url(x)',
    TAG + 'x', LT + '/style' + GT, LT + 'img src=x onerror=1' + GT, 'a' + GT, LT + 'b', QUOTE + GT, "'; drop", 'a;b', 'a{b}', 'a:b', 'a/b', 'a\\b', 'a=b', 'a#b', 'a%b', 'a*b', 'a@b', 'a[b]', 'a|b', 'a`b', 'a$b', 'a^b', 'a~b',
    '\u202e' + 'abc', 'a\u200bb', 'a\u0000b', 'a\nb', 'a\tb', 'a\u2028b', '😀', 'https://example.invalid', '//example.invalid', 'data:text/html,x',
  ];
  for (const f of ['name', 'author', 'description']) for (const v of payloads) {
    const r = p.T.validate(text(withPath(good(), f, v)));
    assert.equal(r.ok, false, f + ' = ' + JSON.stringify(v));
  }
  // the same payloads where a word of a fixed list is expected
  for (const f of ['colours.appearance', 'type.bodyFont', 'type.headingFont', 'shape.density', 'shape.shadow']) for (const v of payloads.concat(['Dark', 'DARK', ' dark', 'dark ', 'constructor', '__proto__', 'toString', 'hasOwnProperty'])) {
    assert.equal(p.T.validate(text(withPath(good(), f, v))).ok, false, f + ' = ' + JSON.stringify(v));
  }
  assert.equal(p.T.validate(text(withPath(good(), 'format', 'tau-skin '))).ok, false);
  // what is allowed: letters (also outside Latin), digits, spaces and . , ' & ( ) + - ! ?
  for (const v of ['Plain name', "Mo's (2) Dune-skin & Co. + ok! Sure?", 'Café Noir', 'スキン']) assert.equal(p.T.validate(text(withPath(good(), 'name', v))).ok, true, v);
  // length: 1..40, author 0..40, description 0..160
  assert.equal(p.T.validate(text(withPath(good(), 'name', ''))).ok, false);
  assert.equal(p.T.validate(text(withPath(good(), 'name', 'a'.repeat(41)))).ok, false);
  assert.equal(p.T.validate(text(withPath(good(), 'name', 'a'.repeat(40)))).ok, true);
  assert.equal(p.T.validate(text(withPath(good(), 'author', ''))).ok, true);
  assert.equal(p.T.validate(text(withPath(good(), 'author', 'a'.repeat(41)))).ok, false);
  assert.equal(p.T.validate(text(withPath(good(), 'description', 'a'.repeat(160)))).ok, true);
  assert.equal(p.T.validate(text(withPath(good(), 'description', 'a'.repeat(161)))).ok, false);
});

test('wrong types are refused, one by one', () => {
  const p = page();
  const wrong = [0, 1, -1, 1.5, 'x', '1', 'true', true, false, null, [], {}, [1], { a: 1 }];
  const kind = (v) => (Array.isArray(v) ? 'array' : v === null ? 'null' : typeof v);
  const at = (o, f) => f.split('.').reduce((a, k) => a[k], o);
  for (const f of KNOWN_PATHS) {
    const want = kind(at(good(), f));
    for (const v of wrong) {
      let r;
      assert.doesNotThrow(() => { r = p.T.validate(text(withPath(good(), f, v))); }, f + ' = ' + JSON.stringify(v));
      if (kind(v) !== want) assert.equal(r.ok, false, f + ' = ' + JSON.stringify(v));
    }
  }
  // the sections themselves
  for (const k of ['colours', 'type', 'shape']) for (const v of [null, [], 'x', 5, true]) assert.equal(p.T.validate(text(withPath(good(), k, v))).ok, false, k);
  assert.equal(p.T.validate(text(withPath(good(), 'version', '1'))).ok, false);
  assert.equal(p.T.validate(text(withPath(good(), 'version', 2))).ok, false);
  assert.equal(p.T.validate(text(withPath(good(), 'colours.custom', 'true'))).ok, false);
  assert.equal(p.T.validate(text(withPath(good(), 'type.headingUppercase', 1))).ok, false);
  assert.equal(p.T.validate(text(withPath(good(), 'type.textScale', '1.1'))).ok, false);
  assert.equal(p.T.validate(text(withPath(good(), 'colours.overrides', []))).ok, false);
});

test('numbers must be finite, in range and on their step; NaN and Infinity are refused, even from 1e999', () => {
  const p = page();
  const set = (path, raw) => { const s = text(good()); const key = '"' + path + '":'; const at = s.indexOf(key) + key.length; const rest = s.slice(at); return s.slice(0, at) + raw + rest.slice(/^[^,}]+/.exec(rest)[0].length); };
  for (const [k, ok, no] of [['textScale', [1, 1.05, 1.25, 1.1, 1.15, 1.2], [0.99, 0.95, 1.26, 1.3, 2, 100, -1, 1.07, 1.001, 1.249]], ['headingTracking', [0, 0.01, 0.2, 0.07, 0.15], [-0.01, 0.21, 0.015, 1, -0, 0.5, 0.205]], ['radius', [0, 1, 6, 12], [-1, 13, 4.5, 0.1, 100, 12.0001]]]) {
    for (const v of ok.filter((x) => !Object.is(x, -0))) assert.equal(p.T.validate(set(k, String(v))).ok, true, k + ' = ' + v);
    for (const v of no.filter((x) => !Object.is(x, -0))) assert.equal(p.T.validate(set(k, String(v))).ok, false, k + ' = ' + v);
    for (const raw of ['1e999', '-1e999', '1e-999', '1E400', 'NaN', 'Infinity', '-Infinity', '0x10', '01', '.5', '5.', '+1', '1_0', 'null', '"1"', '[1]']) {
      let r;
      assert.doesNotThrow(() => { r = p.T.validate(set(k, raw)); }, k + ' = ' + raw);
      if (raw !== '1e-999') assert.equal(r.ok, false, k + ' = ' + raw); // 1e-999 is 0: on the step and in range for two of the three
    }
  }
  // the reader of a parsed value (storage, dialog) also refuses what JSON cannot say
  for (const v of [NaN, Infinity, -Infinity, 1n, new Number(1), Symbol.iterator]) {
    let r;
    assert.doesNotThrow(() => { r = p.T.validateValue(withPathLoose(good(), 'type.textScale', v)); });
    assert.equal(r.ok, false, String(v));
  }
  assert.equal(p.T.validateValue(withPathLoose(good(), 'shape.radius', NaN)).ok, false);
  assert.equal(p.T.validateValue(withPathLoose(good(), 'type.headingTracking', Infinity)).ok, false);
});
// like withPath, but keeps values JSON cannot hold
const withPathLoose = withPath;

test('colours that fail the contrast checks are refused on import, with the failed checks named; colours that are off are not judged', () => {
  const p = page();
  const grey = withPath(withPath(good(), 'colours.background', '#808080'), 'colours.panel', '#8a8a8a');
  const r = p.T.validate(text(grey));
  assert.equal(r.ok, false);
  assert.ok(r.errors.some((e) => e.path === 'colours' && /Text on the page and every panel/.test(e.msg)));
  assert.ok(r.errors.every((e) => /not imported/.test(e.msg)));
  // a colour typed into a fine-tune field that cannot be read on the panels
  const dim = withPath(good(), 'colours.overrides', { text: '#555555' });
  const r2 = p.T.validate(text(dim));
  assert.equal(r2.ok, false);
  assert.ok(r2.errors.some((e) => /Text on the page/.test(e.msg)));
  // a dark appearance with light colours (and the other way round)
  assert.equal(p.T.validate(text(withPath(good(), 'colours.appearance', 'light'))).ok, false);
  assert.equal(p.T.validate(text(withPath(withPath(good(), 'colours.custom', false), 'colours.appearance', 'light'))).ok, true, 'custom colours off: not judged');
  assert.equal(p.T.validate(text(withPath(withPath(good(), 'colours.custom', false), 'colours.background', '#808080'))).ok, true);
  // the thresholds are the palettes': text 4.5 on four surfaces, borders and focus 3, the label on a fill 4.5
  const d = p.T.derive(good());
  const need = Object.fromEntries(plain(d.checks).map((c) => [c.id, c.need]));
  assert.deepEqual(need, { appearance: null, text: 4.5, dim: 4.5, rule: 3, accent: 4.5, onblue: 4.5, heading: 4.5, focus: 3, status: 4.5 });
});

test('every error is bounded: a file full of mistakes lists a limited number and counts the rest', () => {
  const p = page();
  const o = good();
  for (let i = 0; i < 700; i++) o['k' + i] = i;
  const r = p.T.validate(text(o));
  assert.equal(r.ok, false);
  assert.ok(r.errors.length <= 60);
  assert.ok(r.more > 0);
  assert.ok(r.errors.every((e) => e.path.length <= 63 && e.msg.length < 200));
  const long = withPath(good(), 'colours.background', 'x'.repeat(5000));
  const r2 = p.T.validate(text(long));
  assert.ok(r2.errors.every((e) => e.msg.length < 120), 'a long value is clipped in the message');
});

test('a fuzz of mutated skins never throws, and what is accepted is clean and reads back the same', () => {
  const p = page();
  let seed = 20261203;
  const rnd = () => { seed = (seed * 1664525 + 1013904223) % 4294967296; return seed / 4294967296; };
  const pick = (a) => a[Math.floor(rnd() * a.length)];
  const junk = [0, 1, -1, 1.1, 0.2, 12, 13, NaN, Infinity, '', 'dark', 'light', '#aabbcc', '#000', 'url(x)', null, true, false, [], {}, { a: 1 }, 'constructor', '__proto__', 'x'.repeat(200), 'Tidy Name', 'compact', 'serif', 'flat', 1.25, 0.05];
  // set or delete one key, going down through objects while the path allows (Maps, no computed assignment)
  const mutate = (o, parts, v, del) => { const m = new Map(Object.entries(o)); const next = m.get(parts[0]); if (parts.length > 1 && next && typeof next === 'object' && !Array.isArray(next)) m.set(parts[0], mutate(next, parts.slice(1), v, del)); else if (del) m.delete(parts[parts.length - 1]); else m.set(parts[parts.length - 1], v); return Object.fromEntries(m); };
  let accepted = 0;
  for (let i = 0; i < 1500; i++) {
    let o = good();
    for (let m = 0, n = 1 + Math.floor(rnd() * 3); m < n; m++) {
      const f = pick(KNOWN_PATHS.concat(['x', 'colours.x', 'shell', '__proto__']));
      const v = pick(junk);
      o = mutate(o, f.split('.'), v, rnd() < 0.15);
    }
    let r;
    assert.doesNotThrow(() => { r = p.T.validateValue(o); });
    if (r.ok) {
      accepted += 1;
      const again = p.T.validate(p.T.exportText(r.skin));
      assert.equal(again.ok, true, JSON.stringify(o));
      assert.equal(p.T.exportText(again.skin), p.T.exportText(r.skin));
      const q = page({ look: false });
      assert.equal(q.T.setActive(r.skin, null).ok, true);
      assertCleanRoot(q);
      q.w.close();
    }
  }
  assert.ok(accepted > 5, 'the fuzz also reached accepted skins (' + accepted + ')');
});

test('every property a skin puts on the page is on the fixed list, and the standard look puts none', () => {
  const p = page();
  assert.deepEqual(p.props(), {}, 'nothing stored: the root is clean');
  for (const x of p.T.PRESETS) {
    assert.equal(p.T.setActive(x.skin, x.id).ok, true, x.id);
    const props = p.props();
    assert.ok(Object.keys(props).length > 5, x.id);
    assertCleanRoot(p);
    for (const k of Object.keys(props)) assert.ok(/^--[a-z0-9-]+$|^color-scheme$/.test(k), k);
  }
  p.T.reset();
  assert.deepEqual(p.props(), {}, 'Reset leaves the root clean');
  assert.equal(p.html.hasAttribute('data-skin-caps'), false);
  assert.equal(p.store.getItem('tauSkin'), null);
  // the list of names is the only way in: put() ignores a name that is not on it
  assert.ok(p.T.ALLOWED['--c-text'] && p.T.ALLOWED['color-scheme'] && !p.T.ALLOWED['background'] && !p.T.ALLOWED['--anything'] && !p.T.ALLOWED['behavior']);
  for (const k of Object.keys(plain(p.T.ALLOWED))) assert.ok(/^--(c|k|r|s|t|e|hit|aura)-?|^color-scheme$/.test(k) || k === '--hit' || k === '--aura', k);
});

test('a stored skin that is corrupt or hostile is dropped at load: the standard look shows, the key is removed, nothing throws', () => {
  const g = good();
  const rec = (o, id = null) => JSON.stringify({ id, skin: o });
  const protoInSkin = JSON.stringify({ id: null, skin: g }).replace('"colours":{', '"colours":{"__proto__":{"polluted":1},');
  const blobs = [
    '', '{', 'not json', '[]', 'null', '1', '"x"', '{}', '{"id":null}', '{"skin":null}', '{"skin":[]}', '{"skin":"x"}', '{"skin":{}}', '{"id":null,"skin":{},"extra":1}', 'x'.repeat(100000),
    '[' .repeat(9000), '{"a":'.repeat(3000),
    rec(withPath(g, 'colours.background', 'red')), rec(withPath(g, 'colours.accent', 'url(x)')), rec(withPath(g, 'name', TAG + 'x')), rec(withPath(g, 'description', 'javascript:1')),
    rec(withPath(g, 'type.textScale', 3)), rec(withPath(g, 'shape.radius', 99)), rec(withPath(g, 'type.bodyFont', '"; x')), rec(withPath(g, 'shell', {})),
    rec(withPath(withPath(g, 'colours.background', '#808080'), 'colours.panel', '#8a8a8a')),
    protoInSkin, '{"__proto__":{"polluted":1}}', '{"constructor":{"prototype":{"polluted":1}}}',
    JSON.stringify({ id: '__proto__', skin: g }), JSON.stringify({ id: '../x', skin: g }), JSON.stringify({ id: 'a b', skin: g }), JSON.stringify({ id: 5, skin: g }), JSON.stringify({ id: ['p1'], skin: g }), JSON.stringify({ id: 'x'.repeat(40), skin: g }),
  ];
  for (const b of blobs) {
    let p;
    assert.doesNotThrow(() => { p = page({ store: { tauSkin: b } }); }, b.slice(0, 40));
    assert.deepEqual(p.props(), {}, 'the standard look shows for: ' + b.slice(0, 50));
    assert.equal(p.html.hasAttribute('data-skin-caps'), false);
    assert.equal(p.store.getItem('tauSkin'), null, 'the key is removed: ' + b.slice(0, 50));
    assert.equal(p.T.active().id, 'std');
    assert.equal(p.w.eval('({}).polluted'), undefined);
    p.w.close();
  }
  assert.equal(({}).polluted, undefined);
});

test('a stored skin that is good is applied before anything else runs, its id only counts when it is the profile it says', () => {
  const night = JSON.parse(JSON.stringify({ id: 'night-watch', skin: page().T.PRESETS[1].skin }));
  let p = page({ store: { tauSkin: JSON.stringify(night) } });
  assert.equal(p.props()['--c-panel'], '#161d26');
  assert.equal(p.props()['--r-3'], '2px');
  assert.equal(p.html.getAttribute('data-skin-caps'), 'on');
  assert.equal(p.T.active().id, 'night-watch');
  p.w.close();
  // the id of a preset on a skin that is not that preset is dropped: it is an unsaved variant
  const changed = { id: 'night-watch', skin: { ...night.skin, name: 'My night' } };
  p = page({ store: { tauSkin: JSON.stringify(changed) } });
  assert.equal(p.T.active().id, null);
  assert.equal(p.T.active().skin.name, 'My night');
  p.w.close();
  // 'std' on a skin that is not the standard look is not std either
  p = page({ store: { tauSkin: JSON.stringify({ id: 'std', skin: night.skin }) } });
  assert.equal(p.T.active().id, null);
  p.w.close();
  // a saved id is kept as it is
  p = page({ store: { tauSkin: JSON.stringify({ id: 'p3', skin: night.skin }) } });
  assert.equal(p.T.active().id, 'p3');
  p.w.close();
});

test('a skin\'s colours show in their own appearance only; its type and shape show in both, and the theme switch re-applies', () => {
  const salt = page().T.PRESETS[2];
  const p = page({ store: { tauSkin: JSON.stringify({ id: salt.id, skin: salt.skin }) } }); // Dayside skin, the system is dark
  assert.equal(p.props()['--c-panel'], undefined, 'no colours in Dark');
  assert.equal(p.props()['color-scheme'], undefined);
  assert.equal(p.props()['--r-3'], '8px', 'the shape shows');
  assert.equal(p.props()['--t-md'], '14.3px', 'and the text size');
  assert.equal(p.T.shows(), false);
  p.w.TauLook.setTheme('light');
  assert.equal(p.props()['--c-panel'], '#fbf9f4');
  assert.equal(p.props()['color-scheme'], 'light');
  assert.equal(p.T.shows(), true);
  p.w.TauLook.setTheme('dark');
  assert.equal(p.props()['--c-panel'], undefined);
  assert.equal(p.props()['--r-3'], '8px');
  p.w.close();
});

test('a change of the key in another window re-applies, and a hostile value written there is dropped', () => {
  const p = page();
  const night = p.T.PRESETS[1];
  p.store.setItem('tauSkin', JSON.stringify({ id: night.id, skin: night.skin }));
  p.w.dispatchEvent(new p.w.StorageEvent('storage', { key: 'tauSkin' }));
  assert.equal(p.props()['--c-panel'], '#161d26');
  p.store.setItem('tauSkin', '{"skin":{"colours":{"background":"red"}}}');
  p.w.dispatchEvent(new p.w.StorageEvent('storage', { key: 'tauSkin' }));
  assert.deepEqual(p.props(), {});
  assert.equal(p.store.getItem('tauSkin'), null);
  p.store.setItem('tauSkin', JSON.stringify({ id: night.id, skin: night.skin }));
  p.w.dispatchEvent(new p.w.StorageEvent('storage', { key: 'tauOther' }));
  assert.deepEqual(p.props(), {}, 'another key changes nothing');
  p.w.close();
});

test('storage that is blocked: the skin still shows and lasts until the page is closed; storage that refuses to write says so', () => {
  const p = page({ blocked: true });
  assert.deepEqual(p.props(), {});
  assert.equal(p.T.active().id, 'std');
  const night = p.T.PRESETS[1];
  const r = p.T.setActive(night.skin, night.id);
  assert.equal(r.ok, true);
  assert.equal(r.stored, false);
  assert.equal(p.props()['--c-panel'], '#161d26');
  assert.equal(p.T.active().id, 'night-watch');
  assert.deepEqual(plain(p.T.loadProfiles()), []);
  const s = p.T.saveProfiles([{ id: 'p1', skin: good() }]);
  assert.equal(s.ok, false);
  assert.equal(s.blocked, true);
  assert.doesNotThrow(() => p.T.reset());
  assert.deepEqual(p.props(), {});
  p.w.close();
  const q = page({ noSet: true });
  const r2 = q.T.setActive(q.T.PRESETS[0].skin, 'dust-line');
  assert.equal(r2.ok, true);
  assert.equal(r2.stored, false);
  assert.equal(q.T.saveProfiles([{ id: 'p1', skin: good() }]).blocked, true);
  q.w.close();
});

test('setActive reads the skin through the reader first: a bad skin changes nothing', () => {
  const p = page();
  const night = p.T.PRESETS[1];
  p.T.setActive(night.skin, night.id);
  const before = p.props();
  for (const bad of [null, undefined, 5, 'x', [], {}, withPath(good(), 'colours.background', 'red'), withPath(good(), 'name', TAG), withPath(good(), 'type.textScale', 9), { ...good(), shell: {} }]) {
    const r = p.T.setActive(bad, 'p1');
    assert.equal(r.ok, false);
    assert.deepEqual(p.props(), before);
    assert.equal(p.T.active().id, 'night-watch');
  }
  assert.equal(p.store.getItem('tauSkin') !== null, true);
  p.w.close();
});

const profile = (id, o) => ({ id, skin: o });
const named = (n) => ({ ...good(), name: n });

test('the saved list: at most 12, names unique without regard to case, built-in names refused, every entry read through the reader', () => {
  const p = page();
  const T = p.T;
  assert.equal(T.saveProfiles([profile('p1', named('One')), profile('p2', named('Two'))]).ok, true);
  assert.deepEqual(plain(T.loadProfiles().map((x) => x.skin.name)), ['One', 'Two']);
  // duplicate names
  for (const list of [[profile('p1', named('One')), profile('p2', named('One'))], [profile('p1', named('One')), profile('p2', named('ONE'))], [profile('p1', named('One')), profile('p2', named(' one '))]]) {
    const r = T.saveProfiles(list);
    assert.equal(r.ok, false);
    assert.match(r.error, /used twice/);
  }
  // built-in names, in any case
  for (const n of ['Tau standard', 'tau STANDARD', 'Dust Line', 'night watch', 'SALT FLAT', 'Basalt Quiet', 'Lantern Hall', 'Copper Ledger']) assert.equal(T.saveProfiles([profile('p1', named(n))]).ok, false, n);
  // duplicate ids, bad ids
  assert.equal(T.saveProfiles([profile('p1', named('A')), profile('p1', named('B'))]).ok, false);
  for (const id of ['', 'p', 'P1', 'p1x', 'x1', '1', 'p1234567', '__proto__', 'std', 'dust-line', null, 5, 'p-1']) assert.equal(T.saveProfiles([profile(id, named('A'))]).ok, false, String(id));
  // twelve are fine, thirteen are not
  const many = (n) => Array.from({ length: n }, (_, i) => profile('p' + (i + 1), named('Profile ' + String.fromCharCode(65 + i))));
  assert.equal(T.saveProfiles(many(12)).ok, true);
  assert.equal(T.loadProfiles().length, 12);
  assert.equal(T.saveProfiles(many(13)).ok, false);
  assert.equal(T.loadProfiles().length, 12, 'a refused save leaves the list as it was');
  // not a list, hostile entries
  for (const bad of [null, undefined, {}, 'x', 5, [null], [5], [{}], [{ id: 'p1' }], [{ skin: good() }], [profile('p1', withPath(good(), 'colours.background', 'red'))], [{ id: 'p1', skin: good(), extra: 1 }]]) assert.equal(T.saveProfiles(bad).ok, false, JSON.stringify(bad));
  // an empty list removes the key
  assert.equal(T.saveProfiles([]).ok, true);
  assert.equal(p.store.getItem('tauSkins'), null);
  assert.equal(T.nextId([profile('p1', good()), profile('p2', good()), profile('p4', good())]), 'p3');
  p.w.close();
});

test('a stored list that is corrupt or hostile: the bad entries are dropped, the good ones kept, a broken blob is removed, nothing throws', () => {
  const g = (n, extra = {}) => ({ ...named(n), ...extra });
  const mk = (profiles, v = 1) => JSON.stringify({ v, profiles });
  const dup = mk([profile('p1', g('Same')), profile('p2', g('same')), profile('p3', g('Other'))]);
  let p = page({ store: { tauSkins: dup } });
  assert.deepEqual(plain(p.T.loadProfiles().map((x) => x.id)), ['p1', 'p3'], 'a repeated name is dropped');
  p.w.close();
  p = page({ store: { tauSkins: mk([profile('p1', g('Keep')), profile('p1', g('Again')), profile('p2', g('Dust Line')), profile('p3', g('Tau Standard')), profile('x', g('Bad Id')), profile('p4', withPath(g('Bad Colour'), 'colours.accent', 'url(x)')), { id: 'p5' }, 5, null, 'x', [], profile('p6', g('Fine'))]) } });
  assert.deepEqual(plain(p.T.loadProfiles().map((x) => x.skin.name)), ['Keep', 'Fine']);
  p.w.close();
  const thirty = Array.from({ length: 30 }, (_, i) => profile('p' + (i + 1), g('Many ' + String.fromCharCode(65 + (i % 26)) + String.fromCharCode(97 + Math.floor(i / 26)))));
  p = page({ store: { tauSkins: mk(thirty) } });
  assert.equal(p.T.loadProfiles().length, 12, 'capped');
  p.w.close();
  for (const blob of ['', '{', 'nope', '[]', 'null', '5', '"x"', '{}', '{"v":1}', '{"v":1,"profiles":{}}', '{"v":2,"profiles":[]}', '{"v":"1","profiles":[]}', mk([], 2), 'x'.repeat(300000), '['.repeat(9000), '{"__proto__":{"polluted":1}}',
    ]) {
    let q;
    assert.doesNotThrow(() => { q = page({ store: { tauSkins: blob } }); });
    let list;
    assert.doesNotThrow(() => { list = q.T.loadProfiles(); });
    assert.deepEqual(plain(list), [], blob.slice(0, 40));
    if (blob) assert.equal(q.store.getItem('tauSkins'), null, 'removed: ' + blob.slice(0, 40));
    assert.deepEqual(q.props(), {}, 'a bad list never changes the page');
    assert.equal(q.w.eval('({}).polluted'), undefined);
    q.w.close();
  }
  // a good list in which every entry is hostile gives an empty list and keeps the key (only a blob that cannot be read at all is removed)
  const allBad = page({ store: { tauSkins: '{"v":1,"profiles":[{"id":"p1","skin":{"__proto__":{"polluted":1}}}]}' } });
  assert.deepEqual(plain(allBad.T.loadProfiles()), []);
  assert.equal(allBad.w.eval('({}).polluted'), undefined);
  allBad.w.close();
  const blocked = page({ blocked: true });
  assert.deepEqual(plain(blocked.T.loadProfiles()), []);
  blocked.w.close();
});

test('the files keep to the rules: no markup from a string, no code from a string, no network, no style attribute written as text, every storage call in a try', () => {
  for (const f of ['skin-boot.js', 'skin-studio.js']) {
    const src = read(f);
    for (const bad of ['innerHTML', 'outerHTML', 'insertAdjacentHTML', 'document.write', 'eval(', 'new Function', 'setTimeout(' + QUOTE, "setTimeout('", 'fetch(', 'XMLHttpRequest', 'WebSocket', 'sendBeacon', 'importScripts', "setAttribute('style'", 'setAttribute("style"', "setAttribute('on", 'cssText', '.style = ', 'javascript:', 'location.', 'window.open', 'import(']) {
      assert.ok(!src.includes(bad), f + ' contains ' + bad);
    }
    for (const m of src.matchAll(/localStorage\.(get|set|remove)Item/g)) assert.ok(src.slice(Math.max(0, m.index - 140), m.index).includes('try {'), f + ': a storage call is not in a try: ' + src.slice(m.index, m.index + 40));
    for (const m of src.matchAll(/\.style\.setProperty\(/g)) assert.ok(/put\b|ss-sw|el\.style/.test(src.slice(Math.max(0, m.index - 80), m.index + 60)), f + ': a setProperty outside put(): ' + src.slice(m.index - 40, m.index + 40));
  }
  const boot = read('skin-boot.js');
  assert.equal([...boot.matchAll(/\.style\.setProperty\(/g)].length, 1, 'one place sets a property, behind the fixed list');
  const css = read('skin-studio.css');
  assert.equal(/#[0-9a-fA-F]{3,8}\b/.test(css.replace(/\/\*[\s\S]*?\*\//g, '')), false, 'no colour of its own in the stylesheet: tokens only');
  assert.equal(/url\s*\(|@import|expression|javascript:/i.test(css), false);
  assert.equal(/rgba?\(/.test(css), false);
  for (const m of css.matchAll(/font-size:\s*(\d+(?:\.\d+)?)px/g)) assert.ok(Number(m[1]) >= 11, 'text under 11 px: ' + m[0]);
  for (const m of css.matchAll(/font:[^;}]*?(\d+(?:\.\d+)?)px/g)) assert.ok(Number(m[1]) >= 11, 'text under 11 px: ' + m[0]);
});
