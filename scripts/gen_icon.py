"""Generate crisp PinTodo appicon.png (256x256) and multi-size Windows icon.ico using stdlib only."""

import math
import os
import struct
import zlib


def encode_png_rgba(width: int, height: int, rgba: bytes) -> bytes:
    def chunk(tag: bytes, data: bytes) -> bytes:
        crc = zlib.crc32(tag + data) & 0xFFFFFFFF
        return struct.pack(">I", len(data)) + tag + data + struct.pack(">I", crc)

    raw = bytearray()
    stride = width * 4
    for y in range(height):
        raw.append(0)
        raw.extend(rgba[y * stride : (y + 1) * stride])

    ihdr = struct.pack(">IIBBBBB", width, height, 8, 6, 0, 0, 0)
    return (
        b"\x89PNG\r\n\x1a\n"
        + chunk(b"IHDR", ihdr)
        + chunk(b"IDAT", zlib.compress(bytes(raw), 9))
        + chunk(b"IEND", b"")
    )


def dist_point_to_segment(px: float, py: float, x1: float, y1: float, x2: float, y2: float) -> float:
    dx, dy = x2 - x1, y2 - y1
    l2 = dx * dx + dy * dy
    if l2 == 0:
        return math.hypot(px - x1, py - y1)
    t = max(0.0, min(1.0, ((px - x1) * dx + (py - y1) * dy) / l2))
    return math.hypot(px - (x1 + t * dx), py - (y1 + t * dy))


def render_icon(size: int) -> bytes:
    buf = bytearray(size * size * 4)
    margin = size * 0.06
    radius = size * 0.24
    half = size / 2.0
    box_half = half - margin - radius

    # Checkmark geometry in normalized [0, 1] coordinates
    p1 = (0.28 * size, 0.53 * size)
    p2 = (0.44 * size, 0.69 * size)
    p3 = (0.74 * size, 0.35 * size)
    stroke = max(1.6, size * 0.085)

    for y in range(size):
        for x in range(size):
            px, py = x + 0.5, y + 0.5
            # Signed distance to rounded square
            qx = abs(px - half) - box_half
            qy = abs(py - half) - box_half
            sdf = math.hypot(max(qx, 0.0), max(qy, 0.0)) + min(max(qx, qy), 0.0) - radius

            alpha = max(0.0, min(1.0, 0.5 - sdf))
            if alpha <= 0.0:
                continue

            # Vibrant Fluent sky-to-indigo diagonal gradient
            t = (px + py) / (2.0 * size)
            r = 14 + (59 - 14) * t
            g = 165 + (130 - 165) * t
            b = 233 + (246 - 233) * t

            # Subtle glossy top highlight
            if py < size * 0.48:
                hl = (1.0 - py / (size * 0.48)) * 0.14
                r = min(255.0, r + 255.0 * hl)
                g = min(255.0, g + 255.0 * hl)
                b = min(255.0, b + 255.0 * hl)

            # Crisp white checkmark
            d1 = dist_point_to_segment(px, py, p1[0], p1[1], p2[0], p2[1])
            d2 = dist_point_to_segment(px, py, p2[0], p2[1], p3[0], p3[1])
            d_check = min(d1, d2) - stroke * 0.5
            check_a = max(0.0, min(1.0, 0.5 - d_check))
            if check_a > 0.0:
                r = r * (1.0 - check_a) + 255.0 * check_a
                g = g * (1.0 - check_a) + 255.0 * check_a
                b = b * (1.0 - check_a) + 255.0 * check_a

            idx = (y * size + x) * 4
            buf[idx] = int(round(r))
            buf[idx + 1] = int(round(g))
            buf[idx + 2] = int(round(b))
            buf[idx + 3] = int(round(alpha * 255.0))

    return encode_png_rgba(size, size, bytes(buf))


def build_ico(sizes: list[int]) -> bytes:
    pngs = [(s, render_icon(s)) for s in sizes]
    header = struct.pack("<HHH", 0, 1, len(pngs))
    offset = 6 + 16 * len(pngs)
    entries = bytearray()
    payloads = bytearray()
    for s, data in pngs:
        dim = 0 if s >= 256 else s
        entries.extend(struct.pack("<BBBBHHII", dim, dim, 0, 0, 1, 32, len(data), offset))
        payloads.extend(data)
        offset += len(data)
    return header + bytes(entries) + bytes(payloads)


def main() -> None:
    os.makedirs("build/windows", exist_ok=True)
    with open("build/appicon.png", "wb") as f:
        f.write(render_icon(256))
    with open("build/windows/icon.ico", "wb") as f:
        f.write(build_ico([16, 32, 48, 256]))
    print("Generated build/appicon.png and build/windows/icon.ico")


if __name__ == "__main__":
    main()
