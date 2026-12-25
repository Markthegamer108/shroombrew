#!/bin/sh
# Builds shopupdate.dol. HOST=… PORT=… for a test server, X=-DSTOP_HERE to try a power cut. In devkitPro's image:
#   docker run --rm -u $(id -u) -v "$PWD:/w" -w /w devkitpro/devkitppc sh build.sh
set -e; cd "$(dirname "$0")"; D=${DEVKITPRO:-/opt/devkitpro}; PATH="$D/devkitPPC/bin:$D/tools/bin:$PATH"; mkdir -p build
M="-mrvl -mcpu=750 -meabi -mhard-float"; C="-O2 -Wall $M -I$D/libogc/include -I$D/portlibs/ppc/include $X"
[ -n "$HOST" ] && C="$C -DUPDATE_HOST=\"$HOST\" -DUPDATE_PORT=$PORT"
powerpc-eabi-gcc $C -ffreestanding -fno-builtin -fno-tree-loop-distribute-patterns -fno-toplevel-reorder -c source/launch.c -o build/launch.o
powerpc-eabi-gcc $C -w -c source/tweetnacl.c -o build/tweetnacl.o
for f in main sign sha256 texts; do powerpc-eabi-gcc $C -c source/$f.c -o build/$f.o; done
powerpc-eabi-gcc $M build/main.o build/launch.o build/sign.o build/sha256.o build/texts.o build/tweetnacl.o -L$D/libogc/lib/wii -L$D/portlibs/ppc/lib -lwiiuse -lbte -lz -logc -lm -o build/shopupdate.elf
elf2dol build/shopupdate.elf build/shopupdate.dol
powerpc-eabi-objdump -d build/launch.o | awk '/<sb_stub>:/,/<sb_stub_end>:/' | grep -w 'bl' && { echo "the stub calls a function: it must stand alone"; exit 1; }
ls -l build/shopupdate.dol
python3 -I add_stub.py build/shopupdate.dol build/shopupdate.dol 2>/dev/null || echo "now run: python3 -I add_stub.py build/shopupdate.dol build/shopupdate.dol"
