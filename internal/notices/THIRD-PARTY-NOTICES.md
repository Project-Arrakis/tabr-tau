# Third-party notices

tabr-tau is built with the Go modules below. Each keeps its own licence; the full text of each is reproduced here
because the licences require the notice to travel with binaries. `tabr-tau licenses` prints this file from inside the exe.
tabr-tau does not bundle the Microsoft Edge WebView2 runtime; Windows 11 and current Windows 10 include it, and its
updates and diagnostics are controlled by Windows, not by tabr-tau.

Modules in the Windows and Linux builds (from `go list -deps -test`; regenerate when dependencies change - the test in
`notices_test.go` fails when a module in `go.mod` has no section here):

---

## github.com/dustin/go-humanize v1.1.0

```text
Copyright (c) 2005-2008  Dustin Sallings <dustin@spy.net>

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in
all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.

<http://www.opensource.org/licenses/mit-license.php>
```

---

## github.com/google/uuid v1.6.0

```text
Copyright (c) 2009,2014 Google Inc. All rights reserved.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are
met:

   * Redistributions of source code must retain the above copyright
notice, this list of conditions and the following disclaimer.
   * Redistributions in binary form must reproduce the above
copyright notice, this list of conditions and the following disclaimer
in the documentation and/or other materials provided with the
distribution.
   * Neither the name of Google Inc. nor the names of its
contributors may be used to endorse or promote products derived from
this software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
```

---

## github.com/jchv/go-webview2 v0.0.0-20260205173254-56598839c808

```text
MIT License

Copyright (c) 2020 John Chadwick
Some portions Copyright (c) 2017 Serge Zaitsev

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```

---

## github.com/jchv/go-winloader v0.0.0-20250406163304-c1995be93bd1

```text
# ISC License

Copyright © 2021, John Chadwick <john@jchw.io>

Permission to use, copy, modify, and/or distribute this software for any purpose with or without fee is hereby granted, provided that the above copyright notice and this permission notice appear in all copies.

THE SOFTWARE IS PROVIDED "AS IS" AND THE AUTHOR DISCLAIMS ALL WARRANTIES WITH REGARD TO THIS SOFTWARE INCLUDING ALL IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS. IN NO EVENT SHALL THE AUTHOR BE LIABLE FOR ANY SPECIAL, DIRECT, INDIRECT, OR CONSEQUENTIAL DAMAGES OR ANY DAMAGES WHATSOEVER RESULTING FROM LOSS OF USE, DATA OR PROFITS, WHETHER IN AN ACTION OF CONTRACT, NEGLIGENCE OR OTHER TORTIOUS ACTION, ARISING OUT OF OR IN CONNECTION WITH THE USE OR PERFORMANCE OF THIS SOFTWARE.
```

---

## github.com/mattn/go-isatty v0.0.24

```text
Copyright (c) Yasuhiro MATSUMOTO <mattn.jp@gmail.com>

MIT License (Expat)

Permission is hereby granted, free of charge, to any person obtaining a copy of this software and associated documentation files (the "Software"), to deal in the Software without restriction, including without limitation the rights to use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies of the Software, and to permit persons to whom the Software is furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.
```

---

## github.com/ncruces/go-strftime v1.1.0

```text
MIT License

Copyright (c) 2022 Nuno Cruces

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```

---

## github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec

```text
Copyright (c) 2012 The Go Authors. All rights reserved.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are
met:

   * Redistributions of source code must retain the above copyright
notice, this list of conditions and the following disclaimer.
   * Redistributions in binary form must reproduce the above
copyright notice, this list of conditions and the following disclaimer
in the documentation and/or other materials provided with the
distribution.
   * Neither the name of Google Inc. nor the names of its
contributors may be used to endorse or promote products derived from
this software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
```

---

## golang.org/x/sys v0.49.0

```text
Copyright 2009 The Go Authors.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are
met:

   * Redistributions of source code must retain the above copyright
notice, this list of conditions and the following disclaimer.
   * Redistributions in binary form must reproduce the above
copyright notice, this list of conditions and the following disclaimer
in the documentation and/or other materials provided with the
distribution.
   * Neither the name of Google LLC nor the names of its
contributors may be used to endorse or promote products derived from
this software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
```

---

## modernc.org/libc v1.80.1

```text
Copyright (c) 2017 The Libc Authors. All rights reserved.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are
met:

   * Redistributions of source code must retain the above copyright
notice, this list of conditions and the following disclaimer.
   * Redistributions in binary form must reproduce the above
copyright notice, this list of conditions and the following disclaimer
in the documentation and/or other materials provided with the
distribution.
   * Neither the names of the authors nor the names of the
contributors may be used to endorse or promote products derived from
this software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
```

---

## modernc.org/mathutil v1.7.1

```text
Copyright (c) 2014 The mathutil Authors. All rights reserved.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are
met:

   * Redistributions of source code must retain the above copyright
notice, this list of conditions and the following disclaimer.
   * Redistributions in binary form must reproduce the above
copyright notice, this list of conditions and the following disclaimer
in the documentation and/or other materials provided with the
distribution.
   * Neither the names of the authors nor the names of the
contributors may be used to endorse or promote products derived from
this software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
```

---

## modernc.org/memory v1.12.1

```text
Copyright (c) 2017 The Memory Authors. All rights reserved.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are
met:

   * Redistributions of source code must retain the above copyright
notice, this list of conditions and the following disclaimer.
   * Redistributions in binary form must reproduce the above
copyright notice, this list of conditions and the following disclaimer
in the documentation and/or other materials provided with the
distribution.
   * Neither the names of the authors nor the names of the
contributors may be used to endorse or promote products derived from
this software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
```

---

## modernc.org/sqlite v1.63.0

```text
Copyright (c) 2017 The Sqlite Authors. All rights reserved.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are met:

1. Redistributions of source code must retain the above copyright notice, this
list of conditions and the following disclaimer.

2. Redistributions in binary form must reproduce the above copyright notice,
this list of conditions and the following disclaimer in the documentation
and/or other materials provided with the distribution.

3. Neither the name of the copyright holder nor the names of its contributors
may be used to endorse or promote products derived from this software without
specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS "AS IS" AND
ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE IMPLIED
WARRANTIES OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR PURPOSE ARE
DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT HOLDER OR CONTRIBUTORS BE LIABLE
FOR ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL
DAMAGES (INCLUDING, BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR
SERVICES; LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER
CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY,
OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
```

---

## Microsoft WebView2 loader (embedded in github.com/jchv/go-webview2, webviewloader/sdk)

```text
Copyright (C) Microsoft Corporation. All rights reserved.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are
met:

   * Redistributions of source code must retain the above copyright
notice, this list of conditions and the following disclaimer.
   * Redistributions in binary form must reproduce the above
copyright notice, this list of conditions and the following disclaimer
in the documentation and/or other materials provided with the
distribution.
   * The name of Microsoft Corporation, or the names of its contributors 
may not be used to endorse or promote products derived from this
software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
```

## Item catalog: dune-awakening-selfhost-docker (RedBlink)

`internal/catalog/items.json` holds the template id, in-game name, category, source, required DLC and resource group of each item, taken from
`runtime/data/admin-items.json` of https://github.com/Red-Blink/dune-awakening-selfhost-docker (first imported at commit
db5d7f40, synced on 2026-10-09 with git blob 1bde840c, which adds each item's source and required DLC, and refreshed on 2026-10-25 from commit 82548d72, git blob ecffc834, which adds the Steam id of
the required DLC and the group of a resource and the item `MTX_IxianTotem_Patent`, added in the project's release v1.4.52, and refreshed on 2026-10-29 from commit a9d50345 of that project (release v1.4.54), git blob 739ecaef, which adds the seven Halloween 2026 building sets `MTX_HalloweenEvent_*_Patent`, and refreshed on 2026-12-01 for game 1.6.0.0 from the operator's fork of that project, main at commit 3a6c8fc9, git blob 7fef31c8, which is the file of the project's release v1.4.71 (commit cc4fd0ed, git blob 394b71bc) with the fork's name updates from the installed game, and adds 456 items (453 in #1344, and in #1346 the three Building Sets whose ids hold a literal "&", from the same file), removes three and renames 127; 3,023 items in all in that file). The editor's copy was then corrected by hand against the game's own item tables (#1367, 2026-12-02), and these changes are the only entries of `internal/catalog/items.json` that were not copied from the console: 51 entries with a placeholder name or a retired id are out, the id `MTX_Neut_DesertMechanicSet_02_Patent` replaces the console's spelling, and the name of `PCContractLuvennesBody` is "Luvenne's body"; 2,972 items in all. The console project is MIT-licensed; its licence is reproduced here as it requires. The game's item names
themselves belong to their owners (Funcom); this project is unofficial and not affiliated with or endorsed by Funcom.

```text
MIT License

Copyright (c) 2026 RedBlink

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```

## Augment compatibility data: dune-awakening-selfhost-docker (RedBlink)

`internal/augments/augment-compatibility.json` is a copy, unchanged, of `runtime/data/augment-compatibility.json` of
https://github.com/Red-Blink/dune-awakening-selfhost-docker (git blob 0c2bd7cf), MIT-licensed under the licence reproduced in the
item catalog section above. It lists which augments fit which kinds of items and each augment's effects per grade. The file's own
header says it was compiled from the augmentation database of method.gg (https://www.method.gg/dune-awakening/augmentations-database,
July 2026); that site and the game's names and effects belong to their owners, and this project is unofficial and not affiliated
with or endorsed by Funcom or method.gg. The matching rules in `internal/augments` follow the console's
`console/web/src/lib/augmentEligibility.ts`.

`internal/augments/equipment-slots.json` is the `equipmentSlots` map of `runtime/data/augment-compatibility.json` of the same repository at its commit 00548c36
("Support Blood and Ice equipment augment slots", git blob 2203a077), copied under the same MIT licence (copyright RedBlink), unchanged except that one entry is left out (`PowerPack_Unique_PoisRadMitigation_06`, which the game's own list of augmentable items excludes): the exact template ids of the unique shields,
power packs and Polar vehicle PSUs that take augments in game 1.6.0.0, each with its kind, its number of slots and the item tag its augments are matched against. The other parts of
that commit's file are not taken.

`internal/augments/augment-min-grade.json` is not from the console: it lists the lowest grade of the augments new in game 1.6.0.0 as the game's data assets give it, read from the installed game (the older augments are not in it).

The rules that use `equipment-slots.json` (an exact id match, one slot on a shield and a power pack, two on a PSU, and the keystones that open them) follow
`console/api/src/duneDb.js` and `console/web/src/lib/augmentEligibility.ts` of that commit.

`internal/augments/augment-fit-client.json` is not from the console: it is made by `tools/augmentfitgen` from offline dumps of the game's own tables and data
assets (the `ApplicableItems` tag query of each augment, its name and its stat roll count; game build 26983797, #1360), read from the installed game
read-only, and is merged over the console's file, which stays as it is. The game's names and data belong to their owners; this project is unofficial and not
affiliated with or endorsed by Funcom.

## Journey names and tags: dune-awakening-selfhost-docker (RedBlink)

`internal/journey/journey-tags.json` is a copy of `runtime/data/journey-tags.json` of
https://github.com/Red-Blink/dune-awakening-selfhost-docker (git blob 62bd7f08), MIT-licensed under the licence reproduced in the item
catalog section above, with entries added and none changed: the journeys and contracts of game 1.6.0.0 (two story journeys, the new nodes of two
others, the tags of Landsraad journey nodes and 25 contracts) were added by `tools/journeytagsgen` from offline dumps of the game's own assets (#1361);
`internal/journey/journey_1_6_0_test.go` takes those additions out again and compares the rest with the copy. It gives readable names for Journey story nodes and contracts, the order of sibling nodes, and the gameplay tags
that nodes and contracts set. The game's names belong to their owners; this project is unofficial and not affiliated with or endorsed by
Funcom. The naming, parent and ordering rules in `internal/journey` follow the console's `console/api/src/duneDb/presentation.js`.

## Skill modules: dune-awakening-selfhost-docker (RedBlink)

`internal/skills/admin-skill-modules.json` is a copy, unchanged, of `runtime/data/admin-skill-modules.json` of
https://github.com/Red-Blink/dune-awakening-selfhost-docker (git blob 555e587d), MIT-licensed under the licence reproduced in the item
catalog section above. It lists the skill modules with their school, number of ranks and the points each rank costs. The game's names
belong to their owners; this project is unofficial and not affiliated with or endorsed by Funcom. The rank rule in `internal/skills`
follows the console's `rankFromSkillPoints` (`console/api/src/duneDb.js`).

- `internal/skills/skill-trees.json` (added for #1418): for each of the five schools the three trees the game lists, in the game's order, and in each tree its skills in display order (the top skill first, then the order of the game's grid) with the type the game gives each skill (Ability, Passive, Technique, Spice effect) and the key of its picture; and the seven skills the game keeps outside every tree. It was made from the game's own tables (the training modules table `DT_TrainingModules`, the skill tree block names `DT_SkillTreeBlockNames`). The game's tables have no column that says which tree a skill belongs to, so the membership was derived from the prerequisite links of each tree's top skill; the names and counts agree with the Dune Docker console's skill cards. It holds skill ids, names of trees and picture keys only.

## Live Map: map pictures and coordinate conversion (dune-awakening-selfhost-docker, RedBlink)

The Live Map tab uses one map picture from the console (`internal/web/static/maps/hagga-basin.png`) and 98 marker pictures (`internal/web/static/maps/icons/`). Of these, 62 (the ones the console draws for the player, base, storage, vehicles, ores, wreckage, camps, trainers, House representatives and places) are copied from
`console/web/public/images/maps/` of https://github.com/Red-Blink/dune-awakening-selfhost-docker, and the per-map world to
picture coordinate bounds from that project's `LIVE_MAP_CONFIGS` and `liveMapGeometry.ts`. The code and numbers are MIT-licensed
(licence reproduced in the previous section). **The pictures are Dune: Awakening game art, which belongs to Funcom; they are not
covered by that licence and not licensed by this project.** They are included only as the console includes them, for the same
use (showing where things are on the map), and will be removed on request (open an issue on the repository). The owner decided on 2026-10-15 to keep them with this notice. This project is unofficial and not affiliated with or
endorsed by Funcom.

**The other 36 marker pictures are not from the console.** The 32 marker pictures of the two hubs (#1314: the vendors, services, districts, level exit, faction vendors and the House representatives of Arrakeen and Harko Village) and the 4 added by #1307 (`homebase.webp`, `explorationpointofinterest.webp`, `controlpointhousetseida.webp`, `hazard_radiation.webp`) are the game's own interface textures for those marker types, read from the installed game's files and drawn by this project on a round dark disc or badge with a coloured ring. They are Dune: Awakening game art, which belongs to Funcom; they are not covered by any licence in this file and not licensed by this project, are included only so the Saved map can show which kind of marker is which, and will be removed on request (open an issue on the repository). `docs/art-notice.md` names each file and `docs/design/landsraad-command-center/art-manifest.json` lists each with its source texture, size and hash (`hubMarkerIcons` and `markerIcons`).

**The two hub pictures are this project's own render.** `internal/web/static/maps/arrakeen.png` and `harko-village.png` (the Saved map's pictures of the hubs Arrakeen and Harko Village, #758) are not from the console and not from the gaming.tools companion app. Each is a top-down picture that this project rendered itself from Dune: Awakening game data (the 3D map meshes that the game itself uses for its in-game map of the hub, with their material tints and ambient-occlusion texture, read from the installed game's files), lit and shadowed from above, scaled down and reduced to a 256-colour palette. The buildings and scenery in them are Funcom's game artwork: they are not covered by any licence of this project, are used only to show where things and the House representatives stand in the two hubs, and will be removed on request (open an issue on the repository). This project is unofficial and not affiliated with or endorsed by Funcom. `docs/art-notice.md` and the art manifest give the same facts with the size and hash of each file.

**The twelve Deep Desert pictures are this project's own render.** `internal/web/static/maps/relief/` (the Saved map's picture of the Deep Desert, one per weekly layout 0 to 11, #1551) replaces the console's `deep-desert.png`, which is no longer in the repository. They are not from the console and not from the gaming.tools companion app. Each is a top-down terrain relief picture that this project rendered itself from Dune: Awakening game data (landscape and map data read from the installed game's files), in the game's own frame of the map, scaled down and stored as lossy WebP. The terrain and structures in them are Funcom's game artwork: they are not covered by any licence of this project, are used only to show where things are in the Deep Desert, and will be removed on request (open an issue on the repository). This project is unofficial and not affiliated with or endorsed by Funcom. `docs/art-notice.md` and `internal/ops/dd-relief.json` give the same facts with the size and hash of each file.

**The map picture of the far north is this project's own render.** `internal/web/static/maps/sink-basin.png` (the Saved map's picture of the map of the far north, #1489) is not from the console and not from the gaming.tools companion app. It is a top-down picture that this project rendered itself from Dune: Awakening game data (the map's heightmap tiles, terrain layer weights and the structure meshes of its sublevels, read from the installed game's files), scaled down and reduced to a 256-colour palette. The landscape and structures in it are Funcom's game artwork: it is not covered by any licence of this project, is used only to show where things are on that map, and will be removed on request (open an issue on the repository). This project is unofficial and not affiliated with or endorsed by Funcom. `docs/art-notice.md` and the art manifest give the same facts with the size and hash of the file.

The Landsraad tab shows a symbol for each of the 25 houses (`internal/web/static/houses/`, 64 px pictures taken from the game's own interface pictures of the houses). They are Dune: Awakening game art, which belongs to Funcom; they are not covered by any licence in this file and not licensed by this project. They are included only so the board can show which house is which, and will be removed on request (open an issue on the repository). This project is unofficial and not affiliated with or endorsed by Funcom.

The Water Discipline research cards show a picture each (`internal/web/static/research/`: 59 item pictures and a padlock, 128 px, #1359): the game's own grey item textures of the tab's entries and the game's padlock texture, read from the installed game's files. They are Dune: Awakening game art, which belongs to Funcom; they are not covered by any licence in this file and not licensed by this project. They are included only so the Water Discipline research cards can show which entry is which, and will be removed on request (open an issue on the repository). `docs/art-notice.md` describes them and the art manifest lists each file with its source texture. This project is unofficial and not affiliated with or endorsed by Funcom.

The Research and Crafting pages show a row of category icons (`internal/web/static/categories/`: 28 PNG files of 55 x 55 pixels, a plain and a selected picture for each of 14 categories, #1388; the ten school icons among them are no longer drawn by any page since the Skills tab got its own pictures, #1418). They are copied unchanged from `console/web/public/assets/dune/` of https://github.com/Red-Blink/dune-awakening-selfhost-docker (the Dune Docker console, commit `ca618636c97afe717a9c69a2317b6bb8b1e62af4`; MIT, copyright RedBlink, licence reproduced in the "Item catalog" section above). **The icons are Dune: Awakening game art, which belongs to Funcom. The console's own NOTICE says its project grants no rights to Funcom, Legendary or DUNE intellectual property and asks that Funcom's proprietary assets are not redistributed with it, so the MIT licence does not cover them; they are not covered by any licence in this file and not licensed by this project.** They are included only so the Research and Crafting pages can show which category is which, and will be removed on request (open an issue on the repository). `docs/art-notice.md` describes them and the art manifest lists each file with its source path, size and hash (`categoryIcons`). This project is unofficial and not affiliated with or endorsed by Funcom or RedBlink. The Water Discipline tab button of the Research page also shows the game's own cube glyph (`internal/web/static/category-glyphs/water-discipline-cube.png`, an 80 x 80 interface texture read from the installed game, #1416): Funcom's artwork, not covered by the licence of this repository, removed on request.

The Research and Crafting lists show one picture for each entry, left of its name (`internal/web/static/row-pictures/`: 742 pictures in 715 PNG files named by a content hash, the longest side 36 px, #1393). They are the game's own textures of its research nodes (the rendered picture of each), exported from the game's files and scaled down. **They are Dune: Awakening game art, which belongs to Funcom; they are not covered by any licence in this file and not licensed by this project.** No picture comes from a companion app or a third party. They are included only so the two lists can show which entry is which, and will be removed on request (open an issue on the repository). `docs/art-notice.md` describes them and `docs/art/row-pictures-manifest.json` lists each file with its source texture, size and hashes. This project is unofficial and not affiliated with or endorsed by Funcom.

The Give item browser, and the item rows of the inventories and of the Building sets and Customizations lists, show a picture for each item (`internal/web/static/item-pictures/`: one picture for each game texture an item of the catalog shows, 1,265 pictures in 1,238 PNG files named by a content hash, longest side at most 64 pixels, with `map.json`, #1389). They are made from the game's own item textures, exported from the game's paks and scaled down; they are not copied from the Dune Docker console's image files (https://github.com/Red-Blink/dune-awakening-selfhost-docker, MIT, copyright RedBlink, licence reproduced in the "Item catalog" section above). **The pictures are Dune: Awakening game art, which belongs to Funcom; they are not covered by any licence in this file and not licensed by this project.** The console's 112 generated swatch tiles (palette previews made from community wiki data, licensed CC BY-NC-SA 4.0) are not used: the items they belong to show the shared swatches game texture. The pictures are included only so the editor can show which item is which, and will be removed on request (open an issue on the repository). `docs/art-notice.md` describes them and `docs/art/item-pictures-manifest.json` lists each item with its texture, source and hashes. This project is unofficial and not affiliated with or endorsed by Funcom or RedBlink.

The Skills tab shows a picture for each skill and for each school (`internal/web/static/skill-pictures/`: 97 skill icons, 10 school pictures and `map.json`, #1418). They are the game's own skill icon textures, the navigation icons of its five schools and a square picture made from each school's trainer banner, exported from the game's paks (the icons and navigation icons unchanged, the banners cropped to their top square and scaled to 200 x 200 pixels). **They are Dune: Awakening game art, which belongs to Funcom; they are not covered by any licence in this file and not licensed by this project.** No picture comes from a companion app or a third party. They are included only so the Skills tab can show which skill and which school is which, and will be removed on request (open an issue on the repository). `docs/art-notice.md` describes them and `docs/art/skill-pictures-manifest.json` lists each file with its source texture, size and hashes. This project is unofficial and not affiliated with or endorsed by Funcom.

## Other data and rules taken from the console and from game-data sites

Besides the files named above, some tables and rules in `internal/ops`, `internal/skills`, `internal/journey` and `internal/augments`
follow the Dune Docker console (MIT, RedBlink; licence reproduced above): the XP table, the water-device capacities, the generator and
filter amounts, the building-set groups and the research unlock logic. The vehicle-module durability values were read from the item
pages of dune.gaming.tools and checked against every module of those templates in a real save; the augment compatibility data was
compiled in the console from method.gg. Those sites are not affiliated with this project; only numbers and names of game items are
used, no text or images. This project is unofficial and not affiliated with or endorsed by Funcom.

## Stack sizes and cosmetic unlock ids: taken from the game's own item tables

Three files under `internal/catalog/` hold data that comes from the game's own item tables, not from the Dune Docker console:

- `internal/catalog/stacks.json` (added in #240, 2026-10-22): for 254 item template ids (made again 2026-12-01, #1334), the most of that item one inventory slot holds (the base item rows'
  `StackAndDurability.MaxStackSize`). Only the items that stack are listed. It holds template ids and whole numbers.
- `internal/catalog/volumes.json` (added in #357, 2026-10-24): for 4,727 item template ids (made again 2026-12-01, #1334), the volume of one unit (the base item rows' `StaticData.ItemSize`); 1,971 are above 0.
  It holds template ids and numbers. 103 of the 106 values the Dune Docker console carries for its volume-tracked items are the same numbers.
- `internal/catalog/customization_unlocks.json` (added in #216, 2026-10-20): for 422 cosmetic item template ids (made again 2026-12-01, #1334), the customization ids that using the item
  unlocks (`DT_ItemTableCustomizations`, `CustomizationItemStats.UnlockableCustomizations`); 694 entries naming 684 distinct customization ids.
  It holds ids only.

A fourth file holds the specialization keystones of the game's own tracks (game 1.6.0.0, Steam build 26983797):

- `internal/catalog/keystones.json` (added for #1379): for each of the five specializations, the 47 keystones the game's track asset lists (`DA_<Line>Track`, `m_Keystones`: 235 in all): the keystone's id (`m_UniqueIdentifier`, the name the save's keystone list uses), the level the track lists it at (`m_Level`) and the name the game shows for it (the English `m_Name` of the keystone's GUI data asset, read through the keystone asset's `m_GUIData`). The names are the game's own short text (235 entries, 73 distinct names); no description, artwork or other text is copied. It was read from the installed client with an offline extraction tool, read-only. It is shown read-only on the Specializations view, which lists the keystones of the selected specialization, earned or not; which keystones a save holds is the save's own list, not this file. `tools/keystonesgen` makes it.

A fifth file holds cold stats of gear from the game's own tables (game 1.6.0.0, Steam build 26983797):

- `internal/catalog/cold.json` (added 2026-12-02): for 608 gear item template ids, the Cold Protection of one worn piece (`DT_ClothingColdnessItemTable`, `ClothingColdnessStats.ColdProtectionValue`) and, for 186 of them, the share of frostbite damage it takes off (`DT_ArmorItemTable`, `ArmorStats.ColdDamageMitigationArmor`). It holds template ids and numbers, no names, text, images or code of the game. It is shown read-only on the inventory list; `tools/coldstatsgen` makes it.

A sixth file lists the emote items whose ability the game removed (game 1.6.0.0, Steam build 26983797):

- `internal/catalog/emote_no_ability.json` (added 2026-12-02): the template ids of the emote items whose row in the game's emote table (`DT_ItemTableEmotes`, `EmoteStats.EmoteAbilityRef`) names an ability package that is not in the installed client's file list; one id today. It holds template ids only, no names, text, images or code of the game. It is shown read-only as a note in Give item; `tools/emoteabilitygen` makes it.

A seventh file holds vehicle data from the game's own vehicle tables (added in #401, 2026-10-27, game build 1.5.15.0):

- `kit/gamedata/vehicles/vehicles.json` (until #555 `internal/catalog/vehicles.json`): for the seven classes of vehicle that appear in saves, the class's actor path, its slots, the game's named templates (tier and the module id of each
  slot) and one row per module id of those classes (slot, kind, grade, durability of a new module, health, fuel capacity, cargo slots and volume): 398 modules. It holds identifiers and
  numbers, no names, text, images or code of the game. It is used to write a vehicle's rows into a save. `tools/vehiclegen` makes it from dumps of the tables;
  `kit/PROVENANCE.md` ("gamedata/vehicles/vehicles.json") lists the tables and the rules.

What can be said from this repository: the two files contain only the game's own identifiers and integers (no names, text, images or code
of the game); they are embedded in the executable and used to size stacks that Give creates and to unlock cosmetics in the character's
customization library; the code comments in `internal/catalog/catalog.go` and the pull requests that added them name the game's item
tables as the source. See `internal/catalog/PROVENANCE.md` for the same facts next to the files.

What the repository does not record, and this notice therefore does not state: for `stacks.json` and `customization_unlocks.json` the game build the tables were read from, the date they were
read, the tool or files used to read them, and for all three any licence or terms-of-service position on using them (`internal/catalog/PROVENANCE.md` has the build and date of `volumes.json`). This project is unofficial and not
affiliated with or endorsed by Funcom; the game, its item tables and its names belong to their owners, and the files are included only so the
editor can write values the game itself accepts. If you hold the rights and want either file changed or removed, open an issue on this
repository.

## Building costs: taken from the game's own building data tables

- `internal/catalog/buildcosts.json` (added in #1176, 2026-11-23, game build 26592269): for 752 building piece types and 527 placeable types, what one unit costs to place
  (item template ids and whole numbers), and the share of that cost a piece costs in the Deep Desert (50 percent). It is read from the game's building data tables
  (`DT_BuildingData_*`, `DT_PlaceableData_*`, `DT_BuildableGroupData_Building`, `DT_BuildableGroupData_Placeable`, `DT_BuildableMapRegion`), read-only. It holds identifiers
  and whole numbers only: no names, text, images or code of the game. It is embedded in the executable and used for one thing: to work out what Recycle base gives back for a
  base. `tools/buildcostsgen` makes it from JSON dumps of the tables; `internal/catalog/PROVENANCE.md` ("buildcosts.json") lists the tables, the rule, and which step of the
  extraction is repeatable from this repository and which is not.

This project is unofficial and not affiliated with or endorsed by Funcom; the game, its tables and its names belong to their owners, and the file is included only so the editor
can return what the game's own tables say a base cost. If you hold the rights and want the file changed or removed, open an issue on this repository.

## Crafting recipes: taken from the game's own recipe, item and research tree tables

- `internal/catalog/recipes.json` (added for #1480, #1481 and #1482; Steam build 27097626 per the Steam app manifest of the installed client, game version 1.6.0.1 per the patch notes and not read from the game's files): for each of the 1,543 recipes of the game's recipe table (`DT_ItemsCraftingRecipes`), the item ids it makes,
  the production types it can be made at, the gameplay tags of the first item it makes (`StaticData.ItemTags` of the item's row in the `DT_BaseItems_*` tables), the crafting categories of the game's personal crafting
  menu that item falls in (each category asset, `DA_Category_*`, carries a gameplay tag query that is evaluated on those tags), and whether a node of the game's research tree (`TechTreeNodeDataRecipe` assets: 1,069 nodes naming 1,068 recipes) unlocks the
  recipe. It holds ids, production type names and gameplay tag names only: no names, text, images or code of the game, and no ingredient or amount. It was read from the installed client with an offline extraction tool,
  read-only. It is embedded in the executable and used for three things on the Crafting page: the name of a recipe (the name of the item it makes, taken from the item catalog), its category, and which recipes the page
  lists by default. `tools/recipesgen` makes it from the dumps; `internal/catalog/PROVENANCE.md` ("recipes.json") says which tables and rules, and which step of the extraction is repeatable from this repository and which is not.

This project is unofficial and not affiliated with or endorsed by Funcom; the game, its tables and its names belong to their owners, and the file is included only so the editor can say what a recipe makes and which crafting
category the game puts it in. If you hold the rights and want the file changed or removed, open an issue on this repository.

## Research entries of the Water Discipline research tab: taken from the game's own tech-tree files

- `internal/ops/research_polar.go` (added in #1342, 2026-12-01, game build 26983797; the file name keeps the working name of that chapter): for 64 research keys of game 1.6.0.0 (the entries of the game's Water Discipline research tab and the member recipes of its groups), the category
  and product group of the entry and whether it is on the Research screen's Water Discipline tab. It is read from the game's content files (`Content/Dune/Systems/TechKnowledge/Data/TechTreeNodes`), read-only,
  with an offline extraction tool. It holds research keys (recipe, group and building identifiers, which the save itself stores) and category names: no text, images or code of the game.
  It is compiled into the executable and used for one thing: to list those entries in the Research tab of the editor under the category the game gives them.

This project is unofficial and not affiliated with or endorsed by Funcom; the game, its files and its names belong to their owners. If you hold the rights and want the table changed or
removed, open an issue on this repository.

## Place names, arrival points, taxi points, fillable items and the save's table layout: taken from the game's own data

Seven more groups of embedded files hold data that comes from the game itself and not from the Dune Docker console. They are embedded in the executable.

- `internal/ops/decree-names.json` (added in #608, 2026-11-15; five decrees added in #1362, 2026-12-01): for the 16 Landsraad decree ids of a save, the name the game shows for the decree and, for fifteen of them, its one-line effect. They are the game's own short text, read from the game's data table `DT_LandsraadDecrees` (the `Name` and `EffectText` columns, English) of game build 26983797 (the first ten rows were read from build 26592269), read-only; the plain `SpecialVendorActive` entry is the editor's own words, marked `derived`. It holds fifteen decree names and fifteen effect lines; the table's longer narrative texts and its artwork are not copied. The names were cross-checked against the community wiki's Landsraad page (CC BY-NC-SA 4.0); none of that page's text is used.

- `internal/ops/place-names.json` (added in #500, 2026-10-30): for 14 location keys, the name of the place the key stands for (a trading post or, for three keys, a Deep Desert taxi service point). The names are the game's own short text for places, read from the game's tables `DT_StaticLocationData` (which keys are trading posts) and `ST_Localization_Dialogue` (the names the ornithopter pilot's destination list shows); the three Deep Desert names are the editor's own words, marked `derived` in the file. It holds four place names of the game's text, location keys and a kind; nothing else of the game's text.
- `internal/ops/place-arrivals.json` (added in #515, 2026-10-30): for six places (four trading posts and the hubs Arrakeen and Harko Village), the point where a trip arrives, in game units. The numbers come from the game's own level data (the destination placement the pilot's trip uses). It holds numbers and place names only.
- `internal/ops/deep-desert-taxis.json` (added in #521, 2026-10-30): for the three Deep Desert taxi service points, the grid cell, the marker position and the standing position beside it, from the game's level `DeepDesert_1_Travel`. It holds location keys and numbers only.
- `kit/gamedata/fillables/item_table_fillables.json` (added in #551): the game's table of fillable items, `DT_ItemTableFillables`: 60 rows (58 until 2026-12-01, #1334) of an item template id, the most it holds, the amount a new item starts with, the liquid it takes and whether it is a container. It holds names (the game's own identifiers) and whole numbers; no artwork, no text, no save. It was read from the installed game's content files, read-only, on 2026-10-25 (game build 1.5.15.x) and again on 2026-12-01 (Steam build 26983797, game 1.6.0.0).
- `kit/schema/schema.sql` and `kit/schema/schema_map_names.sql` (the first extracted on 2026-09-30, the second on 2026-11-12; embedded since #563 and #588): the CREATE statements of the tables, indexes and trigger of the game's single-player save database, in the layout before and after the game's early-November 2026 update, taken with `select sql from sqlite_master` from real single-player saves. They are structure only: table, column and index names and types, no row and no value of any save (a test checks that there is no `INSERT`).
- `kit/schema/schema_1_6_0_0.sql` (extracted on 2026-12-01 from a copy of a real single-player save that game 1.6.0.0 had written; embedded since #1335): the same kind of statements for the layout of that game version, taken with `select sql from sqlite_master`. Structure only, like the two files above: table, column and index names and types, no row and no value of any save (a test checks that there is no `INSERT`).
- `internal/layoutroll/worldlayouts-line.txt` (added with the layout-roll command, #1141): the one line of the installed game's `DefaultGame.ini` that lists the data of every Deep Desert world layout and names the layout in use (`m_WorldLayoutsPerWorld`, ending in the `WorldLayoutIndexInSingleplayer` number), as measured in the game on 2026-10-27. It holds the game's own asset paths and settings names and whole numbers; no text, artwork or save. It is never written into the person's `Game.ini` (#1166): it is only counted, to say how many layouts the game lists when `Game.ini` has no such line; a line that is in `Game.ini` is only ever edited in its one number.

What can be said from this repository: `place-names.json` and `deep-desert-taxis.json` are made by this project's tools (`tools/placenamesgen`, `tools/deepdeserttaxisgen`; the item-table files of `internal/catalog` by `tools/itemtablesgen` since 2026-12-01) from JSON dumps of the game's tables and level, read from the installed game read-only; `place-arrivals.json` is a committed file that no tool writes; the fillables file is pinned by a test against its canonical form. Nothing in the game is changed by reading its data. `internal/catalog/PROVENANCE.md` and `kit/PROVENANCE.md` hold the same facts next to the files.

What the repository does not record, and this notice therefore does not state: the game build of the files under `internal/ops/` other than `decree-names.json` and of `worldlayouts-line.txt`, the tool and the files used to read the game's tables, and any licence or terms-of-service position on using the data. This project is unofficial and not affiliated with or endorsed by Funcom; the game, its tables, its names and its text belong to their owners, and the files are included only so the editor can show and write values the game itself accepts. If you hold the rights and want any of these files changed or removed, open an issue on this repository.

## Fixed places of the Landsraad house representatives: the reference map and public guides (location facts only)

`internal/ops/landsraad_fixed_places.go` (added in the change that fills the Landsraad board's Location column for every house) holds, for the 25 Landsraad houses, the map, the world position (game units) and, on the Hagga Basin, the area number of the place where the house's representative stands. The positions are the game's fixed map places as shown by the reference map (the interactive map of Dune: Awakening at https://dune.gaming.tools, read on 2026-11-15; the same site named above for the vehicle-module values). They were checked against the save: for the 18 houses whose representative has a map marker in the save checked, the position, the map and the area number agree to within 2 centimetres. Three houses are not in the reference map's list of representatives: Maros and Wayku (Deep Desert) and Tseida. For Maros and Wayku the position is the one in the reference map's Deep Desert data files, which is the same in every layout, and it falls in the grid cells the public guides give (B8 and A2; the editor says the cell, worked out from the position). Tseida's place is the position of The Anvil Tradepost (the save marks the same spot as a trading post), which the public guides name as where the representative stands (below).

Cross-checked, and used for the Tseida place only (the guides at Method and Game8 give it), against these public pages, read on 2026-11-15; only the location facts (which map, area or tile, and the tradepost) were taken, no text and no picture:

- https://www.method.gg/dune-awakening/all-landsraad-house-representative-locations-in-dune-awakening (Method; the page's footer says "Copyright © Method. All rights reserved." and it gives no licence for its content, so nothing but the facts is used).
- https://game8.co/games/Dune-Awakening/archives/528362 (Game8; its footer says the content is Game8's, that game content belongs to the game's provider, and that reuse of its content without permission is refused, so nothing but the fact that Tseida's representative is at The Anvil Tradepost is used).
- https://awakening.wiki (the pages of the houses Tseida, Wayku, Maros, Imota, Kenola, Lindaren and Novebruns; the wiki says its content is available under Creative Commons CC Attribution-NonCommercial-ShareAlike 4.0 unless otherwise noted; none of its text is copied, only the places).

The reference map's terms of use could not be read (the page refused the request on the day), so no licence for its data is stated here. The table is numbers and the names of places only. These sites are not affiliated with this project; this project is unofficial and not affiliated with or endorsed by Funcom. If you hold the rights and want the table changed or removed, open an issue on this repository.

## Default values of the single-player settings: dune-awakening-selfhost-docker (RedBlink)

`internal/config/defaults.go` lists, for the 45 keys of `[/Script/DuneSandbox.UserServerCustomSettings]` in `ServerCustomSettings.ini`, the default value, the allowed
range and the allowed words, copied from the settings tables of https://github.com/Red-Blink/dune-awakening-selfhost-docker
(`SERVER_CUSTOM_FIELDS`, `SERVER_CUSTOM_NUMERIC_BOUNDS` and `SERVER_CUSTOM_ENUM_VALUES` in `runtime/scripts/usersettings.py`, checked on 2026-10-24 against the
second list in `console/api/src/services/publicDirectory.js`, which agrees for all 45 keys). That project is MIT-licensed under the licence reproduced in the item
catalog section above. The Config tab uses the numbers to show each setting's default and to put a setting, or all of them, back to it. A key that is not in the table
has no default here and is never reset. The game's setting names and their meaning belong to their owners; this project is unofficial and not affiliated with or
endorsed by Funcom.

## Region names: dune-awakening-selfhost-docker (RedBlink)

`kit/gamedata/regions/hagga-regions.json` (moved from `internal/ops/hagga-regions.json` in #559; the kit module's own `kit/NOTICE` carries the same licence) is a copy, unchanged, of `runtime/data/hagga-regions.json` of
https://github.com/Red-Blink/dune-awakening-selfhost-docker (commit 82548d72, git blob 1d1299a2 (unchanged since ca3f4cd7)), MIT-licensed under the licence reproduced in the item
catalog section above. It gives the names of the 12 sub-regions of the Hagga Basin, keyed by the area number the game's map markers carry; the file's own
header says the console took them from the game's area definitions. The Saved map, the vehicle list and the base list use them to say which region a place
is near, by the area of the nearest map marker (the way the console labels its vehicles: `mapRegionNames` and `attachVehicleRegions` in
`console/api/src/duneDb.js`; the code here is written anew). The game's names belong to their owners; this project is unofficial and not affiliated with or
endorsed by Funcom.

## Base file: which tables a base moves with, and the form of a reference: dune-awakening-selfhost-docker (RedBlink)

`internal/basefile` lists the tables a picked-up base is made of (the base backup, its linked actors, the actors, entities, permission rows, inventories, items, buildings, pieces, placeables, totems and claim segments) and the form of a reference the game writes inside JSON (`!!act#12`, with `#0` as the null reference). Both follow what the Dune Docker console documents for its base backup export (`docs/console/base-backups.md` and `console/api/src/baseBackups.js` of https://github.com/Red-Blink/dune-awakening-selfhost-docker, MIT-licensed under the licence reproduced in the item catalog section above), checked against the rows of real single-player saves. No code or data file was copied: the file format (`tabr-tau-base`), the reader of the console's format (`internal/basefile/console.go`) and the code are written anew, the console's own `dune-base-backup` file (format name, entry kinds, the keys of each kind, the `!!act@N` reference form, the owner placeholder and the reference rules of `ENTRY_REFS`) is read since #493, from the behaviour those files and that code document and a real export. The game's table names belong to their owners; this project is unofficial and not affiliated with or endorsed by Funcom.

Since #534 the editor also writes that file (`internal/basefile/consolewrite.go`, `internal/ops/baseconsole.go`): for a base that is still standing from the behaviour the console documents for exporting a live base (`exportLiveBase` in `console/api/src/baseBackups.js` and `docs/console/base-backups.md`: which actors, the fresh building actors, the pieces the totem owns, no permission rows of the totem, the backup record built from the totem, the owner as a placeholder), and for a picked-up base in the same file shape. Nothing was copied; the code is written anew.

---

## Design module: the Dune Rise typeface (Fontswan) and the Fremen palette values (FedaykinDev)

The separate Go module `design/` of this repository (the shared look of the Tabr programs; since #570 the editor is built with it: the module's files are compiled into the editor and served to its page from the editor's own address as /design/..., the heading typeface as /design/fonts/DuneRise.ttf and its licence text beside it as /design/fonts/DuneRise-OFL.txt) carries two third-party works. Their notices are repeated here so that they travel with every program that adopts the module, and they are in `design/NOTICE` and next to the files.

**Dune Rise** (`design/assets/fonts/DuneRise.ttf`), used unmodified for headings: Copyright (c) 2021, Fontswan (https://fontswan.com), with Reserved Font Name Dune Rise. SIL Open Font License, Version 1.1, reproduced here in full (and in `design/assets/fonts/DuneRise-OFL.txt`). The font is not subset, converted or changed, and it is not sold by itself.

```text
Copyright (c) 2021, Fontswan(https://fontswan.com),
with Reserved Font Name Dune Rise.

This Font Software is licensed under the SIL Open Font License, Version 1.1.
This license is copied below, and is also available with a FAQ at:
http://scripts.sil.org/OFL


-----------------------------------------------------------
SIL OPEN FONT LICENSE Version 1.1 - 26 February 2007
-----------------------------------------------------------

PREAMBLE
The goals of the Open Font License (OFL) are to stimulate worldwide
development of collaborative font projects, to support the font creation
efforts of academic and linguistic communities, and to provide a free and
open framework in which fonts may be shared and improved in partnership
with others.

The OFL allows the licensed fonts to be used, studied, modified and
redistributed freely as long as they are not sold by themselves. The
fonts, including any derivative works, can be bundled, embedded, 
redistributed and/or sold with any software provided that any reserved
names are not used by derivative works. The fonts and derivatives,
however, cannot be released under any other type of license. The
requirement for fonts to remain under this license does not apply
to any document created using the fonts or their derivatives.

DEFINITIONS
"Font Software" refers to the set of files released by the Copyright
Holder(s) under this license and clearly marked as such. This may
include source files, build scripts and documentation.

"Reserved Font Name" refers to any names specified as such after the
copyright statement(s).

"Original Version" refers to the collection of Font Software components as
distributed by the Copyright Holder(s).

"Modified Version" refers to any derivative made by adding to, deleting,
or substituting -- in part or in whole -- any of the components of the
Original Version, by changing formats or by porting the Font Software to a
new environment.

"Author" refers to any designer, engineer, programmer, technical
writer or other person who contributed to the Font Software.

PERMISSION & CONDITIONS
Permission is hereby granted, free of charge, to any person obtaining
a copy of the Font Software, to use, study, copy, merge, embed, modify,
redistribute, and sell modified and unmodified copies of the Font
Software, subject to the following conditions:

1) Neither the Font Software nor any of its individual components,
in Original or Modified Versions, may be sold by itself.

2) Original or Modified Versions of the Font Software may be bundled,
redistributed and/or sold with any software, provided that each copy
contains the above copyright notice and this license. These can be
included either as stand-alone text files, human-readable headers or
in the appropriate machine-readable metadata fields within text or
binary files as long as those fields can be easily viewed by the user.

3) No Modified Version of the Font Software may use the Reserved Font
Name(s) unless explicit written permission is granted by the corresponding
Copyright Holder. This restriction only applies to the primary font name as
presented to the users.

4) The name(s) of the Copyright Holder(s) or the Author(s) of the Font
Software shall not be used to promote, endorse or advertise any
Modified Version, except to acknowledge the contribution(s) of the
Copyright Holder(s) and the Author(s) or with their explicit written
permission.

5) The Font Software, modified or unmodified, in part or in whole,
must be distributed entirely under this license, and must not be
distributed under any other license. The requirement for fonts to
remain under this license does not apply to any document created
using the Font Software.

TERMINATION
This license becomes null and void if any of the above conditions are
not met.

DISCLAIMER
THE FONT SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND,
EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO ANY WARRANTIES OF
MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT
OF COPYRIGHT, PATENT, TRADEMARK, OR OTHER RIGHT. IN NO EVENT SHALL THE
COPYRIGHT HOLDER BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY,
INCLUDING ANY GENERAL, SPECIAL, INDIRECT, INCIDENTAL, OR CONSEQUENTIAL
DAMAGES, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING
FROM, OUT OF THE USE OR INABILITY TO USE THE FONT SOFTWARE OR FROM
OTHER DEALINGS IN THE FONT SOFTWARE.
```

**Palette values** of the Fremen look (`design/assets/tokens-fremen.css`: the grounds and the Dayside colours follow the fan-made editor themes of `btriapitsyn/zed-fedaykin-themes`, MIT):

```text
MIT License

Copyright (c) 2025 FedaykinDev

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```

The names of the looks and of the game belong to their owners; this project is unofficial and not affiliated with or endorsed by Funcom.
