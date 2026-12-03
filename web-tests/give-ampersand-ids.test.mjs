// Give item with the three Building Sets whose template ids hold a literal "&" (#1346). The page never puts an id in a URL: the picker holds it as an attribute (escaped by html``),
// the request carries it in a JSON body, and the name with its own "&" is shown as text. Markup typed into the box is never an item and nothing is sent for it.
import test, { afterEach } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { boot, closeAll } from './boot.mjs';

afterEach(closeAll);

const here = path.dirname(fileURLToPath(import.meta.url));
const LETO = 'MTX_Leto_Chair_&_Desk_pack_Patent';
const RECEPTION = 'MTX_Reception_Light_&_Carpet_pack_Patent';
const WALL = 'MTX_Wall_Reliefs_&_Artwork_pack_Patent';
const CATALOG = [
  { id: LETO, name: "Duke Leto's Desk & Chair", category: 'buildings', source: 'BuildingSets' },
  { id: RECEPTION, name: 'Reception Hall Light & Carpet Pack', category: 'buildings', source: 'BuildingSets' },
  { id: WALL, name: 'Wall Reliefs & Artwork Pack', category: 'buildings', source: 'BuildingSets' },
  { id: 'IronBar', name: 'Iron Bar', category: 'resources' },
];
const INV = { items: [], inventories: [{ id: 1, inventory_type: 0, max_item_count: 5, max_item_volume: 1000 }], templates: [] };
const OK = { ok: true, requested: 1, given: 1, reason: '', limit: '', outcome: 'written' };
const posts = (ui, p) => ui.posted.filter((x) => x.path === p);
const boot_ = (post = {}) => boot({ get: { '/api/catalog/items': CATALOG, '/api/player/inventory': INV }, post });
async function openGive(ui) {
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="char:inventory"]'); await ui.settle();
}
const pick = (ui, text, qty = 1) => { ui.doc.querySelector('#gt').value = text; ui.doc.querySelector('#gq').value = String(qty); };

test('the picker holds each id exactly, and a name, an id or a label gives it', async () => {
  const ui = await boot_({ '/api/player/give': OK });
  await openGive(ui);
  const opts = [...ui.doc.querySelectorAll('#gt-dl option')];
  assert.deepEqual(opts.map((o) => o.getAttribute('label')).filter((l) => l.includes('&')).sort(), [LETO, RECEPTION, WALL].sort(), 'the id is the attribute as the game spells it, not an entity');
  assert.ok(opts.some((o) => o.value === "Duke Leto's Desk & Chair"), opts.map((o) => o.value).join(' | '));
  const given = async (text) => { pick(ui, text); ui.click('[data-act="give"]'); await ui.settle(); return posts(ui, '/api/player/give').pop().body.template_id; };
  assert.equal(await given("Duke Leto's Desk & Chair"), LETO);
  assert.equal(await given('reception hall light & carpet pack'), RECEPTION);
  assert.equal(await given(WALL), WALL, 'a typed id works');
  assert.equal(await given('Wall Reliefs & Artwork Pack'), WALL);
});

test('the request is a JSON body with the id as one string, and the queue and its result name the set with its own "&" as text', async () => {
  const ui = await boot_({ '/api/player/give-items': { ok: true, count: 3, requested: 3, given: 3, reason: '', limit: '', outcome: 'written' } });
  await openGive(ui);
  for (const t of ["Duke Leto's Desk & Chair", RECEPTION, 'Wall Reliefs & Artwork Pack']) { pick(ui, t); ui.click('[data-act="queueAdd"]'); await ui.settle(); }
  const tags = [...ui.doc.querySelectorAll('.ib-queue tbody tr')].map((r) => r.cells[1].textContent + ' x ' + r.cells[0].textContent.trim()); // the queue is a table since #1390
  assert.deepEqual(tags, ["1 x Duke Leto's Desk & Chair", '1 x Reception Hall Light & Carpet Pack', '1 x Wall Reliefs & Artwork Pack']);
  assert.ok(!ui.doc.querySelector('.ib-queue').innerHTML.includes('&amp;amp;'), 'a name is escaped once');
  ui.click('[data-act="queueGive"]'); await ui.settle();
  const sent = posts(ui, '/api/player/give-items');
  assert.equal(sent.length, 1);
  assert.deepEqual(sent[0].body.items.map((i) => i.template_id), [LETO, RECEPTION, WALL]);
  assert.equal(ui.fetchedUrls.filter((u) => u.includes('&_') || u.includes('Leto')).length, 0, 'an id is never put in a URL');
});

test('text with markup or an "&" that is not an item is refused by the page and nothing is sent', async () => {
  const ui = await boot_({ '/api/player/give': OK });
  await openGive(ui);
  for (const bad of ['A&B', 'MTX_Leto_Chair_&&_Desk_pack_Patent', 'MTX_Leto_Chair_&amp;_Desk_pack_Patent', '&', '<img src=x onerror=alert(1)>&', "Duke Leto's Desk &amp; Chair", LETO + '&']) {
    pick(ui, bad); ui.click('[data-act="give"]'); await ui.settle();
    assert.ok(ui.doc.querySelector('#toast').textContent.includes('is not an item'), `${bad}: ${ui.doc.querySelector('#toast').textContent}`);
    assert.ok(!ui.doc.querySelector('#toast').innerHTML.includes('<img'), 'the text is shown as text');
  }
  assert.equal(posts(ui, '/api/player/give').length, 0);
});

test('a refusal from the editor for an id with an "&" is shown as text', async () => {
  const hostile = 'invalid template id "<img src=x onerror=alert(1)>&": pick an item from the list';
  const ui = await boot_({ '/api/player/give': { __fail: hostile, __code: 'bad_argument', __status: 422 } });
  await openGive(ui);
  pick(ui, LETO); ui.click('[data-act="give"]'); await ui.settle();
  const toast = ui.doc.querySelector('#toast');
  assert.ok(toast.textContent.includes('pick an item from the list'), toast.textContent);
  assert.equal(toast.querySelector('img'), null, 'no element came out of the message');
});

test('the real catalog lists the three, each once, with its game name', async () => {
  const items = JSON.parse(fs.readFileSync(path.join(here, '..', 'internal', 'catalog', 'items.json'), 'utf8'));
  const amp = items.filter((i) => i.id.includes('&'));
  assert.deepEqual(amp.map((i) => [i.id, i.name]).sort(), CATALOG.slice(0, 3).map((i) => [i.id, i.name]).sort());
  const ui = await boot({ get: { '/api/catalog/items': items, '/api/player/inventory': INV } });
  await openGive(ui);
  const opts = [...ui.doc.querySelectorAll('#gt-dl option')].filter((o) => o.getAttribute('label').includes('&'));
  assert.equal(opts.length, 3);
  assert.deepEqual(opts.map((o) => o.value).sort(), amp.map((i) => i.name).sort());
});

test('Building Sets tab: the three rows show their id and name as text, the filter finds them by "&", and Give posts the exact id', async () => {
  const row = (o) => ({ group: 'Special & Promotional', groupId: '', learned: false, inInventory: false, inCatalog: true, ...o });
  const rows = [row({ id: LETO, name: CATALOG[0].name }), row({ id: RECEPTION, name: CATALOG[1].name, learned: true }), row({ id: WALL, name: CATALOG[2].name, inInventory: true }), row({ id: 'Plain_Patent', name: 'Plain Set' })];
  const ui = await boot({ get: { '/api/player/building-sets': { rows, newPieces: [] } }, post: { '/api/player/give-items': { ok: true, count: 1, itemIds: [5] } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:buildingsets"]'); await ui.settle();
  const cells = [...ui.doc.querySelectorAll('#ctout tbody tr')].map((tr) => [...tr.children].map((c) => c.textContent.trim()));
  assert.ok(cells.some((c) => c.includes(LETO) && c.some((x) => x.startsWith("Duke Leto's Desk & Chair"))), JSON.stringify(cells));
  assert.ok(!ui.doc.querySelector('#ctout').innerHTML.includes('&amp;amp;'), 'escaped once');
  ui.doc.querySelector('#ctq').value = 'Light & Carpet'; ui.click('[data-act="ctfilter"]'); await ui.settle();
  assert.equal(ui.doc.querySelectorAll('#ctout tbody tr').length, 1);
  ui.doc.querySelector('#ctq').value = '_&_Artwork'; ui.click('[data-act="ctfilter"]'); await ui.settle();
  assert.equal(ui.doc.querySelectorAll('#ctout tbody tr').length, 1, 'the id is searched with its "&"');
  ui.click('[data-act="ctGive"]'); await ui.settle();
  assert.deepEqual(posts(ui, '/api/player/give-items').map((p) => p.body), [{ items: [{ template_id: WALL, quantity: 1, quality: 0 }] }]);
});
