#!/bin/sh
# Builds forwarder.dol with devkitPPC, libogc, libfat and zlib. Either set DEVKITPRO, or run it in devkitPro's own image:
#   docker run --rm -u $(id -u) -v "$PWD:/w" -w /w devkitpro/devkitppc sh build.sh
set -e; cd "$(dirname "$0")"; D=${DEVKITPRO:-/opt/devkitpro}; PATH="$D/devkitPPC/bin:$D/tools/bin:$PATH"; mkdir -p build
M="-mrvl -mcpu=750 -meabi -mhard-float"; C="-O2 -Wall $M -I$D/libogc/include -I$D/portlibs/ppc/include"
# dol.c holds the relocated stub: no builtins, no loop-to-memcpy rewriting, keep function order.
powerpc-eabi-gcc $C -ffreestanding -fno-builtin -fno-tree-loop-distribute-patterns -fno-toplevel-reorder -c source/dol.c -o build/dol.o
powerpc-eabi-gcc $C -c source/main.c -o build/main.o
powerpc-eabi-gcc $C -c source/payload.c -o build/payload.o
powerpc-eabi-gcc $M build/main.o build/payload.o build/dol.o -L$D/libogc/lib/wii -L$D/portlibs/ppc/lib -lfat -lz -logc -lm -o build/forwarder.elf
elf2dol build/forwarder.elf build/forwarder.dol
powerpc-eabi-objdump -d build/dol.o --section=.text --section=.text.sb_stub | awk '/<sb_stub>:/,/<sb_stub_end>:/' | grep -w 'bl' && { echo "the stub calls a function: it must stand alone"; exit 1; }
python3 -I add_stub.py build/forwarder.dol build/forwarder.dol 2>/dev/null || echo "now run: python3 -I add_stub.py build/forwarder.dol build/forwarder.dol"
ls -l build/forwarder.dol
