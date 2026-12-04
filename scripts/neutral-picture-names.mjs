#!/usr/bin/env node
// Neutral file names for the shipped item and row pictures (#1438, TAU-D02-201).
//
// The pictures in internal/web/static/item-pictures/ and internal/web/static/row-pictures/ are the game's own textures, scaled down. Nothing that ships may carry the game's
// internal texture identifiers (the T_ names), so a picture file is named by its content: the first 12 hex digits of the SHA-256 of its bytes, plus ".png". Two textures that
// came out as the same bytes share one file. The texture names live only in the manifests under docs/art/, which are not embedded:
//   docs/art/item-pictures-manifest.json, docs/art/row-pictures-manifest.json   (per item / per texture: the texture name and the file)
//   docs/art/item-row-picture-sources.json                                      (per file: the texture names it stands for)
//
// What this script does, from the two manifests and the picture folders (it is the regeneration step the exporter hands over to; the exporter itself is not in this repository):
//   1. renames every picture file the manifests name to its neutral name (git mv; a second texture with the same bytes is removed, its entries point at the shared file),
//   2. rewrites the `file` of every manifest entry and the summary counts (files, textures, bytes),
//   3. writes both map.json tables (item: ids -> index, textures -> index, dark list, generic list; row: textures list, dark list, keys -> index) with neutral names only (the dark list is the files whose entries say plate "dark": the pale pictures that sit on the dark plate of a row slot; the generic list is the files whose entries all say source "generic-fallback": the shared generic game textures a row names for an item with no icon of its own, which the Customizations list draws no slot for),
//   4. writes docs/art/item-row-picture-sources.json.
// Run it again after a refresh that adds files named <texture>.png: it is idempotent, and a run with nothing new changes nothing.
//
//   node scripts/neutral-picture-names.mjs          rewrite everything
//   node scripts/neutral-picture-names.mjs --check  change nothing; exit 1 if a file, map or manifest is not what a run would write
import fs from 'node:fs';
import path from 'node:path';
import crypto from 'node:crypto';
import { execFileSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const CHECK = process.argv.includes('--check');
const STEM = /^[0-9a-f]{12}$/;
const fullOf = (bytes) => crypto.createHash('sha256').update(bytes).digest('hex');
const cmp = (a, b) => (a < b ? -1 : a > b ? 1 : 0);

// JSON the way the manifests are written: one line per entry with ", " and ": " between the parts
function oneLine(v) {
  if (Array.isArray(v)) return '[' + v.map(oneLine).join(', ') + ']';
  if (v && typeof v === 'object') return '{' + Object.entries(v).map(([k, x]) => JSON.stringify(k) + ': ' + oneLine(x)).join(', ') + '}';
  return JSON.stringify(v);
}
function indent1(v) { return JSON.stringify(v, null, 1).replace(/\n/g, '\n '); }
// the item manifest: indent 1, and every entry of "items" on one line; the row manifest: plain indent 1
function manifestText(m, oneLineKey) {
  const parts = Object.entries(m).map(([k, v]) => {
    if (k === oneLineKey) return ' ' + JSON.stringify(k) + ': {\n' + Object.entries(v).map(([id, e]) => ' ' + JSON.stringify(id) + ': ' + oneLine(e)).join(',\n') + '\n }';
    return ' ' + JSON.stringify(k) + ': ' + indent1(v);
  });
  return '{\n' + parts.join(',\n') + '\n}\n';
}
const mapText = (m) => JSON.stringify(m) + '\n';

const writes = []; // { file, text, crlf }
const renames = []; // { dir, from, to } (to === null: remove the duplicate)
const problems = [];
const read = (p) => fs.readFileSync(p, 'utf8');
const lf = (s) => s.replace(/\r\n/g, '\n');

function plan(kind, dir) {
  const manifestPath = path.join(root, 'docs', 'art', kind + '-pictures-manifest.json');
  const rawManifest = read(manifestPath);
  const crlf = rawManifest.includes('\r\n');
  const m = JSON.parse(rawManifest);
  const folder = path.join(root, 'internal', 'web', 'static', dir);
  // every (texture, entry holding file) pair
  const holders = kind === 'item' ? Object.values(m.items).filter((e) => e.file) : Object.values(m.textures);
  const textureOf = kind === 'item' ? (e) => e.texture : null;
  const textureNames = kind === 'item' ? null : Object.keys(m.textures);
  const byOld = new Map(); // current file name -> neutral file name
  const sums = new Map(); // neutral file name -> bytes
  const fulls = new Map(); // neutral file name -> full sha256 (two pictures that share the 12 hex prefix must be the same picture)
  for (const old of [...new Set(holders.map((e) => e.file))].sort(cmp)) {
    const p = path.join(folder, old);
    if (!fs.existsSync(p)) { problems.push(dir + '/' + old + ' is named in the manifest but missing'); continue; }
    const bytes = fs.readFileSync(p);
    const full = fullOf(bytes);
    const name = full.slice(0, 12) + '.png';
    if (fulls.has(name) && fulls.get(name) !== full) problems.push(dir + '/' + name + ': two different pictures share the 12 hex digit prefix; widen the name before going on');
    const there = path.join(folder, name);
    if (!byOld.has(name) && name !== old && fs.existsSync(there) && fullOf(fs.readFileSync(there)) !== full) problems.push(dir + '/' + name + ': a different picture already has this name');
    byOld.set(old, name);
    fulls.set(name, full);
    sums.set(name, bytes.length);
  }
  const taken = new Set();
  for (const [old, name] of byOld) {
    if (old === name) { taken.add(name); continue; }
    renames.push({ dir, from: old, to: taken.has(name) || fs.existsSync(path.join(folder, name)) ? null : name });
    taken.add(name);
  }
  for (const e of holders) {
    const name = byOld.get(e.file);
    if (!name) continue;
    if (e.file_sha256 && !name.startsWith(e.file_sha256.slice(0, 12))) problems.push(dir + '/' + e.file + ': the bytes do not hash to the file_sha256 of the manifest');
    e.file = name;
  }
  const files = [...sums.keys()].sort(cmp);
  const bytes = files.reduce((n, f) => n + sums.get(f), 0);
  // summary: add "files" after "textures", and keep the counts true
  const textureCount = kind === 'item' ? new Set(holders.map(textureOf)).size : textureNames.length;
  const summary = {};
  for (const [k, v] of Object.entries(m.summary)) {
    summary[k] = k === 'textures' ? textureCount : k === 'bytes' ? bytes : v;
    if (k === 'textures') summary.files = files.length;
  }
  m.summary = summary;
  // sources: file -> texture names
  const sources = new Map();
  for (const e of holders) {
    const t = kind === 'item' ? e.texture : textureNames[holders.indexOf(e)];
    if (!sources.has(e.file)) sources.set(e.file, new Set());
    sources.get(e.file).add(t);
  }
  const idx = new Map(files.map((f, i) => [f, i]));
  let map;
  if (kind === 'item') {
    const ids = {};
    for (const id of Object.keys(m.items).sort(cmp)) if (m.items[id].file) ids[id] = idx.get(m.items[id].file);
    const textures = {};
    for (const f of files) textures[f.slice(0, -4)] = idx.get(f);
    const dark = [], generic = [];
    for (const f of files) {
      const mine = holders.filter((e) => e.file === f);
      if (mine.every((e) => e.source === 'generic-fallback')) generic.push(idx.get(f));
      const plates = new Set(mine.map((e) => e.plate));
      if (plates.size !== 1 || ![...plates].every((p) => p === 'dark' || p === 'light')) problems.push(dir + '/' + f + ': its manifest entries must all say plate dark or plate light, the same one');
      if (plates.has('dark')) dark.push(idx.get(f));
    }
    map = { ids, textures, dark, generic };
  } else {
    const dark = [];
    for (const f of files) {
      const plates = new Set([...sources.get(f)].map((t) => m.textures[t].plate));
      if (plates.size !== 1) problems.push(dir + '/' + f + ': textures with the same bytes sit on different plates');
      if (plates.has('dark')) dark.push(idx.get(f));
    }
    const keys = {};
    for (const k of Object.keys(m.keys).sort(cmp)) if (m.keys[k].texture != null) keys[k] = idx.get(m.textures[m.keys[k].texture].file);
    map = { textures: files.map((f) => f.slice(0, -4)), dark, keys };
  }
  writes.push({ file: manifestPath, text: manifestText(m, kind === 'item' ? 'items' : null), crlf });
  writes.push({ file: path.join(folder, 'map.json'), text: mapText(map), crlf: lf(read(path.join(folder, 'map.json'))) !== read(path.join(folder, 'map.json')) });
  return { crlf, sources: Object.fromEntries([...sources].sort((a, b) => cmp(a[0], b[0])).map(([f, s]) => [f, [...s].sort(cmp)])) };
}

const item = plan('item', 'item-pictures');
const row = plan('row', 'row-pictures');
const sourcesPath = path.join(root, 'docs', 'art', 'item-row-picture-sources.json');
const sourcesDoc = {
  note: 'Not shipped. The shipped item and row pictures (internal/web/static/item-pictures/, internal/web/static/row-pictures/) carry no game-internal names: a file is named by the first 12 hex digits of the SHA-256 of its bytes (#1438). This table says which game textures each file stands for; two textures whose scaled pictures are the same bytes share one file. The per-item and per-key facts are in item-pictures-manifest.json and row-pictures-manifest.json. scripts/neutral-picture-names.mjs writes the names, the two map.json tables and this file.',
  version: 1,
  rule: 'file = first 12 hex digits of sha256(file bytes) + ".png"',
  'item-pictures': item.sources,
  'row-pictures': row.sources,
};
const sourcesText = '{\n' + Object.entries(sourcesDoc).map(([k, v]) => ' ' + JSON.stringify(k) + ': ' + (v && typeof v === 'object' ? '{\n' + Object.entries(v).map(([f, t]) => '  ' + JSON.stringify(f) + ': ' + oneLine(t)).join(',\n') + '\n }' : JSON.stringify(v))).join(',\n') + '\n}\n';
writes.push({ file: sourcesPath, text: sourcesText, crlf: item.crlf });

// every check comes before the first write or rename, so a refusal leaves nothing half-written
if (problems.length) { for (const p of problems.slice(0, 20)) console.error(p); process.exit(1); }
let stale = renames.length;
for (const w of writes) {
  const text = w.crlf ? w.text.replace(/\n/g, '\r\n') : w.text;
  const now = fs.existsSync(w.file) ? read(w.file) : null;
  if (now !== text) { stale++; if (CHECK) console.error('not what a run writes: ' + path.relative(root, w.file)); }
  if (!CHECK && now !== text) fs.writeFileSync(w.file, text);
}
if (CHECK) {
  if (renames.length) console.error(renames.length + ' picture files are not named by their content');
  if (stale) process.exit(1);
  console.log('item and row pictures: names, maps and manifests are as a run would write them');
  process.exit(0);
}
for (const r of renames) {
  const from = path.join(root, 'internal', 'web', 'static', r.dir, r.from);
  const to = r.to && path.join(root, 'internal', 'web', 'static', r.dir, r.to);
  const rel = (p) => path.relative(root, p).split(path.sep).join('/');
  try { execFileSync('git', ['-C', root, r.to ? 'mv' : 'rm', ...(r.to ? [] : ['-q']), '--', rel(from), ...(r.to ? [rel(to)] : [])], { stdio: 'pipe' }); } catch {
    if (r.to) fs.renameSync(from, to); else fs.rmSync(from);
  }
}
console.log(renames.length + ' files renamed or removed; ' + writes.length + ' tables and manifests written');
