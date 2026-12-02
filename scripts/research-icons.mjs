// Makes the pictures of the Water Discipline research cards (issue #1359): the game's own grey item textures of the tab's 64 entries, scaled to 128 px and encoded as lossless WebP,
// and the game's padlock texture, scaled the same way, plus the manifest section that lists each file with its source, size and hash.
//
//   node scripts/research-icons.mjs <source folder> [--check]
//
// The source folder is the private extraction of the game's textures (never committed: Funcom's art, see docs/art-notice.md). It holds
//   water-discipline-map.tsv   one row per entry of the tab: key, name, icon_png (the grey "Icon" texture the game tints at run time), icon_asset (its path in the game's content)
//   png/<texture>.png          the 256 px textures named in the map
//   png-ui/T_UI_IconTechtreeLocked_D.png   the padlock
// Output: internal/web/static/research/<name>.webp (committed), the `researchIcons` section of docs/design/landsraad-command-center/art-manifest.json, and the table for app.js on standard output.
//   --check   write nothing; exit 1 when a committed file or the manifest section differs from what this tool makes (the encoder is the browser's own, so a different browser build can differ in the last bytes:
//             the tests compare the committed files with the manifest, not with a fresh encode).
// Needs Node 22 or later (the built-in WebSocket) and a Chromium-family browser (headless, no window is shown; its canvas is the scaler and the lossless WebP encoder, as for the Command Center art).
//   RESEARCH_ICONS_BROWSER  path of the browser program (default: the usual Edge or Chrome install places)
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import crypto from 'node:crypto';
import { spawn } from 'node:child_process';
import { fileURLToPath } from 'node:url';

const repo = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const args = process.argv.slice(2);
const check = args.includes('--check');
const srcDir = args.find((a) => !a.startsWith('--'));
if (!srcDir) { console.error('usage: node scripts/research-icons.mjs <source folder> [--check]'); process.exit(2); }
const OUT = path.join(repo, 'internal', 'web', 'static', 'research');
const MANIFEST = path.join(repo, 'docs', 'design', 'landsraad-command-center', 'art-manifest.json');
const SIZE = 128;
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

function findBrowser() {
  const c = [process.env.RESEARCH_ICONS_BROWSER,
    'C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe', 'C:/Program Files/Microsoft/Edge/Application/msedge.exe',
    'C:/Program Files/Google/Chrome/Application/chrome.exe', 'C:/Program Files (x86)/Google/Chrome/Application/chrome.exe',
    '/usr/bin/chromium', '/usr/bin/chromium-browser', '/usr/bin/google-chrome'];
  return c.find((p) => p && fs.existsSync(p));
}

async function launch(browser, profile) {
  fs.rmSync(profile, { recursive: true, force: true });
  fs.mkdirSync(profile, { recursive: true });
  const proc = spawn(browser, ['--headless=new', '--disable-gpu', '--no-first-run', '--no-default-browser-check', '--remote-debugging-port=0', '--user-data-dir=' + profile, 'about:blank'], { stdio: 'ignore', windowsHide: true });
  const f = path.join(profile, 'DevToolsActivePort');
  for (let i = 0; i < 150 && !fs.existsSync(f); i++) await sleep(100);
  if (!fs.existsSync(f)) { proc.kill(); throw new Error('the browser did not start'); }
  const [port] = fs.readFileSync(f, 'utf8').split('\n');
  const page = (await (await fetch(`http://127.0.0.1:${port}/json/list`)).json()).find((t) => t.type === 'page');
  const ws = new WebSocket(page.webSocketDebuggerUrl);
  await new Promise((r, j) => { ws.onopen = r; ws.onerror = j; });
  let id = 0; const pending = new Map();
  ws.onmessage = (m) => { const d = JSON.parse(m.data); if (d.id && pending.has(d.id)) { const { res, rej } = pending.get(d.id); pending.delete(d.id); d.error ? rej(new Error(JSON.stringify(d.error))) : res(d.result); } };
  const send = (method, params = {}) => new Promise((res, rej) => { const i = ++id; pending.set(i, { res, rej }); ws.send(JSON.stringify({ id: i, method, params })); });
  return { send, close: async () => { try { await send('Browser.close'); } catch (e) { /* closing */ } try { ws.close(); } catch (e) { /* closed */ } setTimeout(() => proc.kill(), 1500); } };
}

// the texture name without the game's prefix and suffix is the file name: T_UI_IconClothWaterS_WarmsuiMaleTop_D -> ClothWaterS_WarmsuiMaleTop
const stemOf = (png) => png.replace(/\.png$/, '').replace(/^T_UI_Icon/, '').replace(/_D$/, '');

const rows = fs.readFileSync(path.join(srcDir, 'water-discipline-map.tsv'), 'utf8').trim().split(/\r?\n/).map((l) => l.split('\t'));
const head = rows.shift();
const col = (n) => head.indexOf(n);
const byFile = new Map(); // file -> { texture, asset, keys[] }
for (const r of rows) {
  const png = r[col('icon_png')], asset = r[col('icon_asset')], key = r[col('key')];
  if (!/^T_UI_[A-Za-z0-9_]+_D\.png$/.test(png) || !/^\/Game\/[A-Za-z0-9_\/]+$/.test(asset) || !/^[A-Za-z0-9_]+$/.test(key)) throw new Error('unexpected map row: ' + r.join('|'));
  const f = stemOf(png) + '.webp';
  if (!byFile.has(f)) byFile.set(f, { png, texture: png.replace(/\.png$/, ''), asset, keys: [] });
  byFile.get(f).keys.push(key);
}
if (rows.length !== 64) throw new Error('the map has ' + rows.length + ' rows, not 64');
const jobs = [...byFile.entries()].map(([file, v]) => ({ file, src: path.join(srcDir, 'png', v.png), ...v }));
jobs.push({ file: 'padlock.webp', src: path.join(srcDir, 'png-ui', 'T_UI_IconTechtreeLocked_D.png'), png: 'T_UI_IconTechtreeLocked_D.png', texture: 'T_UI_IconTechtreeLocked_D', asset: '/Game/Dune/GUI/Textures/Icons/Gameplay/TechTree/SlotIcons/T_UI_IconTechtreeLocked_D', keys: [], padlock: true }); // the lock texture of the game's tech tree card (W_TechTreeItem, m_LockTexture)

// the encode runs in the browser: the 256 px PNG is drawn into a 128 px canvas (high-quality smoothing) and written as lossless WebP (quality 1)
const ENCODE = `(async (b64, size) => {
  const img = new Image(); img.src = 'data:image/png;base64,' + b64; await img.decode();
  const c = document.createElement('canvas'); c.width = size; c.height = size;
  const g = c.getContext('2d'); g.imageSmoothingEnabled = true; g.imageSmoothingQuality = 'high'; g.drawImage(img, 0, 0, size, size);
  const blob = await new Promise((r) => c.toBlob(r, 'image/webp', 1));
  const buf = new Uint8Array(await blob.arrayBuffer()); let s = ''; for (let i = 0; i < buf.length; i += 0x8000) s += String.fromCharCode.apply(null, buf.subarray(i, i + 0x8000));
  return { w: img.naturalWidth, h: img.naturalHeight, webp: btoa(s) };
})`;

// The browser writes a 456-byte ICCP chunk (its standard sRGB profile) into every file. An untagged image is sRGB, so the chunk is cut out: the ICC flag of the VP8X header is cleared,
// the chunk is dropped and the RIFF size is corrected; the pixel data (the VP8L chunk) is copied byte for byte.
function stripIccp(buf) {
  if (buf.toString('latin1', 0, 4) !== 'RIFF' || buf.toString('latin1', 8, 12) !== 'WEBP') throw new Error('not a WebP file');
  const parts = [buf.subarray(0, 12)];
  for (let i = 12; i < buf.length;) {
    const tag = buf.toString('latin1', i, i + 4), n = buf.readUInt32LE(i + 4), end = i + 8 + n + (n & 1);
    if (tag === 'ICCP') { i = end; continue; }
    const chunk = Buffer.from(buf.subarray(i, end));
    if (tag === 'VP8X') chunk[8] &= ~0x20;
    parts.push(chunk);
    i = end;
  }
  const out = Buffer.concat(parts);
  out.writeUInt32LE(out.length - 8, 4);
  return out;
}

const browser = findBrowser();
if (!browser) { console.error('no browser found; set RESEARCH_ICONS_BROWSER'); process.exit(2); }
const profile = path.join(os.tmpdir(), 'research-icons-profile');
const cdp = await launch(browser, profile);
const made = [];
try {
  for (const j of jobs) {
    const png = fs.readFileSync(j.src);
    if (png.readUInt32BE(0) !== 0x89504e47) throw new Error(j.src + ' is not a PNG');
    const r = await cdp.send('Runtime.evaluate', { expression: `${ENCODE}(${JSON.stringify(png.toString('base64'))}, ${SIZE})`, awaitPromise: true, returnByValue: true });
    if (r.exceptionDetails) throw new Error(j.file + ': ' + JSON.stringify(r.exceptionDetails).slice(0, 300));
    made.push({ ...j, srcW: r.result.value.w, srcH: r.result.value.h, bytes: stripIccp(Buffer.from(r.result.value.webp, 'base64')) });
  }
} finally { await cdp.close(); }

const section = {
  note: 'Pictures of the Water Discipline research cards (#1359): the game\'s own grey item textures of the tab\'s 64 entries (the "Icon" texture the game tints at run time; 59 files, some entries share one), and the game\'s padlock. Dune: Awakening game artwork that belongs to Funcom, outside the repository licence (docs/art-notice.md). The tests compare this list with the embedded files byte for byte (internal/web/research_icons_test.go).',
  runtimeRoot: 'internal/web/static/research/',
  format: 'lossless WebP with alpha, 128 x 128, each 256 x 256 item texture scaled down once with the browser canvas, and the 80 x 80 padlock texture scaled up to 128 x 128 (scripts/research-icons.mjs); the colour-profile chunk the browser adds (its standard sRGB profile, 456 bytes) is cut out of each file, which changes no pixel; the page tints them with a CSS filter and draws the padlock as a CSS mask in the warning colour',
  files: made.map((m) => ({
    file: m.file,
    ...(m.padlock ? { role: 'padlock (the corner badge on the dimmed picture of a card the game keeps locked; alone on a locked card with no picture)' } : { researchKeys: m.keys }),
    bytes: m.bytes.length,
    sha256: crypto.createHash('sha256').update(m.bytes).digest('hex'),
    width: SIZE,
    height: SIZE,
    gameTexture: m.texture,
    gameFolder: m.asset.replace(/^[/]Game[/]/, '').replace(/[/][^/]+$/, ''), // the folder in the game's content, as the other sections of the manifest name it (no /Game/ root, no file name)
    source: `the game's own interface texture ${m.texture} (${m.srcW} x ${m.srcH}, ${m.padlock ? 'white' : 'grey'} with alpha), read from the installed game's files and scaled to ${SIZE} x ${SIZE}, then encoded as lossless WebP`,
  })),
};
// the table of app.js: item key -> picture
const table = rows.map((r) => `${r[col('key')]}: '${stemOf(r[col('icon_png')])}'`);

const manifest = JSON.parse(fs.readFileSync(MANIFEST, 'utf8'));
const mtext = JSON.stringify({ ...manifest, researchIcons: section }, null, 2) + '\n';
if (check) {
  let bad = 0;
  for (const m of made) {
    const f = path.join(OUT, m.file);
    if (!fs.existsSync(f) || !fs.readFileSync(f).equals(m.bytes)) { console.error('differs: ' + m.file); bad++; }
  }
  if (fs.readFileSync(MANIFEST, 'utf8') !== mtext) { console.error('the manifest section differs'); bad++; }
  process.exit(bad ? 1 : 0);
}
fs.mkdirSync(OUT, { recursive: true });
for (const m of made) fs.writeFileSync(path.join(OUT, m.file), m.bytes);
fs.writeFileSync(MANIFEST, mtext);
console.log(`${made.length} files written to ${path.relative(repo, OUT)}; manifest section researchIcons written`);
console.log(table.join(',\n'));
