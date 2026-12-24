"""Adds the special-day BGM to the Wii Shop Channel's sound archive
(arc/sound/IplSound.brsar).

The shop plays its music once per session by label (WIPL_BGM_SHOP, a
sequence on PLAYER_BGM). This adds one more sound for fx.c to start instead
on special days: a wave sound on the same player whose only wave is a
looping mono PCM16 buffer. fx.c points that wave at its ring buffer in MEM2
when the music starts (dataLocationType 1, an address) and keeps the ring
filled with the day's song, which the page fetches from the server.

What is added, all at the end of the existing tables:
  - sound 61 (wave sound, PLAYER_BGM, volume BGM_VOLUME), file 11, in group 3;
  - file 11: a one-entry RWSD (cloned from file 1's first entry: one note,
    length 0 = as long as the wave plays) and an RWAR holding the wave;
  - group 3 with file 11.
The symbol tree is left alone: fx.c hands the shop the sound's number when
the shop asks for WIPL_BGM_SHOP's, so no new label is needed.

Run: python3 -I bgm_brsar.py IN.brsar OUT.brsar OUT_header.h [TEST_SECONDS]
The header gives fx.c the sound number and where the wave's WaveInfo lies in
the archive. TEST_SECONDS > 0 fills the wave with a 440 Hz tone of that
length (offset-located) for testing the archive change on its own.
"""
import math
import struct
import sys

RATE = 22050          # must match the server's PCM (fx.c gets it from the header)
RING_SAMPLES = 1 << 19  # 23.8 s at 22.05 kHz (1 MB of MEM2)
BGM_VOLUME = 0x7f     # with the server's -17 LUFS, about as loud as WIPL_BGM_SHOP (measured in Dolphin)
PLAYER_BGM = 9


def u32(b, o):
    return struct.unpack(">I", b[o:o + 4])[0]


def pad(b, n=32):
    return b + bytes((-len(b)) % n)


def ref(v, typ=0):
    return struct.pack(">BBHI", 1, typ, 0, v)


def rwav(test_seconds):
    """Mono PCM16 RWAV (v1.2, the layout of the archive's own waves)."""
    if test_seconds:
        n = int(RATE * test_seconds)
        data = b"".join(struct.pack(">h", int(8000 * math.sin(2 * math.pi * 440 * i / RATE))) for i in range(n))
        loop_end = n
    else:
        n = RING_SAMPLES
        data = b""
        loop_end = n
    # INFO content: WaveInfo (0x1c), channel table (4), channel info (0x1c), ADPCM info (0x30)
    chinfo_off = 0x1c + 4
    adpcm_off = chinfo_off + 0x1c
    content_len = adpcm_off + 0x30
    info_size = (8 + content_len + 31) & ~31
    data_block_off = 0x20 + info_size
    data_location = data_block_off - (0x20 + 8)  # as the archive's waves: INFO body -> DATA block
    wi = struct.pack(">BBBBHBBIIIII", 1, 1, 1, RATE >> 16, RATE & 0xFFFF, 0, 0, 0, loop_end, 0x1c, data_location, 0)
    content = wi + struct.pack(">I", chinfo_off) + struct.pack(">7I", 0, adpcm_off, 0x01000000, 0x01000000, 0x01000000, 0x01000000, 0) + bytes(0x30)
    info = b"INFO" + struct.pack(">I", info_size) + content
    info = info + bytes(info_size - len(info))
    dblock = pad(b"DATA" + struct.pack(">I", 0) + data)
    dblock = dblock[:4] + struct.pack(">I", len(dblock)) + dblock[8:]
    body = info + dblock
    hdr = b"RWAV" + struct.pack(">HHIHH", 0xFEFF, 0x0102, 0x20 + len(body), 0x20, 2) + struct.pack(">4I", 0x20, info_size, data_block_off, len(dblock))
    return hdr + body, 0x20 + 8  # file, WaveInfo offset in the RWAV


def rwar(wave):
    tabl_entries = struct.pack(">BBHII", 1, 0, 0, 0x20, len(wave))
    tabl = pad(b"TABL" + struct.pack(">II", 0, 1) + tabl_entries)
    tabl = tabl[:4] + struct.pack(">I", len(tabl)) + tabl[8:]
    data = b"DATA" + struct.pack(">I", 0) + bytes(0x18) + wave
    data = pad(data)
    data = data[:4] + struct.pack(">I", len(data)) + data[8:]
    hdr = b"RWAR" + struct.pack(">HHIHH", 0xFEFF, 0x0100, 0x20 + len(tabl) + len(data), 0x20, 2)
    hdr += struct.pack(">4I", 0x20, len(tabl), 0x20 + len(tabl), len(data))
    out = hdr + tabl + data
    wave_at = 0x20 + len(tabl) + 0x20  # RWAV inside the RWAR
    return out, wave_at


def main(src, dst, header, test_seconds=0.0):
    b = bytes(open(src, "rb").read())
    assert b[:4] == b"RSAR" and struct.unpack(">H", b[6:8])[0] == 0x0104, "not the expected RSAR v1.4"
    symb_off, symb_sz, info_off, info_sz, file_off, file_sz = struct.unpack(">6I", b[16:40])
    assert b[info_off:info_off + 4] == b"INFO" and b[file_off:file_off + 4] == b"FILE"
    I = info_off + 8
    body = bytearray(b[I:info_off + info_sz])

    def bref(o):
        return struct.unpack(">BBHI", body[o:o + 8])[3]

    def table(off):
        n = u32(body, off)
        return [bytes(body[off + 4 + 8 * i: off + 12 + 8 * i]) for i in range(n)]

    snd_tab, file_tab, group_tab = bref(0), bref(24), bref(32)
    sounds, files, groups = table(snd_tab), table(file_tab), table(group_tab)
    assert len(sounds) == 61 and len(files) == 11 and len(groups) == 3, "unexpected archive layout"
    sound_id, file_id, group_id = len(sounds), len(files), len(groups)

    # the new file: RWSD with file 1's first entry, and its RWAR
    f1 = struct.unpack(">BBHI", files[1])[3]
    f1_pos = bref(f1 + 0x14)
    g, idx = struct.unpack(">II", body[bref(f1_pos + 4):bref(f1_pos + 4) + 8])
    gent = struct.unpack(">BBHI", groups[g])[3]
    g_off = u32(body, gent + 0x10)
    item = bref(bref(gent + 0x20) + 4 + 8 * idx)
    i_off, i_size = struct.unpack(">II", body[item + 4:item + 12])
    rwsd1 = b[g_off + i_off:g_off + i_off + i_size]
    assert rwsd1[:4] == b"RWSD" and struct.unpack(">H", rwsd1[6:8])[0] == 0x0103
    data_rel = u32(rwsd1, 0x10)
    d = data_rel + 8
    nent = u32(rwsd1, d)
    e0 = u32(rwsd1, d + 8)  # entry 0 (offsets are from the DATA body)
    ents = [u32(rwsd1, d + 8 + 8 * k) for k in range(nent)]
    end0 = min([x for x in ents if x > e0] + [u32(rwsd1, data_rel + 4) - 8])
    entry0 = rwsd1[d + e0:d + end0]
    # one-entry DATA: count, ref to entry at 0x0c; the entry's own refs move by (0x0c - e0)
    shift = 0x0c - e0
    ent = bytearray(entry0)
    def fixref(buf, at):
        v = u32(buf, at + 4)
        buf[at + 4:at + 8] = struct.pack(">I", v + shift)
    # entry0: three refs (wsdInfo, trackTable, noteTable), then the tables they point to
    for at in (0, 8, 16):
        fixref(ent, at)
    def rel(v):
        return v - e0
    tt = rel(u32(entry0, 12))
    ntr = u32(entry0, tt)
    for k in range(ntr):
        fixref(ent, tt + 4 + 8 * k)
        tr = rel(u32(entry0, tt + 8 + 8 * k))
        fixref(ent, tr)
        nt = rel(u32(entry0, tr + 4))
        nev = u32(entry0, nt)
        for j in range(nev):
            fixref(ent, nt + 4 + 8 * j)
    nl = rel(u32(entry0, 20))
    nnote = u32(entry0, nl)
    for k in range(nnote):
        fixref(ent, nl + 4 + 8 * k)
        note = rel(u32(entry0, nl + 8 + 8 * k))
        ent[note:note + 4] = struct.pack(">I", 0)  # wave 0
        ent[note + 7] = 0x7f  # release: stop at once when stopped
    datab = struct.pack(">I", 1) + ref(0x0c) + bytes(ent)
    datab = pad(b"DATA" + struct.pack(">I", 0) + datab)
    datab = datab[:4] + struct.pack(">I", len(datab)) + datab[8:]
    rwsd = b"RWSD" + struct.pack(">HHIHH", 0xFEFF, 0x0103, 0x20 + len(datab), 0x20, 1) + struct.pack(">4I", 0x20, len(datab), 0, 0) + datab

    wave, wi_in_wave = rwav(test_seconds)
    war, wave_in_war = rwar(wave)

    # INFO additions, appended to the body; old tables stay where they are
    def add(blob):
        while len(body) % 4:
            body.append(0)
        at = len(body)
        body.extend(blob)
        return at

    s60 = struct.unpack(">BBHI", sounds[60])[3]
    name60 = u32(body, s60)
    s42 = struct.unpack(">BBHI", sounds[42])[3]
    d42 = bref(s42 + 0x18)
    p3d = add(bytes(body[bref(s42 + 0x0c):bref(s42 + 0x0c) + 12]))
    wsi = bytearray(body[d42:d42 + 0x18])
    wsi[0:4] = struct.pack(">I", 0)  # subNo 0
    wsi_at = add(bytes(wsi))
    sent = struct.pack(">III", name60, file_id, PLAYER_BGM) + ref(p3d) + bytes([BGM_VOLUME, 0x40, 3, 0]) + ref(wsi_at, 3) + bytes(12)
    sent_at = add(sent)
    newsnd = add(struct.pack(">I", len(sounds) + 1) + b"".join(sounds) + ref(sent_at))

    gitem = add(struct.pack(">6I", file_id, 0, len(rwsd), 0, len(war), 0))
    gitems = add(struct.pack(">I", 1) + ref(gitem))
    gent_new = add(struct.pack(">ii", -1, -1) + bytes(8) + struct.pack(">4I", 0, len(rwsd), 0, len(war)) + ref(gitems))
    newgrp = add(struct.pack(">I", len(groups) + 1) + b"".join(groups) + ref(gent_new))

    fpos = add(struct.pack(">II", group_id, 0))
    fposes = add(struct.pack(">I", 1) + ref(fpos))
    fent = add(struct.pack(">IIi", len(rwsd), len(war), -1) + bytes(8) + ref(fposes))
    newfile = add(struct.pack(">I", len(files) + 1) + b"".join(files) + ref(fent))

    body[0:8] = ref(newsnd)
    body[24:32] = ref(newfile)
    body[32:40] = ref(newgrp)

    new_info = pad(b"INFO" + struct.pack(">I", 0) + bytes(body))
    new_info = new_info[:4] + struct.pack(">I", len(new_info)) + new_info[8:]
    delta = len(new_info) - info_sz
    assert delta % 32 == 0
    nb = bytearray(new_info)
    NI = 8
    # every group's data moved by delta (offsets are from the archive start)
    for k in range(len(groups) + 1):
        ge = struct.unpack(">BBHI", nb[NI + newgrp + 4 + 8 * k:NI + newgrp + 12 + 8 * k])[3]
        o, sz, wo, wsz = struct.unpack(">4I", nb[NI + ge + 0x10:NI + ge + 0x20])
        if k < len(groups):
            o, wo = o + delta, wo + delta
        nb[NI + ge + 0x10:NI + ge + 0x20] = struct.pack(">4I", o, sz, wo, wsz)
    new_file_off = file_off + delta
    old_file = b[file_off:file_off + file_sz]
    g3_off = new_file_off + len(old_file)
    g3 = pad(rwsd) + pad(war)
    # the new group: header data (the RWSD) then wave data (the RWAR)
    ge = struct.unpack(">BBHI", nb[NI + newgrp + 4 + 8 * len(groups):NI + newgrp + 12 + 8 * len(groups)])[3]
    nb[NI + ge + 0x10:NI + ge + 0x20] = struct.pack(">4I", g3_off, len(rwsd), g3_off + len(pad(rwsd)), len(war))
    new_info = bytes(nb)
    new_filebl = bytearray(old_file + g3)
    new_filebl[4:8] = struct.pack(">I", len(new_filebl))
    hdr = bytearray(b[:info_off])
    out = hdr + new_info + bytes(new_filebl)
    struct.pack_into(">I", out, 8, len(out))
    struct.pack_into(">6I", out, 16, symb_off, symb_sz, info_off, len(new_info), new_file_off, len(new_filebl))
    open(dst, "wb").write(out)

    waveinfo = g3_off + len(pad(rwsd)) + wave_in_war + wi_in_wave
    assert out[waveinfo - 8:waveinfo - 4] == b"INFO"
    open(header, "w").write(
        "/* generated by bgm_brsar.py */\n"
        "#define BGM_SOUND %d\n#define BGM_WAVEINFO 0x%x\n#define BGM_RATE %d\n#define BGM_RING %d\n#define BGM_TEST_TONE %d\n"
        % (sound_id, waveinfo, RATE, RING_SAMPLES, 1 if test_seconds else 0))
    print("sound %d, file %d, group %d; INFO +%d; WaveInfo at 0x%x; %d -> %d bytes" % (sound_id, file_id, group_id, delta, waveinfo, len(b), len(out)))


if __name__ == "__main__":
    main(sys.argv[1], sys.argv[2], sys.argv[3], float(sys.argv[4]) if len(sys.argv) > 4 else 0.0)
