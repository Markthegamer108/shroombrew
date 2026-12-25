"""Give forwarder.dol its Wii Menu entry point.
Usage: python -I add_stub.py in.dol out.dol

A program started as a channel always begins at 0x80003400 in real mode, whatever
the DOL header says; only loaders like the Homebrew Channel use the header's entry.
libogc's start code sets up the memory map itself, so one relative branch from there
to the entry point is enough. Running it on a DOL that has the stub changes nothing.
"""
import struct, sys

STUB = 0x80003400
dol = bytearray(open(sys.argv[1], "rb").read())
offs, addrs, sizes = (list(struct.unpack_from(">18I", dol, at)) for at in (0, 72, 144))
entry = struct.unpack_from(">I", dol, 0xE0)[0]
used = [(a, a + s) for a, s in zip(addrs, sizes) if s]
if any(a <= STUB < e for a, e in used):
    print("already has code at %#x" % STUB)
else:
    size = 0x20
    assert not any(a < STUB + size and e > STUB for a, e in used), "0x80003400 is taken"
    delta = entry - STUB
    assert delta % 4 == 0 and -0x2000000 <= delta < 0x2000000, "entry point is out of reach"
    i = next(i for i in range(7) if not sizes[i])
    dol += b"\0" * (-len(dol) % 32)
    offs[i], addrs[i], sizes[i] = len(dol), STUB, size
    dol += struct.pack(">I", 0x48000000 | (delta & 0x03FFFFFC)) + b"\0" * (size - 4)
    for at, row in ((0, offs), (72, addrs), (144, sizes)):
        struct.pack_into(">18I", dol, at, *row)
    print("stub added: %#x -> %#x" % (STUB, entry))
open(sys.argv[2], "wb").write(dol)
