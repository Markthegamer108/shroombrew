"""Patches the Wii Shop Channel's main DOL (content 0000005e.app, SHA-1
d77e891c...) with the special-day renderer built by build.sh.

  - adds fx.bin as text section 2 at 0x805069C0 (right after the stack);
  - ipl::Mem2::createRootHeap gets MEM2's start from fx_mem2lo, which keeps
    the first 1.35 MB for the frame copies;
  - moves the start of the MEM1 heap (OSInit) past it;
  - shop.setWallpaper_ starts with a branch to fx_setWallpaper;
  - Setting::draw's drawTexture call for the page goes to fx_page, and its
    "li r0,1" after the widescreen margins calls fx_after (the overlays);
  - the music's label lookup goes to fx_soundId and its pause/resume to
    fx_bgmPause/fx_bgmResume (bgm.c, special-day music);
  - SCGetEULA always reports the user agreement as accepted (eula()).
Every patched instruction is checked against the original first.
Run: python3 -I patch_dol.py IN.dol BUILD_DIR OUT.dol
"""
import hashlib
import struct
import sys

LOAD = 0x805069C0
ORIG_SHA1 = "d77e891c"

def eula(put):
    """SCGetEULA (reads SYSCONF IPL.EULA, the Internet/WiiConnect24 user
    agreement) answers "accepted". Without it the channel stops at its local
    eula.html, and consoles set to a country WiiConnect24 never served can't
    accept the agreement at all."""
    put(0x801FE1C0, 0x9421FFF0, 0x38600001)  # stwu r1,-0x10(r1) -> li r3,1
    put(0x801FE1C4, 0x7C0802A6, 0x4E800020)  # mflr r0 -> blr

def main(src, build, out):
    dol = bytearray(open(src, "rb").read())
    if not hashlib.sha1(dol).hexdigest().startswith(ORIG_SHA1):
        sys.exit("not the expected DOL (sha1 %s)" % hashlib.sha1(dol).hexdigest())
    code = open(build + "/fx.bin", "rb").read()
    syms = {}
    for line in open(build + "/fx.syms"):
        a, _, n = line.split()
        syms[n] = int(a, 16)
    end = (syms["__fx_end"] + 0xFF) & ~0xFF

    hdr = list(struct.unpack(">64I", dol[:256]))
    def off(addr):
        for i in range(18):
            o, a, s = hdr[i], hdr[18 + i], hdr[36 + i]
            if s and a <= addr < a + s:
                return o + addr - a
        raise ValueError(hex(addr))
    def word(addr):
        return struct.unpack(">I", dol[off(addr):off(addr) + 4])[0]
    def put(addr, old, new):
        if word(addr) != old:
            sys.exit("%#x: expected %08x, found %08x" % (addr, old, word(addr)))
        dol[off(addr):off(addr) + 4] = struct.pack(">I", new)
    def branch(at, to, link):
        d = to - at
        assert -0x2000000 <= d < 0x2000000
        return 0x48000000 | (d & 0x03FFFFFC) | (1 if link else 0)
    def hi_lo(v):
        lo = v & 0xFFFF
        return ((v >> 16) + (1 if lo >= 0x8000 else 0)) & 0xFFFF, lo

    # new text section 2. The channel's NAND boot program ignores the header's
    # file offsets: it copies the sections one after another in header order
    # (T0..T6, D0..D10) from right after the header. So the file is rebuilt
    # in that order with the new section in its place.
    assert hdr[2] == 0 and hdr[18 + 2] == 0
    sections = []
    for i in range(18):
        o, a, s = hdr[i], hdr[18 + i], hdr[36 + i]
        if i == 2:
            sections.append((i, LOAD, code + bytes(((len(code) + 31) & ~31) - len(code))))
        elif s:
            sections.append((i, a, bytes(dol[o:o + s])))
    new = bytearray(256)
    for i, a, data in sections:
        hdr[i], hdr[18 + i], hdr[36 + i] = len(new), a, len(data)
        new += data
    new[:256] = struct.pack(">64I", *hdr)
    dol = new

    # OSInit: the MEM1 heap starts after the code (both places it is set)
    h, l = hi_lo(end)
    put(0x801C2948, 0x3C608050, 0x3C600000 | h)  # lis r3,0x8050
    put(0x801C2950, 0x386369B8, 0x38630000 | l)  # addi r3,r3,0x69b8
    put(0x801C2AB0, 0x3C608050, 0x3C600000 | h)
    put(0x801C2AB4, 0x386349B8, 0x38630000 | l)

    # ipl::Mem2::createRootHeap asks fx_mem2lo where MEM2 starts (the copy buffer)
    put(0x80022A74, branch(0x80022A74, 0x801C3F90, True), branch(0x80022A74, syms["fx_mem2lo"], True))

    # shop.setWallpaper_
    put(0x8002B030, 0x9421FFE0, branch(0x8002B030, syms["fx_setWallpaper"], False))

    # Setting::draw
    DRAW_TEXTURE = 0x800244D0
    put(0x8002F224, branch(0x8002F224, DRAW_TEXTURE, True), branch(0x8002F224, syms["fx_page"], True))
    put(0x8002F30C, 0x38000001, branch(0x8002F30C, syms["fx_after"], True))

    # special-day music (bgm.c): the label lookup that starts the music, and
    # the music's pause/resume (HOME Menu)
    put(0x8002529C, branch(0x8002529C, 0x80199CB0, True), branch(0x8002529C, syms["fx_soundId"], True))
    put(0x8002581C, branch(0x8002581C, 0x80025860, True), branch(0x8002581C, syms["fx_bgmPause"], True))
    put(0x800258C0, branch(0x800258C0, 0x80025860, True), branch(0x800258C0, syms["fx_bgmResume"], True))

    eula(put)

    open(out, "wb").write(dol)
    print("patched: code %#x-%#x, heap from %#x, %d bytes" % (LOAD, syms["__fx_end"], end, len(dol)))

main(*sys.argv[1:4])
