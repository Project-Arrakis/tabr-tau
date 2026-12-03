// Copies the category icons of the Research, Crafting and Skills rails (issue #1388) from the Dune Docker console and writes the manifest section that lists each file with its source, size and hash.
//
//   node scripts/category-icons.mjs <console checkout> [<commit>] [--check]
//
// The console checkout is a local clone of https://github.com/Red-Blink/dune-awakening-selfhost-docker (MIT, copyright RedBlink); it is only read, with `git show <commit>:<path>` (default commit: origin/main), never changed.
// Output: internal/web/static/categories/<file>.png (committed, byte for byte what the console has) and the `categoryIcons` section of docs/design/landsraad-command-center/art-manifest.json.
//   --check   write nothing; exit 1 when a committed file or the manifest section differs from what this tool would make.
// The icons are Dune: Awakening game artwork that belongs to Funcom (docs/art-notice.md), not covered by the console's MIT licence or this repository's.
import fs from 'node:fs';
import path from 'node:path';
import crypto from 'node:crypto';
import { execFileSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';

const repo = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const args = process.argv.slice(2);
const check = args.includes('--check');
const [consoleDir, rev = 'origin/main'] = args.filter((a) => !a.startsWith('--'));
if (!consoleDir) { console.error('usage: node scripts/category-icons.mjs <console checkout> [<commit>] [--check]'); process.exit(2); }
const SRC = 'console/web/public/assets/dune/';
const OUT = path.join(repo, 'internal', 'web', 'static', 'categories');
const MANIFEST = path.join(repo, 'docs', 'design', 'landsraad-command-center', 'art-manifest.json');
// the 14 categories the three rails use (the Journey icons codex, contract, story and tutorial are not used and not copied)
const KEYS = ['all_categories', 'essentials', 'water_discipline', 'combat', 'construction', 'exploration', 'vehicles', 'augmentations', 'uniques', 'trooper', 'swordmaster', 'bene_gesserit', 'mentat', 'planetologist'];
const git = (...a) => execFileSync('git', ['-C', consoleDir, ...a]);
const commit = git('rev-parse', rev).toString().trim();
const files = [];
for (const key of KEYS) {
  for (const selected of [false, true]) {
    const file = key === 'all_categories' ? (selected ? 'all_categories_selected.png' : 'all_categories_icon.png') : `${key}_icon${selected ? '_selected' : ''}.png`;
    const bytes = git('show', `${commit}:${SRC}${file}`);
    if (bytes.readUInt32BE(0) !== 0x89504e47) throw new Error(file + ' is not a PNG');
    files.push({ file, key, role: selected ? 'selected' : 'not selected', bytes: bytes.length, sha256: crypto.createHash('sha256').update(bytes).digest('hex'), width: bytes.readUInt32BE(16), height: bytes.readUInt32BE(20), source: SRC + file, data: bytes });
  }
}
const section = {
  note: 'Category icons of the Research, Crafting and Skills rails (#1388): the game\'s own category icons as the Dune Docker console draws them, copied unchanged from the console (MIT, copyright RedBlink; the console\'s NOTICE grants no rights to Funcom\'s IP). Dune: Awakening game artwork that belongs to Funcom, outside the repository licence (docs/art-notice.md). The tests compare this list with the embedded files byte for byte (internal/web/category_icons_test.go).',
  runtimeRoot: 'internal/web/static/categories/',
  sourceRepo: 'https://github.com/Red-Blink/dune-awakening-selfhost-docker',
  sourceCommit: commit,
  sourceLicence: 'MIT (copyright RedBlink); the console\'s NOTICE says the project grants no rights to Funcom, Legendary or DUNE intellectual property and asks that Funcom proprietary assets are not redistributed with it',
  format: 'PNG with alpha, 55 x 55, unchanged from the console; each category has a plain file and a selected file',
  files: files.map(({ data, ...f }) => f),
};
const manifestText = fs.readFileSync(MANIFEST, 'utf8');
const eol = manifestText.includes('\r\n') ? '\r\n' : '\n'; // the working copy keeps the file's own line ends
const manifest = JSON.parse(manifestText);
const want = JSON.stringify(section, null, 2);
const have = JSON.stringify(manifest.categoryIcons ?? null, null, 2);
let bad = want !== have;
for (const f of files) {
  const p = path.join(OUT, f.file);
  if (!fs.existsSync(p) || !fs.readFileSync(p).equals(f.data)) bad = true;
}
if (check) { console.log(bad ? 'differs' : 'same'); process.exit(bad ? 1 : 0); }
fs.mkdirSync(OUT, { recursive: true });
for (const f of files) fs.writeFileSync(path.join(OUT, f.file), f.data);
manifest.categoryIcons = section;
fs.writeFileSync(MANIFEST, (JSON.stringify(manifest, null, 2) + '\n').replace(/\n/g, eol));
console.log(`${files.length} files, ${files.reduce((n, f) => n + f.bytes, 0)} bytes, commit ${commit}`);
