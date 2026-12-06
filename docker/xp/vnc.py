#!/usr/bin/env python3
"""A minimal RFB client for the XP guest: grab a frame, or type a command.

The guest runs under QEMU with no GUI tools in the container, so this
speaks VNC directly: raw frames at 32bpp, and key events.

  ./vnc.py shot out.png
  ./vnc.py type "Z:\\runall.bat"      # Win+R, the text, then Return
"""
import socket
import struct
import sys
import time
import zlib

HOST, PORT = "127.0.0.1", 5900


class Guest:
    def __init__(self, timeout=30):
        self.s = socket.create_connection((HOST, PORT), timeout=timeout)
        self.s.settimeout(timeout)
        self.w = self.h = 0
        self.connect()

    def read(self, n):
        buf = b""
        while len(buf) < n:
            chunk = self.s.recv(n - len(buf))
            if not chunk:
                raise EOFError("the guest closed the connection")
            buf += chunk
        return buf

    def connect(self):
        if not self.read(12).startswith(b"RFB "):
            raise RuntimeError("not an RFB server")
        self.s.sendall(b"RFB 003.008\n")
        count = self.read(1)[0]
        if count == 0:
            raise RuntimeError("the guest refused the connection")
        kinds = self.read(count)
        if 1 not in kinds:
            raise RuntimeError("no unauthenticated access: %r" % (kinds,))
        self.s.sendall(b"\x01")
        if struct.unpack(">I", self.read(4))[0] != 0:
            raise RuntimeError("security failed")
        self.s.sendall(b"\x01")  # shared session
        # ServerInit: size, pixel format, desktop name.
        self.w, self.h = struct.unpack(">HH", self.read(4))
        self.read(16)
        self.read(struct.unpack(">I", self.read(4))[0])
        # 32bpp, depth 24, little endian, true colour: BGRX.
        fmt = struct.pack(">BBBBHHHBBB3x", 32, 24, 0, 1, 255, 255, 255, 16, 8, 0)
        raw = struct.pack(">BBH", 2, 0, 1) + struct.pack(">i", 0)  # raw only
        self.s.sendall(b"\x00\x00\x00\x00" + fmt + raw)

    def pixels(self):
        """One whole frame, BGRX rows, top to bottom."""
        self.s.sendall(struct.pack(">BBHHHH", 3, 0, 0, 0, self.w, self.h))
        out = bytearray(self.w * self.h * 4)
        want = self.w * self.h
        while want > 0:
            kind = self.read(1)[0]
            if kind != 0:  # Bell or ServerCutText: skip and keep waiting
                if kind == 3:
                    self.read(3)
                    self.read(struct.unpack(">I", self.read(4))[0])
                continue
            self.read(1)
            for _ in range(struct.unpack(">H", self.read(2))[0]):
                x, y, w, h, _ = struct.unpack(">HHHHi", self.read(12))
                data = self.read(w * h * 4)
                for row in range(h):
                    at = (y + row) * self.w * 4 + x * 4
                    out[at:at + w * 4] = data[row * w * 4:(row + 1) * w * 4]
                want -= w * h
        return bytes(out)

    def shot(self, path):
        px = self.pixels()
        rgb = bytearray(self.w * self.h * 3)
        rgb[0::3] = px[2::4]
        rgb[1::3] = px[1::4]
        rgb[2::3] = px[0::4]
        png(path, self.w, self.h, bytes(rgb))

    def click(self, x, y):
        self.s.sendall(struct.pack(">BBHH", 5, 1, x, y))
        self.s.sendall(struct.pack(">BBHH", 5, 0, x, y))

    def key(self, keysym, down):
        self.s.sendall(struct.pack(">BBHI", 4, 1 if down else 0, 0, keysym))

    def tap(self, keysym):
        self.key(keysym, True)
        self.key(keysym, False)

    def type(self, text):
        for ch in text:
            if ch.isascii() and ch.isprintable():
                self.tap(ord(ch))
        self.tap(0xFF0D)


def png(path, w, h, rgb):
    raw = b"".join(b"\x00" + rgb[y * w * 3:(y + 1) * w * 3] for y in range(h))

    def chunk(tag, data):
        return (struct.pack(">I", len(data)) + tag + data +
                struct.pack(">I", zlib.crc32(tag + data) & 0xFFFFFFFF))

    head = struct.pack(">IIBBBBB", w, h, 8, 2, 0, 0, 0)
    data = (b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", head) +
            chunk(b"IDAT", zlib.compress(raw, 6)) + chunk(b"IEND", b""))
    open(path, "wb").write(data)


def main():
    what = sys.argv[1] if len(sys.argv) > 1 else "shot"
    g = Guest()
    if what == "shot":
        g.shot(sys.argv[2] if len(sys.argv) > 2 else "shot.png")
        print("wrote %dx%d" % (g.w, g.h))
    elif what == "click":
        g.click(int(sys.argv[2]), int(sys.argv[3]))
        print("clicked %s,%s" % (sys.argv[2], sys.argv[3]))
    elif what == "type":
        g.key(0xFFEB, True)   # Win
        g.key(0x0072, True)   # r
        g.key(0x0072, False)
        g.key(0xFFEB, False)
        time.sleep(1.0)
        # Run pre-fills what ran last time, selected or not: clear it so
        # the text below is the whole command.
        g.key(0xFFE3, True)   # Ctrl
        g.tap(0x0061)         # a
        g.key(0xFFE3, False)
        g.tap(0xFFFF)         # Delete
        time.sleep(0.3)
        g.type(sys.argv[2])
    else:
        raise SystemExit("usage: vnc.py shot <png> | vnc.py type <text>")


if __name__ == "__main__":
    main()
