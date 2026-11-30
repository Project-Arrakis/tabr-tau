// The hub maps (#1314): every marker type of Arrakeen (25 in the save) and Harko Village (24) has a picture except the game's placeholder NoIcon (which has no texture and is hidden by default),
// and the rows use the names the game gives them (its marker table, DT_Base_FullscreenMapMarkers), with the raw type in the tooltip.
import test, { afterEach } from 'node:test';
import assert from 'node:assert/strict';
import { boot, closeAll } from './boot.mjs';

afterEach(closeAll);

const ARRAKEEN = { key: 'Arrakeen', label: 'Arrakeen', image: '/maps/arrakeen.png', width: 4096, height: 2342, minX: -27190, maxX: 17043.26, minY: -12790, maxY: 12501.58 };
const HARKO = { key: 'HarkoVillage', label: 'Harko Village', image: '/maps/harko-village.png', width: 4096, height: 4096, minX: -24900, maxX: 34800, minY: -22360, maxY: 37340 };
const MAPS = [{ key: 'Arrakeen', label: 'Arrakeen' }, { key: 'HarkoVillage', label: 'Harko Village' }];

// the types of the two hubs as a save holds them (NoIcon 15 and 17, the rest one to four each)
const ARRAKEEN_TYPES = { NoIcon: 15, LandsraadVendor: 4, BarkeepVendor: 2, WeaponsVendor: 1, VehicleVendor: 1, TheWarrens: 1, TaxiService: 1, SurvivalVendor: 1, StructureVendor: 1, SpiceVendor: 1, SalusanBull: 1,
  ResourceVendor: 1, ResidencyCourtyard: 1, LevelExit: 1, ImperialConsulate: 1, HouseRepresentativeWallach: 1, HouseRepresentativeVarota: 1, HouseRepresentativeMutelli: 1, DuncansDojo: 1, Discoverable: 1,
  CentralPlaza: 1, CHOAMExchange: 1, Bank: 1, AtreidesVendor: 1, ArrakeenRecustomization: 1 };
const HARKO_TYPES = { NoIcon: 17, LandsraadVendor: 4, LevelExit: 2, WeaponsVendor: 1, VehicleVendor: 1, TheBaronsEye: 1, TaxiService: 1, SurvivalVendor: 1, StructureVendor: 1, SpireKeep: 1, SpiceVendor: 1,
  ResourceVendor: 1, NewCourtWay: 1, NeoCarthagOutskirts: 1, ImperialConsulate: 1, HouseRepresentativeSpinette: 1, HouseRepresentativeAlexin: 1, HarkonnenVendor: 1, HarkoRecustomization: 1, Hannivars: 1,
  CHOAMExchange: 1, BeastsBend: 1, BarkeepVendor: 1, Bank: 1 };
const NAMES = { SurvivalVendor: 'Water Seller', SpiceVendor: 'Spice Merchant', ResourceVendor: 'Scrap Trader', WeaponsVendor: 'Weapons Merchant', StructureVendor: 'Base Vendor', Bank: 'Guild Bank', LevelExit: 'Exit',
  BarkeepVendor: 'Barkeep', SalusanBull: 'The Salusan Bull', Hannivars: "Hannivar's", DuncansDojo: "Duncan's Dojo", ResidencyCourtyard: 'Residency Approach', BeastsBend: "Beast's Bend", TheBaronsEye: "The Baron's Eye",
  NeoCarthagOutskirts: 'Neo-Carthag Outskirts', ArrakeenRecustomization: "Shaffat's Clinic", HarkoRecustomization: "Phrakk's Clinic", CHOAMExchange: 'CHOAM Exchange',
  TheWarrens: 'The Warrens', LandsraadVendor: 'Landsraad Vendor', AtreidesVendor: 'Atreides Vendor', HarkonnenVendor: 'Harkonnen Vendor', TaxiService: 'Taxi Service', Discoverable: 'Discoverable' };

async function rows(cfg, types) {
  const markers = [];
  for (const [t, n] of Object.entries(types)) for (let i = 0; i < n; i++) markers.push({ t, x: 100 * i, y: 50 * i, d: 1 });
  const ui = await boot({ get: { '/api/livemap': { config: cfg, maps: MAPS, character: null, vehicles: [], bases: [], storage: [], resourceFields: [], markers } } });
  ui.click('[data-tab="livemap"]'); await ui.settle();
  const out = {};
  for (const r of ui.doc.querySelectorAll('#main table tbody tr')) {
    const span = r.querySelector('span[title]');
    const ic = r.querySelector('.lm-ic');
    out[span.title] = { name: span.textContent, icon: ic ? ic.className : '' };
  }
  return out;
}

for (const [cfg, types] of [[ARRAKEEN, ARRAKEEN_TYPES], [HARKO, HARKO_TYPES]]) {
  test(`${cfg.label}: every marker type but the placeholder has a picture, and the rows read as the game names them`, async () => {
    const r = await rows(cfg, types);
    assert.deepEqual(Object.keys(r).sort(), Object.keys(types).sort());
    for (const t of Object.keys(types)) {
      if (t === 'NoIcon') assert.equal(r[t].icon, '', 'the placeholder has no picture');
      else assert.match(r[t].icon, new RegExp('lm-i-[a-z0-9_]+'), `${t} has a picture`);
      if (NAMES[t]) assert.equal(r[t].name, NAMES[t], t);
    }
    assert.equal(Object.keys(types).length, cfg.key === 'Arrakeen' ? 25 : 24);
  });
}

test('the two clinics share one picture; the faction vendors have their own', async () => {
  const a = await rows(ARRAKEEN, ARRAKEEN_TYPES), h = await rows(HARKO, HARKO_TYPES);
  assert.equal(a.ArrakeenRecustomization.icon, h.HarkoRecustomization.icon);
  assert.notEqual(a.AtreidesVendor.icon, h.HarkonnenVendor.icon);
  assert.match(a.TaxiService.icon, /lm-i-taxiservice\b/, 'the taxi keeps the picture it had');
});
