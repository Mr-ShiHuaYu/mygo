#!/usr/bin/env python3
"""Check that a MyGo binary targets Windows XP (PE 5.1) and imports no
Vista+ APIs statically. Adapted from go-legacy-winxp/scripts/check-xp-pe.sh."""
import struct
import sys

FORBIDDEN = {
    b"CreateWaitableTimerExW", b"GetQueuedCompletionStatusEx",
    b"AddVectoredContinueHandler", b"RaiseFailFastException",
    b"WerGetFlags", b"WerSetFlags", b"GetErrorMode",
    b"SetFileInformationByHandle", b"GetFinalPathNameByHandle",
    b"RegLoadMUIStringW", b"GetFileInformationByHandleEx", b"GetTempPath2W",
}

def u16(d, o): return struct.unpack_from("<H", d, o)[0]
def u32(d, o): return struct.unpack_from("<I", d, o)[0]

def pe_info(path):
    d = open(path, "rb").read()
    if d[:2] != b"MZ": raise SystemExit(f"{path}: not MZ")
    pe = u32(d, 0x3C)
    if d[pe:pe+4] != b"PE\0\0": raise SystemExit(f"{path}: no PE signature")
    opt = pe + 24
    magic = u16(d, opt)
    osv = (u16(d, opt+40), u16(d, opt+42))
    sub = (u16(d, opt+48), u16(d, opt+50))
    dd = opt + (96 if magic == 0x10B else 112)
    import_rva, import_size = u32(d, dd+8), u32(d, dd+12)
    nsec, sizeopt = u16(d, pe+6), u16(d, pe+20)
    sec = pe + 24 + sizeopt
    def rva2off(rva):
        for i in range(nsec):
            s = sec + i*40
            va, rs, rp, vs = u32(d, s+12), u32(d, s+16), u32(d, s+20), u32(d, s+8)
            if va <= rva < va + max(rs, vs) and rp: return rp + (rva - va)
        return None
    funcs = set()
    off = rva2off(import_rva) if import_rva else None
    while off:
        nr, ft = u32(d, off+12), u32(d, off+16)
        if nr == 0 and ft == 0: break
        ilt = u32(d, off) or ft
        th = rva2off(ilt)
        es = 8 if magic == 0x20B else 4
        while th:
            raw = struct.unpack_from("<Q" if es == 8 else "<I", d, th)[0]
            if raw == 0: break
            flag = 1 << (63 if es == 8 else 31)
            if raw & flag == 0:
                ho = rva2off(raw & 0x7FFFFFFF)
                if ho: funcs.add(d[ho+2:d.find(b"\0", ho+2)])
            th += es
        off += 20
    return magic, osv, sub, funcs

failed = False
for path in sys.argv[1:]:
    magic, osv, sub, funcs = pe_info(path)
    print(f"{path}: PE={hex(magic)} OS={osv[0]}.{osv[1]} Subsystem={sub[0]}.{sub[1]}")
    if (osv, sub) != ((5, 1), (5, 1)):
        print("  ERROR: expected PE 5.1 (Windows XP)"); failed = True
    bad = sorted(x.decode("ascii", "replace") for x in (funcs & FORBIDDEN))
    if bad:
        print("  ERROR: forbidden Vista+ imports: " + ", ".join(bad)); failed = True
    else:
        print("  OK: no forbidden Vista+ static imports")
if failed:
    raise SystemExit(1)
print("XP PE checks passed")
