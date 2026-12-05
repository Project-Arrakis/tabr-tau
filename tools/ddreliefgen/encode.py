#!/usr/bin/env python3
"""Re-encode the twelve Deep Desert terrain relief renders for the Saved map (#1551). Hand-run, never by CI, like the other art tools.

    python tools/ddreliefgen/encode.py <folder with DeepDesert_L00.png .. DeepDesert_L11.png and their .json frames>

Each source is this project's own 4096 px render of the game's landscape data, with a small .json beside it that holds the frame the render was drawn in. This tool

  1. checks that every frame is the frame the editor draws (FRAME below, read from the game: the whole 24 x 24 tile square) and that no picture is turned,
  2. scales each picture to SIZE x SIZE with a Lanczos filter and writes it as lossy WebP at QUALITY (method 6),
  3. names each file by the first 12 hex digits of the SHA-256 of its bytes (the rule of the item pictures), and writes internal/web/static/maps/relief/<name>.webp,
  4. writes the manifest internal/ops/dd-relief.json that the editor reads: the frame, the size, and for each layout the file name, byte size, SHA-256 and the SHA-256 of its source.

Other files in the output folder that this tool wrote earlier are removed, so a re-run leaves exactly twelve pictures. Needs Pillow with WebP support. It lowers its own
priority on Windows so a game that is running is not disturbed.
"""
import hashlib
import json
import os
import sys

FRAME = {"minX": -1270000.0, "maxX": 1168400.0, "minY": -1270000.0, "maxY": 1168400.0}
SIZE = 3072
QUALITY = 85
LAYOUTS = range(12)
ROOT = os.path.normpath(os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", ".."))
OUT_DIR = os.path.join(ROOT, "internal", "web", "static", "maps", "relief")
MANIFEST = os.path.join(ROOT, "internal", "ops", "dd-relief.json")


def lower_priority():
    if os.name != "nt":
        return
    import ctypes

    ctypes.windll.kernel32.SetPriorityClass(ctypes.windll.kernel32.GetCurrentProcess(), 0x40)  # IDLE_PRIORITY_CLASS


def sha256(b):
    return hashlib.sha256(b).hexdigest()


def main(argv):
    if len(argv) != 2:
        sys.exit(__doc__)
    lower_priority()
    from PIL import Image

    Image.MAX_IMAGE_PIXELS = None
    src_dir = argv[1]
    os.makedirs(OUT_DIR, exist_ok=True)
    pictures = []
    for n in LAYOUTS:
        stem = os.path.join(src_dir, "DeepDesert_L%02d" % n)
        meta = json.load(open(stem + ".json", encoding="utf-8"))
        for k, v in FRAME.items():
            if float(meta[k]) != v:
                sys.exit("layout %d: frame %s is %r, the editor draws %r" % (n, k, meta[k], v))
        if meta.get("rotate", 0) != 0:
            sys.exit("layout %d: the picture is turned (%r); the editor draws unturned pictures" % (n, meta["rotate"]))
        if meta.get("layouts") != [n]:
            sys.exit("layout %d: the frame file says it holds layouts %r" % (n, meta.get("layouts")))
        raw = open(stem + ".png", "rb").read()
        im = Image.open(stem + ".png").convert("RGB")
        if im.size != (meta["px"], meta["px"]):
            sys.exit("layout %d: the picture is %r, its frame file says %d px" % (n, im.size, meta["px"]))
        tmp = os.path.join(OUT_DIR, "tmp-%02d.webp" % n)
        im.resize((SIZE, SIZE), Image.LANCZOS).save(tmp, "WEBP", quality=QUALITY, method=6)
        data = open(tmp, "rb").read()
        digest = sha256(data)
        name = digest[:12] + ".webp"
        os.replace(tmp, os.path.join(OUT_DIR, name))
        pictures.append({"layout": n, "file": name, "bytes": len(data), "sha256": digest, "source_sha256": sha256(raw)})
        print("layout %2d  %s  %9d bytes" % (n, name, len(data)))
    keep = {p["file"] for p in pictures}
    for f in os.listdir(OUT_DIR):
        if f not in keep:
            os.remove(os.path.join(OUT_DIR, f))
    manifest = {
        "version": 1,
        "note": "Deep Desert terrain relief pictures, one per weekly layout: this project's own renders of Dune: Awakening landscape data read from the installed game's files (see docs/art-notice.md). Made by tools/ddreliefgen/encode.py.",
        "frame": FRAME,
        "width": SIZE,
        "height": SIZE,
        "contentType": "image/webp",
        "folder": "/maps/relief/",
        "pictures": pictures,
    }
    with open(MANIFEST, "w", encoding="utf-8", newline="\n") as f:
        json.dump(manifest, f, indent=2)
        f.write("\n")
    print("total %d bytes" % sum(p["bytes"] for p in pictures))


if __name__ == "__main__":
    main(sys.argv)
