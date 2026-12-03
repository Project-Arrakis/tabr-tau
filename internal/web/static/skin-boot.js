// The skin of the editor (#1472, slice 1): the skin file, its strict reader, the colours it derives, the six presets, and the apply before the first paint.
// This is a file in the head of the page, not an inline script (the content security policy blocks those). It comes after look-boot.js and writes only custom properties (and two fixed attributes) on the
// root element, through the style object (setProperty), the way app.js already sets --hdr-h; no style attribute is ever written as text. The studio dialog (skin-studio.js) is only the control; everything that
// decides what a skin may hold is here, and the reader below is the only gate: a skin from a file, from the browser's storage or from the dialog is rebuilt from known keys, and anything else is refused.
// A skin is data, never code: one object { format: 'tau-skin', version: 1, name, author, description, colours, type, shape }.
//   colours  custom (on/off), appearance (dark | light), background, panel, accent, secondary (each exactly '#' and six hex digits), overrides (five named colours at most: text, dim, rule, heading, focus)
//   type     bodyFont (tau | system | serif | mono: fixed stacks of fonts already on the computer), headingFont (dune-rise | body), textScale (1 to 1.25, step .05), headingTracking (0 to .2, step .01), headingUppercase
//   shape    radius (0 to 12, whole), density (compact | standard | roomy), shadow (flat | standard | deep)
// Rules of the reader: the text is at most 16 KB and is parsed with JSON.parse in a try; a new object is built from the known keys only (an unknown key, __proto__, constructor and prototype are errors, never ignored);
// enumerations are compared with a fixed list; numbers must be finite, in range and on their step; booleans are strict; colours match a strict pattern; text fields are short and may hold letters, digits, spaces and
// . , ' & ( ) + - ! ? only (so no link, markup, quote, slash or colon can be typed) and never the words url( javascript expression; nothing from a file is ever used as markup, a selector, a property name or a file name.
// A skin with custom colours must also pass the nine contrast checks below (the palettes' thresholds); one that fails is refused at import, never applied, never saved, and at boot it is dropped.
// Where the skin shows: its colours win over the palette and show in their own appearance only (a Dayside skin does not recolour Dark); its type and shape apply in both. The standard look leaves the root clean.
// Storage (browser only): tauSkin holds the skin on the page ({ id, skin }), tauSkins the saved profiles ({ v: 1, profiles: [{ id, skin }] }, at most 12). Every read goes through the reader; a key that cannot be read is
// removed and the look's own colours show. Every storage call is in a try: where storage is off, a skin lasts until the page is closed.
(function (root) {
  'use strict';
  const doc = root.document;
  const html = doc.documentElement;
  const KEYS = Object.freeze({ active: 'tauSkin', list: 'tauSkins' });
  const MAX_BYTES = 16384;
  const MAX_PROFILES = 12;
  const MAX_LIST_BYTES = 262144;
  const MAX_ERRORS = 60;
  const HEX = /^#[0-9a-fA-F]{6}$/;
  const ID = /^[a-z0-9-]{1,24}$/;
  const SAVED_ID = /^p[0-9]{1,6}$/;
  const TEXT_OK = /^[\p{L}\p{N} .,'&()+!?-]*$/u;
  const TEXT_BAD = /(url\s*\(|javascript|expression)/i;
  const VALUE_BAD = /(url\s*\(|javascript|expression|[;{}<>\\/@])/i; // a last check on every value before it reaches a style
  const FORBIDDEN = ['__proto__', 'constructor', 'prototype'];
  const own = (o, k) => Object.prototype.hasOwnProperty.call(o, k);
  const isObj = (v) => v !== null && typeof v === 'object' && !Array.isArray(v);
  const clone = (v) => JSON.parse(JSON.stringify(v));

  /* ---- colour maths (the twin of the palette generator's rules: move a colour toward white or black in 4 % steps, only as far as the need requires) ---- */
  const clamp = (v, a, b) => Math.min(b, Math.max(a, v));
  const rgb = (h) => [1, 3, 5].map((i) => parseInt(h.slice(i, i + 2), 16));
  const toHex = (a) => '#' + a.map((v) => Math.round(clamp(v, 0, 255)).toString(16).padStart(2, '0')).join('');
  const mix = (a, b, t) => { const A = rgb(a); const B = rgb(b); return toHex(A.map((v, i) => v + (B[i] - v) * t)); };
  const lum = (h) => { const c = rgb(h).map((v) => { const x = v / 255; return x <= 0.03928 ? x / 12.92 : Math.pow((x + 0.055) / 1.055, 2.4); }); return 0.2126 * c[0] + 0.7152 * c[1] + 0.0722 * c[2]; };
  const ratio = (a, b) => { const x = lum(a); const y = lum(b); return (Math.max(x, y) + 0.05) / (Math.min(x, y) + 0.05); };
  const minOn = (c, surfs) => Math.min.apply(null, surfs.map((s) => ratio(c, s)));
  const lift = (c, surfs, need, dir) => {
    let t = 0;
    let out = c;
    while (minOn(out, surfs) < need && t < 1) { t = Math.min(1, t + 0.04); out = mix(c, dir, t); }
    return { color: out, t };
  };
  const rgba = (h, a) => 'rgba(' + rgb(h).join(',') + ',' + a + ')';

  /* ---- the standard look and the fixed lists ---- */
  const STD = {
    dark: { ground: '#1c1b1a', panel: '#282726', blue: '#2a5cab', rust: '#e8883f', ok: '#8ab872', warn: '#e8a85c', bad: '#f77c74', sky: '#84b8c4' },
    light: { ground: '#e8e0d0', panel: '#f5f2ea', blue: '#1a4590', rust: '#8f3a1c', ok: '#2f5e3c', warn: '#7e3e08', bad: '#9e2c1c', sky: '#1f5a6e' },
  };
  const BODY_FONTS = { tau: ['Tau standard', null], system: ['System', 'system-ui,"Segoe UI",sans-serif'], serif: ['Serif', 'Georgia,"Times New Roman",serif'], mono: ['Monospace', 'Consolas,"Cascadia Mono",monospace'] };
  const HEAD_FONTS = { 'dune-rise': ["Dune Rise, the editor's heading font"], body: ['Same as the body font'] }; // Dune Rise is listed first: it is the editor's own heading face, already shipped (no new font file)
  const DENSITY = { compact: ['Compact', 28, 0.85], standard: ['Standard', 32, 1], roomy: ['Roomy', 38, 1.2] };
  const SHADOW = { flat: ['Flat (none)', 'none', 'none'], standard: ['Standard', null, null], deep: ['Deep', '0 4px 16px rgba(0,0,0,.55)', '0 24px 60px rgba(0,0,0,.7)'] };
  const STD_SHADOW = { dark: ['0 6px 16px rgba(0,0,0,.45)', '0 16px 40px rgba(0,0,0,.55)'], light: ['0 6px 16px rgba(60,45,20,.2)', '0 16px 40px rgba(60,45,20,.28)'] };
  const BASE_T = { '--t-xs': 11, '--t-sm': 12, '--t-md': 13, '--t-lg': 15, '--t-xl': 18, '--t-2xl': 24 };
  const BASE_S = { '--s-1': 4, '--s-2': 8, '--s-3': 12, '--s-4': 16, '--s-5': 24, '--s-6': 32 };
  const TAU_BODY = '"Segoe UI Variable Text","Segoe UI","Trebuchet MS",system-ui,sans-serif';
  const TAU_DISPLAY = '"Segoe UI","Trebuchet MS",system-ui,sans-serif';
  const TAU_HEAD = '"Dune Rise",var(--t-display)';
  const OVR = [['text', 'Text'], ['dim', 'Quiet text'], ['rule', 'Borders of controls'], ['heading', 'Headings'], ['focus', 'Focus ring']];
  const OVR_KEYS = OVR.map((x) => x[0]);

  /* ---- the skin: data, never code ---- */
  const mk = (name, author, description, colours, type, shape) => ({
    format: 'tau-skin', version: 1, name, author, description,
    colours: Object.assign({ custom: true, appearance: 'dark', background: '#000000', panel: '#000000', accent: '#ffffff', secondary: '#ffffff', overrides: {} }, colours),
    type: Object.assign({ bodyFont: 'tau', headingFont: 'dune-rise', textScale: 1, headingTracking: 0.02, headingUppercase: false }, type),
    shape: Object.assign({ radius: 4, density: 'standard', shadow: 'standard' }, shape),
  });
  const standardSkin = (theme) => {
    const s = STD[theme === 'light' ? 'light' : 'dark'];
    return mk('Tau standard', 'Tau', "The editor's own look. Your Look and palette choices stay in charge.", { custom: false, appearance: theme === 'light' ? 'light' : 'dark', background: s.ground, panel: s.panel, accent: s.blue, secondary: s.rust }, {}, {});
  };
  const deepFreeze = (o) => { Object.keys(o).forEach((k) => { if (o[k] && typeof o[k] === 'object') deepFreeze(o[k]); }); return Object.freeze(o); };
  const PRESETS = deepFreeze([
    { id: 'dust-line', skin: mk('Dust Line', 'Tau', 'Warm charcoal with a sand-coloured accent. Close to the standard look, a little warmer.',
      { background: '#1d1a16', panel: '#28231d', accent: '#c9873f', secondary: '#d8bf8f' }, {}, {}) },
    { id: 'night-watch', skin: mk('Night Watch', 'Tau', 'Cool blue-black for long evenings, with small corners, tight rows and capitals in headings.',
      { background: '#0e1319', panel: '#161d26', accent: '#3f8fb4', secondary: '#b9c7d6' }, { headingTracking: 0.08, headingUppercase: true }, { radius: 2, density: 'compact' }) },
    { id: 'salt-flat', skin: mk('Salt Flat', 'Tau', 'Bright paper-white Dayside skin with larger text, round corners and roomy rows.',
      { appearance: 'light', background: '#ece7dc', panel: '#fbf9f4', accent: '#1f6b66', secondary: '#6b4f2a' }, { textScale: 1.1, headingFont: 'body' }, { radius: 8, density: 'roomy' }) },
    { id: 'basalt-quiet', skin: mk('Basalt Quiet', 'Tau', 'Neutral grey with a muted green accent. Square corners and no shadows.',
      { background: '#121314', panel: '#1a1c1d', accent: '#6f9474', secondary: '#b8b3a3' }, { headingFont: 'body' }, { radius: 0, shadow: 'flat' }) },
    { id: 'lantern-hall', skin: mk('Lantern Hall', 'Tau', 'Dark wood and amber lamplight. A serif body font, roomy rows and a deep shadow.',
      { background: '#1a120d', panel: '#261a12', accent: '#d9952f', secondary: '#e8cfa0' }, { bodyFont: 'serif', textScale: 1.05, headingTracking: 0.04 }, { radius: 6, density: 'roomy', shadow: 'deep' }) },
    { id: 'copper-ledger', skin: mk('Copper Ledger', 'Tau', 'Ledger paper with a copper accent and monospace text. Compact and square.',
      { appearance: 'light', background: '#e9e1d3', panel: '#f6f1e6', accent: '#a1491f', secondary: '#54402a' }, { bodyFont: 'mono', headingFont: 'body' }, { radius: 2, density: 'compact' }) },
  ]);
  const PRESET_IDS = PRESETS.map((p) => p.id);
  const builtinName = (n) => { const v = String(n).trim().toLowerCase(); return v === 'tau standard' || PRESETS.some((p) => p.skin.name.toLowerCase() === v); };

  /* ---- derive the tokens of a skin from its four colours, and check them ---- */
  function derive(skin) {
    const c = skin.colours;
    const light = c.appearance === 'light';
    const notes = [];
    const S = STD[light ? 'light' : 'dark'];
    const ground = c.background;
    const panel = c.panel;
    const raised = light ? mix(panel, '#000000', 0.08) : mix(panel, '#ffffff', 0.07);
    const sunken = light ? mix(panel, '#ffffff', 0.55) : mix(ground, '#000000', 0.35);
    const surfs = [ground, panel, raised, sunken];
    const dir = light ? '#000000' : '#ffffff';
    const ov = c.overrides || {};
    const text = ov.text || lift(light ? '#2a2118' : '#efe6d8', surfs, 7, dir).color;
    const dim = ov.dim || lift(mix(text, panel, 0.3), surfs, 5, dir).color;
    const hair = mix(panel, text, 0.16);
    const rule = ov.rule || lift(mix(panel, text, 0.45), surfs, 3.4, dir).color;
    const sp = lift(c.accent, surfs, 5, dir);
    const spice = sp.t ? sp.color : c.accent;
    if (sp.t) notes.push('Accent text moved ' + Math.round(sp.t * 100) + '% toward ' + (light ? 'black' : 'white') + ' so it reads on the panels.');
    const blue = c.accent;
    const onBlue = ratio('#ffffff', blue) >= ratio('#101010', blue) ? '#ffffff' : '#101010';
    const go = lift(c.secondary, surfs, 5, dir);
    const gold = ov.heading || go.color;
    if (!ov.heading && go.t) notes.push('Heading colour moved ' + Math.round(go.t * 100) + '% toward ' + (light ? 'black' : 'white') + ' so it reads on the panels.');
    const focus = ov.focus || spice;
    const st = (k) => lift(S[k], surfs, 5, dir).color;
    const ok = st('ok'); const warn = st('warn'); const bad = st('bad'); const sky = st('sky');
    const tokens = {
      '--c-ground': ground, '--c-panel': panel, '--c-raised': raised, '--c-sunken': sunken, '--c-scrim': rgba(ground, 0.78),
      '--c-rule': rule, '--c-hair': hair, '--c-bronze': rule, '--c-stitch': hair,
      '--c-text': text, '--c-dim': dim, '--c-spice': spice, '--c-on-spice': onBlue, '--c-blue': blue, '--c-on-blue': onBlue,
      '--c-rust': gold, '--c-gold': gold, '--c-sky': sky, '--c-glow': rgba(c.accent, 0.28), '--c-ok': ok, '--c-warn': warn, '--c-bad': bad, '--c-focus': focus,
      '--c-switch': blue, '--c-on-switch': onBlue, '--c-dust-1': ground, '--c-dust-2': panel, '--c-dust-3': raised, '--k-boost': '1', '--aura': rgb(c.accent).join(', '),
    };
    const round = (v) => Math.round(v * 100) / 100;
    const checks = [];
    const add = (id, label, value, need, pass) => checks.push({ id, label, value, need, pass });
    const fits = light ? (lum(ground) >= 0.3 && lum(panel) >= 0.3) : (lum(ground) <= 0.2 && lum(panel) <= 0.2);
    add('appearance', 'The colours are ' + (light ? 'light' : 'dark') + ', as the appearance says', null, null, fits);
    let v = minOn(text, surfs); add('text', 'Text on the page and every panel', round(v), 4.5, v >= 4.5);
    v = minOn(dim, surfs); add('dim', 'Quiet text', round(v), 4.5, v >= 4.5);
    v = minOn(rule, [ground, panel, raised]); add('rule', 'Borders of controls', round(v), 3, v >= 3);
    v = minOn(spice, surfs); add('accent', 'Accent used as text', round(v), 4.5, v >= 4.5);
    v = ratio(onBlue, blue); add('onblue', 'Label on an accent button', round(v), 4.5, v >= 4.5);
    v = minOn(gold, surfs); add('heading', 'Headings', round(v), 4.5, v >= 4.5);
    v = minOn(focus, [panel, raised]); add('focus', 'Focus ring', round(v), 3, v >= 3);
    v = Math.min(minOn(ok, surfs), minOn(warn, surfs), minOn(bad, surfs)); add('status', 'Status colours (OK, warning, error)', round(v), 4.5, v >= 4.5);
    return { tokens, checks, notes, ok: checks.every((k) => k.pass), colorScheme: light ? 'light' : 'dark' };
  }
  // what a preview shows when the skin has no colours of its own: the standard look's colours, so that a preview never inherits the skin on the page behind it
  const STD_TOK = {
    dark: { '--c-ground': '#1c1b1a', '--c-panel': '#282726', '--c-raised': '#343331', '--c-sunken': '#151313', '--c-scrim': 'rgba(20,16,15,.78)', '--c-rule': '#9a866f', '--c-hair': '#4a3d34', '--c-bronze': '#a98b63', '--c-stitch': '#6b5c4e', '--c-text': '#e8dcc8', '--c-dim': '#c9b79c', '--c-on-spice': '#0c1830', '--c-spice': '#7bb6ff', '--c-blue': '#2a5cab', '--c-on-blue': '#f8f2e6', '--c-rust': '#e8883f', '--c-gold': '#d9c3a0', '--c-sky': '#84b8c4', '--c-glow': 'rgba(80,140,230,.28)', '--c-ok': '#8ab872', '--c-warn': '#e8a85c', '--c-bad': '#f77c74', '--c-focus': '#8fc0ff', '--c-switch': '#2a5cab', '--c-on-switch': '#f8f2e6', '--c-dust-1': '#2b2926', '--c-dust-2': '#413e3a', '--c-dust-3': '#6e6256', '--k-boost': '1', '--aura': '120, 140, 210' },
    light: { '--c-ground': '#e8e0d0', '--c-panel': '#f5f2ea', '--c-raised': '#ded4c0', '--c-sunken': '#faf8f3', '--c-scrim': 'rgba(50,32,20,.5)', '--c-rule': '#7d6648', '--c-hair': '#b8a890', '--c-bronze': '#8b7355', '--c-stitch': '#b5a283', '--c-text': '#2c2416', '--c-dim': '#4a3f2e', '--c-on-spice': '#ffffff', '--c-spice': '#1a4590', '--c-blue': '#1a4590', '--c-on-blue': '#ffffff', '--c-rust': '#8f3a1c', '--c-gold': '#5e4a28', '--c-sky': '#1f5a6e', '--c-glow': 'rgba(31,78,153,.22)', '--c-ok': '#2f5e3c', '--c-warn': '#7e3e08', '--c-bad': '#9e2c1c', '--c-focus': '#143a78', '--c-switch': '#1a4590', '--c-on-switch': '#ffffff', '--c-dust-1': '#d4c8b0', '--c-dust-2': '#e3dac8', '--c-dust-3': '#f0eadc', '--k-boost': '1', '--aura': '120, 140, 210' },
  };
  // the type and shape tokens of a skin. On the page only what differs from the standard look is set (so the Look keeps its own radii and sizes); a preview (full) sets all of them
  function shapeTokens(skin, theme, full) {
    const s = skin.shape;
    const t = skin.type;
    const out = {};
    const th = theme === 'light' ? 'light' : 'dark';
    if (full || s.radius !== 4) {
      out['--r-1'] = Math.round(s.radius * 0.5) + 'px'; out['--r-2'] = Math.round(s.radius * 0.75) + 'px'; out['--r-3'] = s.radius + 'px'; out['--r-4'] = s.radius + 'px';
    }
    if (full || s.density !== 'standard') {
      const d = DENSITY[s.density];
      out['--hit'] = d[1] + 'px';
      Object.keys(BASE_S).forEach((k) => { out[k] = Math.round(BASE_S[k] * d[2]) + 'px'; });
    }
    if (full || t.textScale !== 1) Object.keys(BASE_T).forEach((k) => { out[k] = (Math.round(BASE_T[k] * t.textScale * 10) / 10) + 'px'; });
    if (full || s.shadow !== 'standard') {
      const sh = SHADOW[s.shadow];
      out['--e-2'] = sh[1] || STD_SHADOW[th][0]; out['--e-3'] = sh[2] || STD_SHADOW[th][1];
    }
    const bf = BODY_FONTS[t.bodyFont][1] || TAU_BODY;
    if (full || t.bodyFont !== 'tau') out['--t-body'] = bf;
    if (full || t.headingFont !== 'dune-rise') { out['--t-heading'] = t.headingFont === 'body' ? bf : TAU_HEAD; out['--t-display'] = t.headingFont === 'body' ? bf : TAU_DISPLAY; }
    if (full || t.headingTracking !== 0.02) out['--t-track-heading'] = t.headingTracking + 'em';
    return out;
  }
  const COLOUR_KEYS = Object.keys(STD_TOK.dark);
  const SHAPE_KEYS = Object.keys(shapeTokens(PRESETS[0].skin, 'dark', true));
  const ALLOWED = {};
  COLOUR_KEYS.concat(SHAPE_KEYS, ['color-scheme']).forEach((k) => { ALLOWED[k] = true; });
  Object.freeze(ALLOWED);
  const CAPS = 'data-skin-caps';
  const isStd = (s) => !s.colours.custom && s.type.bodyFont === 'tau' && s.type.headingFont === 'dune-rise' && s.type.textScale === 1 && s.type.headingTracking === 0.02 && !s.type.headingUppercase && s.shape.radius === 4 && s.shape.density === 'standard' && s.shape.shadow === 'standard';

  // Every property of a skin reaches an element through this one function: the name must be on the fixed list and the value must pass the last check (it is made from validated numbers, hex colours and fixed stacks).
  const put = (el, k, v) => { if (ALLOWED[k] === true && typeof v === 'string' && v.length < 200 && !VALUE_BAD.test(v)) el.style.setProperty(k, v); };
  // Set the tokens of a skin on one element. opts.theme is the appearance in use; opts.always is a preview (it sets everything and never inherits the skin on the page).
  // Returns whether the skin's own colours were set.
  function paint(el, skin, opts) {
    const theme = opts && opts.theme === 'light' ? 'light' : 'dark';
    const always = !!(opts && opts.always);
    Object.keys(ALLOWED).forEach((k) => el.style.removeProperty(k));
    el.removeAttribute(CAPS);
    if (!always && isStd(skin)) return false; // the standard look leaves the page clean
    const showColours = skin.colours.custom && (always || skin.colours.appearance === theme);
    let tok = null;
    if (showColours) { const d = derive(skin); tok = d.tokens; put(el, 'color-scheme', d.colorScheme); }
    else if (always) { tok = STD_TOK[theme]; put(el, 'color-scheme', theme); }
    if (tok) Object.keys(tok).forEach((k) => put(el, k, tok[k]));
    const sh = shapeTokens(skin, theme, always);
    Object.keys(sh).forEach((k) => put(el, k, sh[k]));
    if (skin.type.headingUppercase) el.setAttribute(CAPS, 'on');
    return showColours;
  }

  /* ---- reading a skin: known keys only, value ranges, size cap, no link or code ---- */
  const utf8 = (s) => {
    let n = 0;
    for (let i = 0; i < s.length; i++) {
      const c = s.charCodeAt(i);
      if (c < 0x80) n += 1; else if (c < 0x800) n += 2; else if (c >= 0xd800 && c <= 0xdbff) { n += 4; i += 1; } else n += 3;
    }
    return n;
  };
  const clip = (v, n) => { const s = String(v); return s.length > n ? s.slice(0, n) + '...' : s; };
  // the reader of a value that is already parsed (a file, the storage, the dialog): returns { ok, errors: [{ path, msg }], skin } and a skin only when there is no error
  function validateValue(o) {
    const errs = [];
    const add = (p, m) => { if (errs.length < MAX_ERRORS) errs.push({ path: clip(p, 60), msg: m }); else errs.dropped = (errs.dropped || 0) + 1; };
    const done = () => ({ ok: false, errors: errs, more: errs.dropped || 0, skin: null });
    if (!isObj(o)) { add('file', 'The top level must be one object, as exported by this studio.'); return done(); }
    const known = (obj, keys, path) => Object.keys(obj).forEach((k) => {
      if (keys.indexOf(k) >= 0) return;
      const at = path ? path + '.' + k : k;
      if (FORBIDDEN.indexOf(k) >= 0) add(at, 'This key is not allowed.');
      else if (!path && ['shell', 'navigation', 'widgets'].indexOf(k) >= 0) add(at, 'Not available yet: this part of a skin comes in a later slice.');
      else add(at, 'Unknown key. Allowed here: ' + keys.join(', ') + '.');
    });
    const text1 = (obj, key, path, min, max, label) => {
      const v = obj[key];
      if (typeof v !== 'string') { add(path, label + ' must be text.'); return ''; }
      if (v.length < min || v.length > max) add(path, label + ' must be ' + (min ? min + ' to ' : 'up to ') + max + ' characters (it is ' + v.length + ').');
      else if (!TEXT_OK.test(v) || TEXT_BAD.test(v)) add(path, label + ' may use letters, digits, spaces and . , \' & ( ) + - ! ? only. No link or code.');
      return v;
    };
    const oneOf = (obj, key, path, list) => { if (typeof obj[key] !== 'string' || list.indexOf(obj[key]) < 0) { add(path, 'Must be one of: ' + list.join(', ') + '.'); return list[0]; } return obj[key]; };
    const num = (obj, key, path, lo, hi, step) => {
      const v = obj[key];
      if (typeof v !== 'number' || !isFinite(v)) { add(path, 'Must be a number from ' + lo + ' to ' + hi + '.'); return lo; }
      if (v < lo || v > hi) add(path, v + ' is outside ' + lo + ' to ' + hi + '.');
      else if (step && Math.abs(v / step - Math.round(v / step)) > 1e-9) add(path, v + ' must be a multiple of ' + step + '.');
      return v;
    };
    const flag = (obj, key, path) => { if (typeof obj[key] !== 'boolean') { add(path, 'Must be true or false.'); return false; } return obj[key]; };
    const hex = (obj, key, path) => { const v = obj[key]; if (typeof v !== 'string' || !HEX.test(v)) { add(path, (typeof v === 'string' ? '"' + clip(v, 20) + '"' : 'This') + ' is not a colour. Use six hex digits, like #c68b4a.'); return '#000000'; } return v.toLowerCase(); };
    const need = (obj, keys, path) => keys.forEach((k) => { if (!own(obj, k)) add(path ? path + '.' + k : k, 'Missing.'); });
    known(o, ['format', 'version', 'name', 'author', 'description', 'colours', 'type', 'shape'], '');
    need(o, ['format', 'version', 'name', 'author', 'colours', 'type', 'shape'], '');
    if (own(o, 'format') && o.format !== 'tau-skin') add('format', 'Must be "tau-skin". This is not a skin file of this editor.');
    if (own(o, 'version') && o.version !== 1) add('version', 'This editor reads version 1 only.');
    const skin = mk('', '', '', {}, {}, {});
    if (own(o, 'name')) skin.name = text1(o, 'name', 'name', 1, 40, 'The name');
    if (own(o, 'author')) skin.author = text1(o, 'author', 'author', 0, 40, 'The author');
    skin.description = own(o, 'description') ? text1(o, 'description', 'description', 0, 160, 'The description') : '';
    const sec = (key, keys, fn) => {
      if (!own(o, key)) return;
      if (!isObj(o[key])) { add(key, 'Must be an object.'); return; }
      known(o[key], keys, key); need(o[key], keys.filter((k) => k !== 'overrides'), key); fn(o[key]);
    };
    sec('colours', ['custom', 'appearance', 'background', 'panel', 'accent', 'secondary', 'overrides'], (c) => {
      const k = skin.colours;
      if (own(c, 'custom')) k.custom = flag(c, 'custom', 'colours.custom');
      if (own(c, 'appearance')) k.appearance = oneOf(c, 'appearance', 'colours.appearance', ['dark', 'light']);
      ['background', 'panel', 'accent', 'secondary'].forEach((key) => { if (own(c, key)) k[key] = hex(c, key, 'colours.' + key); });
      k.overrides = {};
      if (own(c, 'overrides')) {
        if (!isObj(c.overrides)) add('colours.overrides', 'Must be an object.');
        else { known(c.overrides, OVR_KEYS, 'colours.overrides'); OVR_KEYS.forEach((key) => { if (own(c.overrides, key)) k.overrides[key] = hex(c.overrides, key, 'colours.overrides.' + key); }); }
      }
    });
    sec('type', ['bodyFont', 'headingFont', 'textScale', 'headingTracking', 'headingUppercase'], (t) => {
      const k = skin.type;
      if (own(t, 'bodyFont')) k.bodyFont = oneOf(t, 'bodyFont', 'type.bodyFont', Object.keys(BODY_FONTS));
      if (own(t, 'headingFont')) k.headingFont = oneOf(t, 'headingFont', 'type.headingFont', Object.keys(HEAD_FONTS));
      if (own(t, 'textScale')) k.textScale = num(t, 'textScale', 'type.textScale', 1, 1.25, 0.05);
      if (own(t, 'headingTracking')) k.headingTracking = num(t, 'headingTracking', 'type.headingTracking', 0, 0.2, 0.01);
      if (own(t, 'headingUppercase')) k.headingUppercase = flag(t, 'headingUppercase', 'type.headingUppercase');
    });
    sec('shape', ['radius', 'density', 'shadow'], (s) => {
      const k = skin.shape;
      if (own(s, 'radius')) k.radius = num(s, 'radius', 'shape.radius', 0, 12, 1);
      if (own(s, 'density')) k.density = oneOf(s, 'density', 'shape.density', Object.keys(DENSITY));
      if (own(s, 'shadow')) k.shadow = oneOf(s, 'shadow', 'shape.shadow', Object.keys(SHADOW));
    });
    if (!errs.length && skin.colours.custom) {
      derive(skin).checks.filter((k) => !k.pass).forEach((k) => add('colours', k.label + (k.value ? ': ' + k.value + ':1, needs ' + k.need + ':1.' : ': fails.') + ' The skin is not imported.'));
    }
    return errs.length ? done() : { ok: true, errors: [], more: 0, skin };
  }
  // the reader of a text: size first (before any parsing), then JSON.parse in a try, then the value reader
  function validate(text) {
    const errs = [];
    const fail = (m) => { errs.push({ path: 'file', msg: m }); return { ok: false, errors: errs, more: 0, skin: null }; };
    if (typeof text !== 'string' || !text.trim()) return fail('The box is empty. Paste a skin file first.');
    if (text.length > MAX_BYTES * 4) return fail('The text is far over the limit of ' + (MAX_BYTES / 1024) + ' KB.'); // nothing is measured or parsed past this
    const n = utf8(text);
    if (n > MAX_BYTES) return fail('The text is ' + (Math.round(n / 102.4) / 10) + ' KB; the limit is ' + (MAX_BYTES / 1024) + ' KB.');
    let o;
    try { o = JSON.parse(text); } catch (e) { return fail('This is not valid JSON.'); }
    return validateValue(o);
  }
  const exportText = (skin) => JSON.stringify({ format: 'tau-skin', version: 1, name: skin.name, author: skin.author, description: skin.description, colours: skin.colours, type: skin.type, shape: skin.shape }, null, 2);
  const same = (a, b) => exportText(a) === exportText(b);

  /* ---- storage (every call in a try: where storage is off, a skin lasts until the page is closed) ---- */
  const readKey = (key, cap) => {
    try { const v = root.localStorage.getItem(key); return typeof v === 'string' && v.length <= cap ? v : (v === null ? null : false); } catch (e) { return null; }
  };
  const writeKey = (key, value) => { try { root.localStorage.setItem(key, value); return true; } catch (e) { return false; } };
  const forget = (key) => { try { root.localStorage.removeItem(key); } catch (e) { /* storage is off */ } };
  const parse = (text) => { try { return JSON.parse(text); } catch (e) { return undefined; } };
  const idOk = (id) => id === null || (typeof id === 'string' && ID.test(id));
  // a stored record { id, skin } read through the reader; null when anything is wrong
  const record = (o) => {
    if (!isObj(o) || Object.keys(o).some((k) => k !== 'id' && k !== 'skin') || !own(o, 'skin')) return null;
    const id = own(o, 'id') ? o.id : null;
    if (!idOk(id)) return null;
    const r = validateValue(o.skin);
    return r.ok ? { id, skin: r.skin } : null;
  };

  const theme = () => {
    const L = root.TauLook;
    if (L && typeof L.theme === 'function') { try { return L.theme() === 'light' ? 'light' : 'dark'; } catch (e) { /* fall through */ } }
    try { return root.matchMedia && root.matchMedia('(prefers-color-scheme: light)').matches ? 'light' : 'dark'; } catch (e) { return 'dark'; }
  };
  let current = { id: 'std', skin: standardSkin('dark') };
  let shows = false;
  const announce = () => {
    try { doc.dispatchEvent(new root.CustomEvent('tauskin', { detail: { id: current.id, name: current.skin.name, custom: current.skin.colours.custom, shows } })); } catch (e) { /* no listener can be told */ }
  };
  const repaint = () => { try { shows = paint(html, current.skin, { theme: theme() }); } catch (e) { shows = false; try { Object.keys(ALLOWED).forEach((k) => html.style.removeProperty(k)); html.removeAttribute(CAPS); } catch (e2) { /* nothing more to undo */ } } };
  // the id a skin may carry: 'std' only for the standard look, a preset id only for that preset's own skin, a saved id as it is; anything else is not a profile (null)
  const normId = (skin, id) => {
    if (typeof id !== 'string' || !ID.test(id)) return null;
    if (id === 'std') return isStd(skin) ? 'std' : null;
    const p = PRESETS.find((x) => x.id === id);
    if (p) return same(p.skin, skin) ? id : null;
    return SAVED_ID.test(id) ? id : null;
  };
  // the skin kept in the browser, or the standard look when there is none or it cannot be read (the key is then removed)
  const load = () => {
    const raw = readKey(KEYS.active, MAX_BYTES + 512);
    if (raw === null) return { id: 'std', skin: standardSkin(theme()) };
    const o = raw ? parse(raw) : undefined;
    const rec = o === undefined ? null : record(o);
    if (!rec || isStd(rec.skin)) { forget(KEYS.active); return { id: 'std', skin: standardSkin(theme()) }; }
    return { id: normId(rec.skin, rec.id), skin: rec.skin };
  };
  const reload = () => { try { current = load(); } catch (e) { current = { id: 'std', skin: standardSkin(theme()) }; } repaint(); };
  reload();

  // what is on the page now: { id, skin } (a copy); id is 'std', a preset id, a saved id or null (a changed skin that is not saved)
  const active = () => ({ id: current.id, skin: clone(current.skin) });
  // put a skin on the page and keep it; the skin goes through the reader first. Returns { ok, errors, stored }
  function setActive(skin, id) {
    const r = validateValue(skin);
    if (!r.ok) return { ok: false, errors: r.errors, stored: false };
    const rid = normId(r.skin, id);
    let stored = true;
    if (isStd(r.skin)) { current = { id: 'std', skin: standardSkin(theme()) }; forget(KEYS.active); } else {
      current = { id: rid, skin: r.skin };
      stored = writeKey(KEYS.active, JSON.stringify({ id: rid, skin: r.skin }));
    }
    repaint(); announce();
    return { ok: true, errors: [], stored };
  }
  // back to the standard look; the saved profiles are kept
  function reset() { current = { id: 'std', skin: standardSkin(theme()) }; forget(KEYS.active); repaint(); announce(); }
  // the id of the skin on the page when its profile has been deleted: the skin stays, it is no longer a saved profile
  function detach() { if (current.id !== 'std') { current = { id: null, skin: current.skin }; if (!isStd(current.skin)) writeKey(KEYS.active, JSON.stringify({ id: null, skin: current.skin })); } }

  // the saved profiles: [{ id, skin }], at most 12; an entry that does not pass the reader, repeats an id or a name, or uses a built-in name is dropped; the rest is kept
  function loadProfiles() {
    const raw = readKey(KEYS.list, MAX_LIST_BYTES);
    if (!raw) { if (raw === false) forget(KEYS.list); return []; }
    const o = parse(raw);
    if (!isObj(o) || o.v !== 1 || !Array.isArray(o.profiles)) { forget(KEYS.list); return []; }
    const out = [];
    const ids = {};
    const names = {};
    o.profiles.slice(0, MAX_PROFILES * 2).forEach((e) => {
      if (out.length >= MAX_PROFILES) return;
      const rec = record(e);
      if (!rec || typeof rec.id !== 'string' || !SAVED_ID.test(rec.id) || own(ids, rec.id)) return;
      const nm = rec.skin.name.trim().toLowerCase();
      if (!nm || builtinName(nm) || own(names, nm)) return;
      ids[rec.id] = true; names[nm] = true;
      out.push(rec);
    });
    return out;
  }
  // keep the list; returns { ok, error } (ok is false and error says why when the list is not valid, or { ok: false, blocked: true } when the browser will not store it)
  function saveProfiles(list) {
    if (!Array.isArray(list) || list.length > MAX_PROFILES) return { ok: false, error: 'At most ' + MAX_PROFILES + ' profiles can be kept.' };
    const ids = {};
    const names = {};
    const clean = [];
    for (let i = 0; i < list.length; i++) {
      const rec = record(list[i]);
      if (!rec || typeof rec.id !== 'string' || !SAVED_ID.test(rec.id) || own(ids, rec.id)) return { ok: false, error: 'A profile in the list is not valid.' };
      const nm = rec.skin.name.trim().toLowerCase();
      if (!nm || builtinName(nm) || own(names, nm)) return { ok: false, error: 'The name of "' + clip(rec.skin.name, 40) + '" is empty, a built-in name or used twice.' };
      ids[rec.id] = true; names[nm] = true;
      clean.push(rec);
    }
    const text = JSON.stringify({ v: 1, profiles: clean });
    if (text.length > MAX_LIST_BYTES) return { ok: false, error: 'The list is too large to keep.' };
    if (!clean.length) { forget(KEYS.list); return { ok: true }; }
    return writeKey(KEYS.list, text) ? { ok: true } : { ok: false, blocked: true, error: 'This browser does not allow the list to be kept.' };
  }
  const nextId = (list) => { let n = 1; const used = {}; list.forEach((r) => { used[r.id] = true; }); while (used['p' + n]) n += 1; return 'p' + n; };

  // another window of the editor changed a key, or the theme changed (a skin's colours show in their own appearance only)
  root.addEventListener('storage', (e) => {
    if (e.key !== null && e.key !== KEYS.active) return;
    reload(); announce();
  });
  doc.addEventListener('taulook', () => { repaint(); announce(); });

  root.TauSkin = Object.freeze({
    KEYS, MAX_BYTES, MAX_PROFILES, MAX_LIST_BYTES, PRESETS, PRESET_IDS, OVR, BODY_FONTS, HEAD_FONTS, DENSITY, SHADOW, ALLOWED, COLOUR_KEYS, SHAPE_KEYS,
    validate, validateValue, exportText, same, derive, shapeTokens, paint, isStd, builtinName, standard: standardSkin, ratio, clone, theme,
    active, setActive, reset, detach, loadProfiles, saveProfiles, nextId, shows: () => shows,
  });
})(window);
