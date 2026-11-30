// Every vehicle on the Saved map used to be drawn with the Sandbike picture: the page looked for the class in each marker, and the server does not send it (#1318).
// The server now sends a short `kind` key per vehicle and the page picks the picture from it. jsdom has no canvas, so the test gives the page a recording canvas context and a
// recording Image, and reads which picture files the page asked for.
import test, { afterEach } from 'node:test';
import assert from 'node:assert/strict';
import { boot, closeAll } from './boot.mjs';

afterEach(closeAll);

const CFG = { key: 'HaggaBasin', label: 'Hagga Basin', image: '/maps/hagga-basin.png', width: 4096, height: 4096, minX: -456752, maxX: 354547, minY: -450630, maxY: 353821 };
const vehicle = (id, name, kind, x) => ({ id, name, kind, x, y: x });
const DATA = {
  config: CFG, maps: [{ key: 'HaggaBasin', label: 'Hagga Basin' }], character: null, bases: [], storage: [], resourceFields: [], markers: [],
  vehicles: [vehicle(1, 'Sandbike', 'sandbike', 0), vehicle(2, 'Light ornithopter', 'lightornithopter', 1000), vehicle(3, 'Buggy', 'buggy', 2000),
    vehicle(4, 'Sand crawler', 'sandcrawler', 3000), vehicle(5, 'Odd one', '', 4000), vehicle(6, 'Hostile', '__proto__', 5000)],
};

async function picturesAsked(data) {
  const asked = [];
  const ui = await boot({
    get: { '/api/livemap': data },
    pre: (w) => {
      const ctx = new Proxy({}, { get: (_, k) => (k === 'canvas' ? null : () => {}), set: () => true });
      w.HTMLCanvasElement.prototype.getContext = () => ctx;
      w.Image = class { constructor() { this.complete = false; this.naturalWidth = 0; } set src(v) { asked.push(String(v)); } };
    },
  });
  ui.click('[data-tab="livemap"]'); await ui.settle();
  return asked.map((s) => s.replace('/maps/icons/', ''));
}

test('each vehicle marker is drawn with the picture of its own kind, not the Sandbike for all', async () => {
  const files = await picturesAsked(DATA);
  for (const f of ['sandbikevehicle.webp', 'ornithoptervehicle.webp', 'buggyvehicle.webp', 'sandcrawlervehicle.webp']) assert.ok(files.includes(f), `asked for ${f}: ${files}`);
});

test('a vehicle of a kind the page does not know (or a hostile kind key) gets the Sandbike, and a lone ornithopter does not', async () => {
  const one = (kind) => ({ ...DATA, vehicles: [vehicle(1, 'X', kind, 0)] });
  assert.deepEqual((await picturesAsked(one('lightornithopter'))).filter((f) => /vehicle\.webp$/.test(f)), ['ornithoptervehicle.webp']);
  closeAll();
  assert.deepEqual((await picturesAsked(one(''))).filter((f) => /vehicle\.webp$/.test(f)), ['sandbikevehicle.webp']);
  closeAll();
  assert.deepEqual((await picturesAsked(one('__proto__'))).filter((f) => /vehicle\.webp$/.test(f)), ['sandbikevehicle.webp']);
});
