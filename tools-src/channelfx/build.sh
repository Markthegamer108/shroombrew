#!/bin/sh
# Builds fx.bin (load address 0x805069C0) and fx.syms for patch_dol.py.
#   build.sh [OUT] [--test|--bgm-test]   --test adds the frame readback queries (fx.c, FX_TEST);
#   --bgm-test plays a 440 Hz tone through the special-day music path (bgm.c, BGM_SELFTEST)
# bgm.h comes from bgm_brsar.py (the sound archive the WAD gets).
set -e
cd "$(dirname "$0")"
OUT=${1:-build}
TEST=
[ "$2" = "--test" ] && TEST=-DFX_TEST
[ "$2" = "--bgm-test" ] && TEST=-DBGM_SELFTEST=1
mkdir -p "$OUT"
python3 -I textures.py "$OUT/textures.h"
# clang for the C (the devkitPPC gcc here has no compiler backend), binutils for the rest
FLAGS="--target=powerpc-unknown-eabi -mcpu=750 -Os -ffreestanding -fno-builtin -nostdlib -fno-pic -fno-common -ffunction-sections -fdata-sections -Wall -Wno-unused-function"
clang $FLAGS $TEST -I"$OUT" -c fx.c -o "$OUT/fx.o"
clang $FLAGS $TEST -I. -c bgm.c -o "$OUT/bgm.o"
powerpc-eabi-as -mregnames -many stubs.S -o "$OUT/stubs.o"
powerpc-eabi-ld -T fx.ld --gc-sections -e fx_after -o "$OUT/fx.elf" "$OUT/stubs.o" "$OUT/fx.o" "$OUT/bgm.o" \
	--undefined=fx_setWallpaper --undefined=fx_mem2lo --undefined=fx_page \
	--undefined=fx_soundId --undefined=fx_bgmPause --undefined=fx_bgmResume
powerpc-eabi-objcopy -O binary "$OUT/fx.elf" "$OUT/fx.bin"
powerpc-eabi-nm "$OUT/fx.elf" | grep -E " T (fx_|__fx_end)| [A-Za-z] __fx_end" > "$OUT/fx.syms" || true
powerpc-eabi-nm "$OUT/fx.elf" | grep __fx_end >> "$OUT/fx.syms"
# The channel owns r2 and r13 (small data); this code must not touch them.
if powerpc-eabi-objdump -d "$OUT/fx.elf" | grep -E "\b(r2|r13)\b" | grep -vE "^\s*$"; then echo "uses r2/r13" >&2; exit 1; fi
ls -l "$OUT/fx.bin"
cat "$OUT/fx.syms"
