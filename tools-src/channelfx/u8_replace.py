"""Replaces one file inside a U8 archive (the Wii Shop Channel's content 2,
"arc"), keeping every other byte of the node table and names as they were and
laying the file data out again in node order, back to back as the original
is (the channel copies each file out before using it).

Run: python3 -I u8_replace.py IN.u8 PATH NEW_FILE OUT.u8
PATH is the file's path inside the archive, e.g. arc/sound/IplSound.brsar
(compared without regard to case, as the channel opens it).
"""
import struct
import sys


def main(src, path, newfile, dst):
    b = open(src, "rb").read()
    magic, root, hdr_size, data_off = struct.unpack(">IIII", b[:16])
    assert magic == 0x55AA382D and root == 0x20
    n = struct.unpack(">I", b[root + 8:root + 12])[0]
    nodes = [list(struct.unpack(">III", b[root + 12 * i:root + 12 * i + 12])) for i in range(n)]
    names_at = root + 12 * n

    def name(i):
        o = names_at + (nodes[i][0] & 0xFFFFFF)
        return b[o:b.index(b"\0", o)].decode()

    # full paths: walk the tree (directories hold [parent, end])
    paths = [""] * n
    i = 1
    ends = [(n, "")]
    while i < n:
        while i >= ends[-1][0]:
            ends.pop()
        t = nodes[i][0] >> 24
        p = (ends[-1][1] + "/" if ends[-1][1] else "") + name(i)
        paths[i] = p
        if t == 1:
            ends.append((nodes[i][2], p))
        i += 1
    target = [k for k in range(n) if nodes[k][0] >> 24 == 0 and paths[k].lower() == path.lower()]
    if len(target) != 1:
        sys.exit("%s: %d matches" % (path, len(target)))
    new = open(newfile, "rb").read()
    out = bytearray(b[:data_off])
    for k in range(1, n):
        if nodes[k][0] >> 24 != 0:
            continue
        data = new if k == target[0] else b[nodes[k][1]:nodes[k][1] + nodes[k][2]]
        nodes[k][1], nodes[k][2] = len(out), len(data)
        out += data
    for k in range(n):
        struct.pack_into(">III", out, root + 12 * k, *nodes[k])
    open(dst, "wb").write(out)
    print("%s: %d bytes; archive %d -> %d bytes" % (paths[target[0]], len(new), len(b), len(out)))


if __name__ == "__main__":
    main(*sys.argv[1:5])
