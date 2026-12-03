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

test('a good skin is read, and every one of the six presets reads back from its own export and passes every check', () => {
  const p = page();
  const r = p.T.validate(text(good()));
  assert.equal(r.ok, true, JSON.stringify(plain(r.errors)));
  assert.deepEqual(plain(r.skin), good());
  assert.equal(p.T.PRESETS.length, 6);
  assert.deepEqual(plain(p.T.PRESETS.map((x) => x.skin.name)), ['Dust Line', 'Night Watch', 'Salt Flat', 'Basalt Quiet', 'Lantern Hall', 'Copper Ledger']);
  for (const x of p.T.PRESETS) {
    const d = p.T.derive(x.skin);
    assert.equal(d.checks.length, 14, x.skin.name);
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
    'url(http://example.invalid/x.png)', 'URL (x)', 'a url ( b', 'javascript:alert(1)', 'JaVaScRiPt:1', 'expression(alert(1))', 'EXPRESSION (1)', "@import 'x'", '@import url(x)',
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
  assert.deepEqual(need, { appearance: null, text: 4.5, texttint: 4.5, dim: 4.5, dimtint: 4.5, rule: 3, accent: 4.5, onspice: 4.5, onblue: 4.5, switch: 3, heading: 4.5, focus: 3, status: 4.5, inks: 3 });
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
  // a saved id is kept while the skin is that saved profile (the list says so); without it the id is dropped
  p = page({ store: { tauSkins: JSON.stringify({ v: 1, profiles: [{ id: 'p3', skin: { ...night.skin, name: 'Kept night' } }] }), tauSkin: JSON.stringify({ id: 'p3', skin: { ...night.skin, name: 'Kept night' } }) } });
  assert.equal(p.T.active().id, 'p3');
  p.w.close();
  p = page({ store: { tauSkin: JSON.stringify({ id: 'p3', skin: night.skin }) } });
  assert.equal(p.T.active().id, null);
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
  // an empty list keeps the counter (an id that was used is not used again); a browser that never kept a profile has no key
  assert.equal(T.saveProfiles([]).ok, true);
  assert.deepEqual(plain(JSON.parse(p.store.getItem('tauSkins'))), { v: 1, profiles: [], next: 13 });
  assert.deepEqual(plain(T.loadProfiles()), []);
  assert.equal(T.nextId([]), 'p13');
  p.w.close();
  const fresh = page();
  assert.equal(fresh.T.saveProfiles([]).ok, true);
  assert.equal(fresh.store.getItem('tauSkins'), null, 'nothing was ever kept: no key');
  assert.equal(fresh.T.nextId([profile('p1', good()), profile('p2', good()), profile('p4', good())]), 'p5', 'the next number, not the lowest free one');
  fresh.w.close();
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

// ---- the review of PR 1484: the contrast gate is the twin of the palette rules, and the reader is stricter about numbers, names and tables ----
const DARKGROUND = { background: '#1c1b1a', panel: '#282726' };
const withColours = (c) => { const o = good(); o.colours = { ...o.colours, ...c }; return o; };
const hexRGB = (h) => [1, 3, 5].map((i) => parseInt(h.slice(i, i + 2), 16));
const hovered = (h) => '#' + hexRGB(h).map((v) => Math.round(v * 0.86 + 255 * 0.14).toString(16).padStart(2, '0')).join(''); // a hovered primary button: 86 % of its fill, the rest white
const rgbOf = (h) => [1, 3, 5].map((i) => parseInt(h.slice(i, i + 2), 16));
const checkOf = (p, o, id) => plain(p.T.derive(o).checks).find((c) => c.id === id);

test('the label on the accent button holds 4.5:1 on the colour the button is drawn in (the lifted accent), also hovered, for every accent', () => {
  const p = page();
  const accents = ['#3f6fc0', '#4a78c8', '#5a82cf', '#2a5cab', '#767676', '#808080', '#8a8a8a', '#b04040', '#40a060', '#d2a84c', '#ffffff', '#c0c0c0', '#000000', '#e0642a'];
  for (const accent of accents) {
    for (const [bg, panel] of [['#1c1b1a', '#282726'], ['#0e1319', '#161d26'], ['#2a2a2a', '#333333']]) {
      const t = p.T.derive(withColours({ background: bg, panel, accent })).tokens;
      assert.ok(p.T.ratio(t['--c-on-spice'], t['--c-spice']) >= 4.5, accent + ' on ' + bg + ': ' + t['--c-on-spice'] + ' on ' + t['--c-spice']);
      assert.ok(p.T.ratio(t['--c-on-spice'], hovered(t['--c-spice'])) >= 4.5, accent + ' on ' + bg + ' hovered');
    }
  }
  // the reviewer's accent: a white label on the lifted #90aad3 was 2.37:1
  const t = p.T.derive(withColours({ ...DARKGROUND, accent: '#2a5cab' })).tokens;
  assert.ok(p.T.ratio(t['--c-on-spice'], t['--c-spice']) >= 4.5);
  // and the check exists and says so
  assert.equal(checkOf(p, withColours({ ...DARKGROUND, accent: '#d2a84c' }), 'onspice').pass, true);
  assert.equal(checkOf(p, withColours({ ...DARKGROUND, accent: '#d2a84c' }), 'onspice').need, 4.5);
});

test('the accent as a fill of a button and a switch is moved to the nearest colour that works, and the user is told; nothing is refused for it', () => {
  const p = page();
  // stock dark with "use custom colours" ticked passes every check (the standard accent is 2.6:1 on the page and would fail as a switch)
  for (const theme of ['dark', 'light']) {
    const stock = JSON.parse(JSON.stringify(p.T.standard(theme)));
    stock.colours.custom = true;
    const r = p.T.validateValue(stock);
    assert.equal(r.ok, true, theme + ': ' + JSON.stringify(plain(r.errors)));
    assert.deepEqual(plain(p.T.derive(stock).checks.filter((c) => !c.pass)), [], theme);
  }
  // the five accents of the review are accepted on every preset's colours (in the preset's own appearance)
  for (const x of p.T.PRESETS) for (const accent of ['#2a5cab', '#c0392b', '#8e44ad', '#2c5f8d', '#6272a4']) {
    const o = JSON.parse(JSON.stringify(x.skin));
    o.colours.accent = accent;
    const r = p.T.validateValue(o);
    assert.equal(r.ok, true, x.skin.name + ' with ' + accent + ': ' + JSON.stringify(plain(r.errors)));
    const t = p.T.derive(o).tokens;
    assert.ok(Math.min(p.T.ratio(t['--c-switch'], o.colours.background), p.T.ratio(t['--c-switch'], o.colours.panel)) >= 3, x.skin.name + ' ' + accent + ': the switch holds 3:1');
    assert.ok(p.T.ratio(t['--c-on-switch'], t['--c-switch']) >= 4.5 && p.T.ratio(t['--c-on-blue'], t['--c-blue']) >= 4.5, 'the labels hold');
  }
  // a moved accent says so, with both colours, and a colour that already works is left alone
  const dark = withColours({ ...DARKGROUND, accent: '#2a5cab' });
  const d = p.T.derive(dark);
  const note = plain(d.notes).find((n) => /as a switch moved from #2a5cab to #[0-9a-f]{6} for contrast/.test(n));
  assert.ok(note, JSON.stringify(plain(d.notes)));
  assert.notEqual(d.tokens['--c-switch'], '#2a5cab');
  assert.ok(note.includes(d.tokens['--c-switch']), 'the note names the colour it moved to');
  const fine = p.T.derive(withColours({ ...DARKGROUND, accent: '#e8883f' }));
  assert.equal(fine.tokens['--c-switch'], '#e8883f');
  assert.equal(fine.notes.some((n) => /switch moved|button fill moved/.test(n)), false);
  // the colour that is moved keeps its hue family: a blue stays blue
  const sw = rgbOf(d.tokens['--c-switch']);
  assert.ok(sw[2] > sw[0] && sw[2] > sw[1] - 1, 'a blue accent is still a blue: ' + d.tokens['--c-switch']);
  // an accent equal to the panel is moved too (it used to be refused)
  assert.equal(p.T.validateValue(withColours({ ...DARKGROUND, accent: '#282726' })).ok, true);
  assert.equal(p.T.validateValue(withColours({ appearance: 'light', background: '#e8e0d0', panel: '#f5f2ea', accent: '#f0ece0' })).ok, true);
  // the checks still exist and pass on the moved colours
  assert.equal(checkOf(p, dark, 'switch').pass, true);
  assert.equal(checkOf(p, dark, 'onblue').pass, true);
});

test('a focus ring or a border typed in the fine-tune boxes must hold on all four surfaces (page, panel, raised and sunken)', () => {
  const p = page();
  // the reviewer's payloads
  const focus = { background: '#000000', panel: '#5e5e5e', accent: '#ffffff', secondary: '#ffffff', overrides: { focus: '#000000' } };
  assert.equal(p.T.validateValue(withColours(focus)).ok, false);
  assert.equal(checkOf(p, withColours(focus), 'focus').pass, false);
  assert.ok(checkOf(p, withColours(focus), 'focus').value < 3);
  const rule = { background: '#666666', panel: '#666666', accent: '#ffffff', secondary: '#ffffff', overrides: { rule: '#000000' } };
  assert.equal(p.T.validateValue(withColours(rule)).ok, false);
  assert.equal(checkOf(p, withColours(rule), 'rule').pass, false, 'a border that holds on three surfaces but not on the sunken one');
  // good overrides still pass
  assert.equal(p.T.validateValue(withColours({ ...DARKGROUND, overrides: { focus: '#ffffff', rule: '#aaaaaa' } })).ok, true);
});

test('the appearance bounds are tight and the text must hold on the tints components draw from the accent and the status colours', () => {
  const p = page();
  const grey = withColours({ background: '#6c6c6c', panel: '#6c6c6c', accent: '#ffffff', secondary: '#ffffff' });
  const r = p.T.validateValue(grey);
  assert.equal(r.ok, false, 'a mid grey is not a dark skin');
  assert.ok(plain(r.errors).some((e) => /dark enough for Dark/.test(e.msg)));
  assert.equal(checkOf(p, grey, 'appearance').pass, false);
  // text that holds on the four surfaces but not on a selected row (the accent tint) or an alert
  const tinted = withColours({ background: '#101010', panel: '#181818', overrides: { text: '#9a9a9a' } });
  assert.equal(checkOf(p, tinted, 'text').pass, true);
  assert.equal(checkOf(p, tinted, 'texttint').pass, false);
  assert.equal(p.T.validateValue(tinted).ok, false);
  const quiet = withColours({ background: '#101010', panel: '#181818', overrides: { dim: '#9a9a9a' } });
  assert.equal(checkOf(p, quiet, 'dim').pass, true);
  assert.equal(checkOf(p, quiet, 'dimtint').pass, false);
  // the fixed inks of the board and the category rail are drawn on the page and panels of a dark skin
  assert.ok(checkOf(p, good(), 'inks'), 'a dark skin has the check');
  assert.ok(checkOf(p, withColours({ appearance: 'light', background: '#e8e0d0', panel: '#f5f2ea', accent: '#1f6b66' }), 'inks'), 'and a Dayside skin has it too, with the Dayside inks');
  // every preset still passes every check (the Dayside ones too), and a light skin that is not light enough is refused
  for (const x of p.T.PRESETS) assert.deepEqual(plain(p.T.derive(x.skin).checks.filter((c) => !c.pass)), [], x.skin.name);
  assert.equal(p.T.validateValue(withColours({ appearance: 'light', background: '#a0a0a0', panel: '#a8a8a8', accent: '#1f6b66' })).ok, false);
});

test('a failing ratio is shown with enough decimals: 4.4996 and not 4.5, needs 4.5', () => {
  const p = page();
  let hit = null;
  for (let v = 0x70; v < 0xb0 && !hit; v++) for (let d = 0; d < 24 && !hit; d++) {
    const hex = '#' + [v, v, Math.min(255, v + d)].map((n) => n.toString(16).padStart(2, '0')).join('');
    const c = checkOf(p, withColours({ background: '#101010', panel: '#181818', overrides: { text: hex } }), 'text');
    if (!c.pass && c.value > 4.49 && c.value < 4.5) hit = { hex, c };
  }
  assert.ok(hit, 'a text colour just under 4.5:1 exists in the sweep');
  assert.ok(hit.c.value < 4.5, 'cut, not rounded up to 4.5: ' + hit.c.value);
  const r = p.T.validateValue(withColours({ background: '#101010', panel: '#181818', overrides: { text: hit.hex } }));
  assert.ok(plain(r.errors).some((e) => e.msg.includes(String(hit.c.value) + ':1, needs 4.5:1')), JSON.stringify(plain(r.errors)));
  // a passing value is still shown with two decimals
  const ok = checkOf(p, good(), 'text');
  assert.equal(ok.value, Math.round(ok.value * 100) / 100);
});

test('a saved id only counts while the skin is that saved profile: a changed copy applied without Save is an unsaved variant, and so is a stored one', () => {
  const night = page().T.PRESETS[1].skin;
  const saved = { ...JSON.parse(JSON.stringify(night)), name: 'Mine' };
  const list = JSON.stringify({ v: 1, profiles: [{ id: 'p1', skin: saved }] });
  const changed = { ...saved, colours: { ...saved.colours, accent: '#e0642a' } };
  // applied through the API
  let p = page({ store: { tauSkins: list } });
  assert.equal(p.T.setActive(saved, 'p1').ok, true);
  assert.equal(p.T.active().id, 'p1');
  assert.equal(p.T.setActive(changed, 'p1').ok, true);
  assert.equal(p.T.active().id, null, 'the id of a saved profile is not kept on a skin that differs from it');
  assert.equal(JSON.parse(p.store.getItem('tauSkin')).id, null, 'and it is not stored');
  p.w.close();
  // found in the storage at load
  p = page({ store: { tauSkins: list, tauSkin: JSON.stringify({ id: 'p1', skin: changed }) } });
  assert.equal(p.T.active().id, null);
  p.w.close();
  p = page({ store: { tauSkins: list, tauSkin: JSON.stringify({ id: 'p1', skin: saved }) } });
  assert.equal(p.T.active().id, 'p1');
  p.w.close();
  // an id of a profile that is not in the list is no profile
  p = page({ store: { tauSkin: JSON.stringify({ id: 'p7', skin: saved }) } });
  assert.equal(p.T.active().id, null);
  p.w.close();
});

test('names are read in their normal form: look-alikes of a built-in name, blank-looking letters and a name without a visible letter are refused; width forms are folded', () => {
  const p = page();
  const cyrA = String.fromCharCode(0x430);
  const cyrE = String.fromCharCode(0x435);
  const greekO = String.fromCharCode(0x3bf);
  const name = (v, field = 'name') => p.T.validateValue(withPath(good(), field, v));
  for (const v of ['Tau st' + cyrA + 'ndard', 'Dust Lin' + cyrE, 'N' + greekO + 'rth', 'Basalt Quiet'.replace('a', cyrA)]) {
    const r = name(v);
    if (v.startsWith('N')) { assert.equal(r.ok, true, 'not a built-in name: ' + v); continue; }
    assert.equal(r.ok, false, v);
    assert.ok(plain(r.errors).some((e) => e.path === 'name' && /too close to the name of a built-in skin/.test(e.msg)), JSON.stringify(plain(r.errors)));
  }
  assert.equal(p.T.builtinName('Tau st' + cyrA + 'ndard'), true);
  assert.equal(p.T.builtinName('TAU STANDARD'), true);
  assert.equal(p.T.builtinName('Tau standards'), false);
  // the real built-in name is a name like any other for the reader (the presets are such skins)
  assert.equal(name('Dust Line').ok, true);
  // blank-looking characters, in the name and in the author
  for (const code of [0x3164, 0x115f, 0x1160, 0xffa0, 0x2800, 0x200b, 0x2060, 0xfeff, 0xad, 0x202e]) {
    const ch = String.fromCharCode(code);
    assert.equal(name(ch).ok, false, 'name of only U+' + code.toString(16));
    assert.equal(name('A' + ch + 'B').ok, false, 'name with U+' + code.toString(16));
    assert.equal(name('A' + ch + 'B', 'author').ok, false, 'author with U+' + code.toString(16));
  }
  assert.equal(name('   ').ok, false);
  assert.equal(name('...').ok, false, 'a name needs a letter or a digit');
  assert.equal(name('', 'author').ok, true, 'an empty author is fine');
  // full-width forms are folded to the normal letters, in what is read and what is exported
  const full = name(String.fromCharCode(0xff24) + 'usk ' + String.fromCharCode(0xff11));
  assert.equal(full.ok, true);
  assert.equal(full.skin.name, 'Dusk 1');
  assert.equal(JSON.parse(p.T.exportText(full.skin)).name, 'Dusk 1');
  // the length is the length of the normal form: ligatures that grow when folded count as grown
  assert.equal(name(String.fromCharCode(0xfb03).repeat(14)).ok, false, '14 ffi ligatures are 42 letters');
});

test('numbers are snapped to their step: 3.99999999999 is 4 and 1e-12 is 0; what is not on a step is refused', () => {
  const p = page();
  const set = (path, v) => p.T.validateValue(withPath(good(), path, v));
  const a = set('shape.radius', 3.99999999999);
  assert.equal(a.ok, true);
  assert.equal(a.skin.shape.radius, 4);
  const b = set('type.headingTracking', 1e-12);
  assert.equal(b.ok, true);
  assert.equal(b.skin.type.headingTracking, 0);
  assert.equal(Object.is(b.skin.type.headingTracking, 0), true);
  assert.equal(set('type.textScale', 1.0500000000001).skin.type.textScale, 1.05);
  assert.equal(set('type.headingTracking', 0.07).skin.type.headingTracking, 0.07);
  assert.equal(set('shape.radius', 3.9999).ok, false);
  assert.equal(set('shape.radius', 4.0000001).ok, false);
  assert.equal(set('type.headingTracking', 0.0000001).ok, false);
  assert.equal(set('type.headingTracking', -1e-12).ok, false, 'below the range');
  // what is stored and exported is the snapped number, so it never writes 1e-12em
  assert.ok(!/e-/.test(p.T.exportText(b.skin)));
});

test('a value is read once: a getter that answers differently the second time cannot get a value past the list or the type', () => {
  const p = page();
  const flip = (obj, key, first, then) => { let n = 0; Object.defineProperty(obj, key, { enumerable: true, configurable: true, get() { n += 1; return n === 1 ? first : then; } }); };
  const o = good();
  flip(o.type, 'bodyFont', 'serif', 'x; y');
  flip(o.type, 'headingUppercase', true, 'yes');
  flip(o.colours, 'appearance', 'dark', 'neon');
  flip(o.shape, 'density', 'roomy', 'tiny');
  const r = p.T.validateValue(o);
  assert.equal(r.ok, true);
  assert.equal(r.skin.type.bodyFont, 'serif');
  assert.equal(r.skin.type.headingUppercase, true);
  assert.equal(r.skin.colours.appearance, 'dark');
  assert.equal(r.skin.shape.density, 'roomy');
  const t = good();
  flip(t, 'name', 'Fine', 'url(x)');
  assert.equal(p.T.validateValue(t).skin.name, 'Fine');
  const n = good();
  flip(n.shape, 'radius', 4, 99);
  assert.equal(p.T.validateValue(n).skin.shape.radius, 4);
});

test('the fixed lists cannot be changed by another script, and the list of properties has no prototype', () => {
  const p = page();
  for (const name of ['BODY_FONTS', 'HEAD_FONTS', 'DENSITY', 'SHADOW', 'OVR', 'ALLOWED', 'KEYS', 'PRESETS']) assert.equal(p.w.eval('Object.isFrozen(TauSkin.' + name + ')'), true, name + ' is frozen');
  for (const name of ['BODY_FONTS', 'HEAD_FONTS', 'DENSITY', 'SHADOW']) assert.equal(p.w.eval('Object.values(TauSkin.' + name + ').every(Object.isFrozen)'), true, name + ': every entry is frozen');
  assert.equal(p.w.eval('TauSkin.OVR.every(Object.isFrozen)'), true);
  assert.equal(p.w.eval('Object.getPrototypeOf(TauSkin.ALLOWED)'), null);
  assert.equal(p.w.eval("TauSkin.ALLOWED['toString']"), undefined);
  assert.equal(p.w.eval("TauSkin.ALLOWED['__proto__']"), undefined);
  assert.equal(p.w.eval("TauSkin.ALLOWED['--c-text']"), true);
  // trying to add a font, a shadow or a property name has no effect (the page runs in strict mode here, so it throws or is ignored)
  p.w.eval("try { TauSkin.BODY_FONTS.evil = ['Evil', 'x']; TauSkin.ALLOWED['--evil'] = true; TauSkin.DENSITY.compact[1] = 1; } catch (e) { /* frozen */ }");
  assert.equal(p.w.eval("TauSkin.BODY_FONTS.evil"), undefined);
  assert.equal(p.w.eval("TauSkin.ALLOWED['--evil']"), undefined);
  assert.equal(p.w.eval('TauSkin.DENSITY.compact[1]'), 28);
  assert.equal(p.T.validateValue(withPath(good(), 'type.bodyFont', 'evil')).ok, false);
});

test('a stored list with many bad entries before the good ones keeps the good ones; the cap of 12 counts what is kept', () => {
  const p0 = page();
  const goodOne = (i) => ({ id: 'p' + (100 + i), skin: { ...good(), name: 'Kept ' + String.fromCharCode(65 + i) } });
  const bad = Array.from({ length: 24 }, (_, i) => ({ id: 'p' + (i + 1), skin: { __proto__: null, name: 'bad ' + i } }));
  const badText = JSON.stringify({ v: 1, profiles: bad.map((b) => ({ id: b.id, skin: { name: b.skin.name } })).concat(Array.from({ length: 6 }, (_, i) => goodOne(i))) });
  const p = page({ store: { tauSkins: badText } });
  const list = plain(p.T.loadProfiles());
  assert.equal(list.length, 6, 'the six good ones after 24 bad ones');
  assert.deepEqual(list.map((r) => r.skin.name), ['Kept A', 'Kept B', 'Kept C', 'Kept D', 'Kept E', 'Kept F']);
  // saving what was loaded keeps all six
  assert.equal(p.T.saveProfiles(list).ok, true);
  assert.equal(JSON.parse(p.store.getItem('tauSkins')).profiles.length, 6);
  p.w.close();
  // fourteen good ones after bad ones: 12 are kept
  const many = JSON.stringify({ v: 1, profiles: bad.map((b) => ({ id: b.id, skin: { name: b.skin.name } })).concat(Array.from({ length: 14 }, (_, i) => goodOne(i))) });
  const q = page({ store: { tauSkins: many } });
  assert.equal(q.T.loadProfiles().length, 12);
  q.w.close();
  p0.w.close();
});

test('the heading capitals rule reaches the locked page too: its page links the stylesheet that holds the rule', () => {
  const css = read('skin-studio.css');
  assert.ok(/html\[data-skin-caps="on"\]\s*:is\(h1,\s*h2,\s*h3,\s*h4\)\s*\{[^}]*text-transform:\s*uppercase/.test(css), 'the rule is in skin-studio.css');
  const locked = read('locked.html');
  assert.ok(locked.includes('href="/skin-studio.css"'), 'locked.html links the stylesheet');
  assert.ok(locked.includes('href="/skin-studio.css"') && locked.indexOf('href="/skin-studio.css"') < locked.indexOf('</head>'));
  const idx = read('index.html');
  assert.ok(idx.includes('href="/skin-studio.css"'));
});

// ---- the second review of PR 1484 ----
const profileOf = (id, name) => ({ id, skin: { ...good(), name } });

test('a saved id is never used again: the counter is kept with the list, survives a delete and a reload, and a hostile counter is ignored', () => {
  const p = page();
  const T = p.T;
  assert.equal(T.saveProfiles([profileOf('p1', 'One'), profileOf('p2', 'Two')]).ok, true);
  assert.equal(T.saveProfiles([profileOf('p2', 'Two')]).ok, true, 'p1 is deleted');
  assert.equal(T.nextId(plain(T.loadProfiles())), 'p3', 'the lowest free id was p1: it is not handed out again');
  assert.equal(T.saveProfiles([]).ok, true, 'and when everything is deleted');
  assert.equal(T.nextId([]), 'p3');
  // another page over the same storage (a reload, or another window) goes on from the counter
  const q = page({ store: { tauSkins: p.store.getItem('tauSkins') } });
  assert.equal(q.T.nextId([]), 'p3');
  assert.equal(q.T.saveProfiles([profileOf('p3', 'Three')]).ok, true);
  assert.equal(JSON.parse(q.store.getItem('tauSkins')).next, 4);
  // a counter raised by another window is honoured by this one at its next save
  q.store.setItem('tauSkins', JSON.stringify({ v: 1, profiles: [], next: 9 }));
  assert.equal(q.T.nextId([]), 'p9');
  assert.equal(q.T.saveProfiles([profileOf('p9', 'Nine')]).ok, true);
  // a counter that is not a whole number in range is ignored; the ids in the list still count
  for (const bad of ['x', -1, 0, 1.5, null, 1e9, [], {}]) {
    const h = page({ store: { tauSkins: JSON.stringify({ v: 1, profiles: [profileOf('p5', 'Five')], next: bad }) } });
    assert.equal(h.T.loadProfiles().length, 1);
    assert.equal(h.T.nextId(plain(h.T.loadProfiles())), 'p6', 'counter ' + JSON.stringify(bad));
    h.w.close();
  }
  // when the counter has run out the lowest free number is the last resort
  const big = page({ store: { tauSkins: JSON.stringify({ v: 1, profiles: [profileOf('p999999', 'Last')], next: 999999 }) } });
  assert.equal(big.T.nextId(plain(big.T.loadProfiles())), 'p1');
  big.w.close();
  q.w.close();
  p.w.close();
});

test('the Dayside inks of the board and the category rail are checked as the dark ones are: a Dayside skin that is only just light enough is refused', () => {
  const p = page();
  // the reviewer's payload: the rail gold of the Dayside looks was 2.42:1 on this page
  const dim = { appearance: 'light', background: '#b4b4b4', panel: '#b9b9b9', accent: '#1a4590', secondary: '#3a2a10' };
  const r = p.T.validateValue(withColours(dim));
  assert.equal(r.ok, false);
  assert.ok(plain(r.errors).some((e) => /board and category inks/.test(e.msg)), JSON.stringify(plain(r.errors)));
  assert.equal(checkOf(p, withColours(dim), 'appearance').pass, true, 'the appearance bound alone lets it through; the inks do not');
  assert.equal(checkOf(p, withColours(dim), 'inks').pass, false);
  assert.ok(checkOf(p, withColours(dim), 'inks').value < 3);
  // the standard look's own Dayside colours and the two Dayside presets pass
  assert.equal(checkOf(p, withColours({ appearance: 'light', background: '#e8e0d0', panel: '#f5f2ea', accent: '#1a4590' }), 'inks').pass, true);
  for (const x of p.T.PRESETS.filter((y) => y.skin.colours.appearance === 'light')) assert.equal(checkOf(p, x.skin, 'inks').pass, true, x.skin.name);
  // a Dayside skin one step lighter passes
  assert.equal(p.T.validateValue(withColours({ ...dim, background: '#e0e0e0', panel: '#ececec' })).ok, true);
});

test('the standard look the page holds follows the theme: after a switch to Dayside or back, the skin the studio starts from has the colours that show', () => {
  // booted in Dark, switched to Dayside
  let p = page();
  assert.equal(p.T.active().skin.colours.background, '#1c1b1a');
  p.w.TauLook.setTheme('light');
  assert.equal(p.T.active().id, 'std');
  assert.equal(p.T.active().skin.colours.appearance, 'light');
  assert.equal(p.T.active().skin.colours.background, '#e8e0d0');
  // booted in Dayside, switched to Dark: ticking "use custom colours" and applying shows the colours in Dark
  p.w.close();
  p = page({ light: true });
  assert.equal(p.T.active().skin.colours.appearance, 'light');
  p.w.TauLook.setTheme('dark');
  const a = p.T.active().skin;
  assert.equal(a.colours.appearance, 'dark');
  assert.equal(a.colours.background, '#1c1b1a');
  a.colours.custom = true;
  assert.equal(p.T.setActive(a, 'std').ok, true);
  assert.equal(p.T.shows(), true, 'the colours show in Dark');
  assert.equal(p.props()['--c-ground'], '#1c1b1a');
  // an applied skin is not replaced by a theme change
  p.w.TauLook.setTheme('light');
  assert.equal(p.T.active().skin.colours.custom, true);
  assert.equal(p.T.active().skin.colours.appearance, 'dark');
  p.w.close();
});

test('a name may hold the words of a link or code ("Expressionist", "Javascript fans") but not a link or a call', () => {
  const p = page();
  const name = (v) => p.T.validateValue(withPath(good(), 'name', v));
  for (const v of ['Expressionist', 'Javascript fans', 'My url', 'Expression of dusk', 'java script']) assert.equal(name(v).ok, true, v);
  for (const v of ['url(x)', 'URL (x)', 'expression(1)', 'EXPRESSION (1)', 'javascript:1', 'JaVaScRiPt :1']) assert.equal(name(v).ok, false, v);
  assert.equal(p.T.validateValue(withPath(good(), 'description', 'Javascript and expression, in words')).ok, true);
});

test('the numbers the contrast rules use are the ones the stylesheets of the design module use (hover of a primary button, hover of an alert, flash of a changed row)', () => {
  const p = page();
  const css = (f) => fs.readFileSync(path.join(here, '..', 'design', 'assets', f), 'utf8');
  const pct = (file, selector, token) => {
    const body = css(file);
    const i = body.indexOf(selector + ' {');
    assert.ok(i >= 0, file + ': ' + selector);
    const rule = body.slice(i, body.indexOf('}', i));
    const key = 'color-mix(in srgb, var(' + token + ') ';
    const j = rule.indexOf(key);
    assert.ok(j >= 0, file + ': ' + selector + ' has no mix of ' + token);
    return parseInt(rule.slice(j + key.length), 10);
  };
  let fill = 100;
  let warn = 0;
  for (const look of ['awakening', 'fremen', 'sietch']) {
    const f = 'components-' + look + '.css';
    fill = Math.min(fill, pct(f, '.d-btn.primary:hover:not(:disabled)', look === 'fremen' ? '--c-blue' : '--c-spice'));
    warn = Math.max(warn, pct(f, '.d-alert:hover', '--c-warn'));
  }
  const flash = pct('motion.css', '@keyframes d-flash { from', '--c-spice');
  assert.deepEqual(plain(p.T.RULES), { FILL_HOVER: fill, WARN_HOVER: warn, FLASH: flash });
});

test('the capitals of a skin do not leak into the studio: the preset names and the preview follow their own rules, not the page\'s', () => {
  const css = read('skin-studio.css').replace(/\r\n/g, '\n');
  // the page's rule has the specificity of an attribute and a type; the studio's rules for its own headings are more specific than that
  assert.ok(css.includes('.ss-dlg .ss-pcard h4{'), 'preset card names');
  assert.ok(/\.ss-dlg \.ss-pcard h4\{[^}]*text-transform:none/.test(css));
  assert.ok(css.includes('.ss-dlg .ss-pv :is(h1,h2,h3,h4){text-transform:none}'), 'the preview shows no capitals unless its draft asks');
  assert.ok(css.includes('.ss-dlg .ss-pv[data-skin-caps="on"] :is(h1,h2,h3,h4){text-transform:uppercase}'), 'and shows them when it does');
  assert.ok(css.includes('html[data-skin-caps="on"] :is(h1,h2,h3,h4){text-transform:uppercase}'), 'the page rule is still there');
});

// ---- the delta review of PR 1484 ----
test('the origin of an unsaved variant is kept beside it: bounded, validated, dropped when it is not exactly { id, fp } of a saved id, and it survives a reload', () => {
  const p = page();
  const T = p.T;
  const saved = { ...good(), name: 'Mine' };
  assert.equal(T.saveProfiles([{ id: 'p1', skin: saved }]).ok, true);
  const fp = T.fingerprint(saved);
  assert.match(fp, /^[0-9a-f]{1,14}$/);
  assert.notEqual(T.fingerprint({ ...saved, name: 'Mine too' }), fp, 'a changed skin has another fingerprint');
  assert.equal(T.fingerprint(JSON.parse(JSON.stringify(saved))), fp, 'and the same skin the same one');
  const changed = { ...saved, shape: { ...saved.shape, radius: 9 } };
  assert.equal(T.setActive(changed, 'p1', { id: 'p1', fp }).ok, true);
  assert.equal(T.active().id, null, 'a changed copy is not the profile');
  assert.deepEqual(plain(T.active().from), { id: 'p1', fp });
  assert.deepEqual(plain(JSON.parse(p.store.getItem('tauSkin')).from), { id: 'p1', fp });
  // a reload (another page over the same storage) keeps it
  const q = page({ store: { tauSkins: p.store.getItem('tauSkins'), tauSkin: p.store.getItem('tauSkin') } });
  assert.equal(q.T.active().id, null);
  assert.deepEqual(plain(q.T.active().from), { id: 'p1', fp });
  q.w.close();
  // an origin that is not exactly that is dropped, the skin is still read
  const bads = [{ id: 'p1' }, { fp: 'ab' }, { id: 'p1', fp: 'zz' }, { id: 'p1', fp: 'A1' }, { id: 'p1', fp: 'a'.repeat(15) }, { id: 'x1', fp: 'ab' }, { id: 'std', fp: 'ab' }, { id: 'dust-line', fp: 'ab' }, { id: '__proto__', fp: 'ab' },
    { id: 'p1', fp: 'ab', extra: 1 }, { id: 5, fp: 'ab' }, { id: 'p1', fp: 5 }, 'p1', 5, null, [], {}, [{ id: 'p1', fp: 'ab' }]];
  for (const bad of bads) {
    const h = page({ store: { tauSkin: JSON.stringify({ id: null, skin: changed, from: bad }) } });
    assert.equal(h.T.active().skin.name, 'Mine', JSON.stringify(bad));
    assert.equal(h.T.active().from, null, 'dropped: ' + JSON.stringify(bad));
    h.w.close();
  }
  // a key beside id, skin and from still refuses the whole record
  const x = page({ store: { tauSkin: JSON.stringify({ id: null, skin: changed, from: { id: 'p1', fp }, extra: 1 }) } });
  assert.equal(x.T.active().id, 'std');
  x.w.close();
  // an origin is kept only with a skin that is not a profile: a skin that is the profile has none, and Reset clears it
  assert.equal(T.setActive(saved, 'p1', { id: 'p1', fp }).ok, true);
  assert.equal(T.active().id, 'p1');
  assert.equal(T.active().from, null);
  assert.equal(JSON.parse(p.store.getItem('tauSkin')).from, undefined);
  T.setActive(changed, null, { id: 'p1', fp });
  T.reset();
  assert.equal(T.active().from, null);
  T.setActive(changed, null, { id: 'p1', fp });
  T.detach();
  assert.equal(T.active().from, null, 'a deleted profile is no origin');
  p.w.close();
});
