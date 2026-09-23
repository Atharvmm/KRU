#!/usr/bin/env python3
"""Crop KRU logo, knock out near-white background, write public assets."""
import struct
import zlib
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
SRC = ROOT / "meta" / "KRU logo.png"
OUT = ROOT / "Frontend" / "public"


def read_png(path: Path):
    data = path.read_bytes()
    assert data[:8] == b"\x89PNG\r\n\x1a\n"
    off = 8
    w = h = None
    idat = b""
    while off < len(data):
        ln = struct.unpack(">I", data[off : off + 4])[0]
        typ = data[off + 4 : off + 8]
        chunk = data[off + 8 : off + 8 + ln]
        off += 12 + ln
        if typ == b"IHDR":
            w, h = struct.unpack(">II", chunk[:8])
        elif typ == b"IDAT":
            idat += chunk
        elif typ == b"IEND":
            break
    raw = zlib.decompress(idat)
    bpp = 4
    stride = w * bpp
    rows = []
    prev = bytearray(stride)
    i = 0

    def paeth(a, b, c):
        p = a + b - c
        pa, pb, pc = abs(p - a), abs(p - b), abs(p - c)
        if pa <= pb and pa <= pc:
            return a
        if pb <= pc:
            return b
        return c

    for _ in range(h):
        ft = raw[i]
        i += 1
        row = bytearray(raw[i : i + stride])
        i += stride
        out = bytearray(stride)
        for x in range(stride):
            left = out[x - bpp] if x >= bpp else 0
            up = prev[x]
            upleft = prev[x - bpp] if x >= bpp else 0
            v = row[x]
            if ft == 0:
                out[x] = v
            elif ft == 1:
                out[x] = (v + left) & 255
            elif ft == 2:
                out[x] = (v + up) & 255
            elif ft == 3:
                out[x] = (v + (left + up) // 2) & 255
            elif ft == 4:
                out[x] = (v + paeth(left, up, upleft)) & 255
        rows.append(out)
        prev = out
    return w, h, rows


def write_png(path: Path, w: int, h: int, rows):
    def chunk(tag, data):
        return struct.pack(">I", len(data)) + tag + data + struct.pack(">I", zlib.crc32(tag + data) & 0xFFFFFFFF)

    raw = bytearray()
    for y in range(h):
        raw.append(0)
        raw.extend(rows[y])
    ihdr = struct.pack(">IIBBBBB", w, h, 8, 6, 0, 0, 0)
    path.write_bytes(
        b"\x89PNG\r\n\x1a\n"
        + chunk(b"IHDR", ihdr)
        + chunk(b"IDAT", zlib.compress(bytes(raw), 9))
        + chunk(b"IEND", b"")
    )


def main():
    w, h, rows = read_png(SRC)
    for y in range(h):
        r = rows[y]
        for x in range(w):
            o = x * 4
            if r[o] > 240 and r[o + 1] > 240 and r[o + 2] > 240:
                r[o] = r[o + 1] = r[o + 2] = r[o + 3] = 0

    minx, miny, maxx, maxy = w, h, 0, 0
    for y in range(h):
        r = rows[y]
        for x in range(w):
            if r[x * 4 + 3] > 10:
                minx = min(minx, x)
                miny = min(miny, y)
                maxx = max(maxx, x)
                maxy = max(maxy, y)

    pad = 24
    minx = max(0, minx - pad)
    miny = max(0, miny - pad)
    maxx = min(w - 1, maxx + pad)
    maxy = min(h - 1, maxy + pad)
    cw, ch = maxx - minx + 1, maxy - miny + 1
    cropped = [bytearray(rows[y][minx * 4 : (maxx + 1) * 4]) for y in range(miny, maxy + 1)]

    OUT.mkdir(parents=True, exist_ok=True)
    write_png(OUT / "kru-logo.png", cw, ch, cropped)
    write_png(OUT / "logo.png", cw, ch, cropped)

    th = 48
    scale = th / ch
    tw = max(1, int(cw * scale))
    small = []
    for y in range(th):
        sy = min(ch - 1, int(y / scale))
        src_row = cropped[sy]
        row = bytearray(tw * 4)
        for x in range(tw):
            sx = min(cw - 1, int(x / scale))
            row[x * 4 : (x + 1) * 4] = src_row[sx * 4 : (sx + 1) * 4]
        small.append(row)
    write_png(OUT / "favicon.png", tw, th, small)
    print(f"wrote {cw}x{ch} logo and {tw}x{th} favicon -> {OUT}")


if __name__ == "__main__":
    main()
