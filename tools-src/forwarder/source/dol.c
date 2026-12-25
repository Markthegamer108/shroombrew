/*
 * Loading a program (DOL or ELF) and handing control to it.
 *
 * The hard part: the program being started will overwrite the memory this
 * forwarder is running from. So the final copy-and-jump is done by a small stub
 * that is copied to STUB_ADDR first. The stub must therefore be position
 * independent: no libc calls, no globals, only register work and relative
 * branches.
 */
#include <gccore.h>
#include <ogc/cache.h>
#include <ogc/machine/processor.h>
#include <string.h>

#include "dol.h"

/* ---- the stub: runs from STUB_ADDR, interrupts off -------------------------- */

typedef void (*stub_fn)(const load_plan *plan);

__attribute__((noinline, noreturn)) void sb_stub(const load_plan *plan) {
	u32 i, n, k;

	for (i = 0; i < plan->count; i++) {
		volatile u8 *dst = (volatile u8 *)plan->p[i].dst, *src = (volatile u8 *)plan->p[i].src;
		u32 size = plan->p[i].size, all = size + plan->p[i].clear;
		for (n = 0; n < size; n++) dst[n] = src[n];
		for (; n < all; n++) dst[n] = 0;
		/* make the new code visible to the instruction fetcher */
		for (k = 0; k < all + 32; k += 32) {
			__asm__ volatile("dcbst 0,%0 ; sync ; icbi 0,%0" ::"r"((u32)dst + k));
		}
	}

	/* libogc points __system_argv at a struct just past the "_arg" marker in
	 * the program's startup code, which a loader is expected to fill in. The
	 * classic Homebrew Channel block at 0x80001800 is filled in already; put
	 * the same struct where this program looks for it. */
	{
		volatile u32 *e = (volatile u32 *)plan->entry, *s = (volatile u32 *)0x80001800u;
		u32 k2;
		for (k2 = 0; k2 < 16; k2++) {
			if (e[k2] == 0x5f617267u) {
				volatile u32 *a = e + k2 + 1; /* magic, command line, length, argc, argv, endARGV */
				if (a[0] == 0 && a[1] == 0 && a[2] == 0 && a[3] == 0 && a[4] == 0 && a[5] == 0) {
					a[0] = s[0];
					a[1] = s[1];
					a[2] = s[2];
					a[3] = s[3];
					a[4] = s[4];
					a[5] = s[5];
					__asm__ volatile("dcbst 0,%0 ; dcbst 0,%1 ; sync" ::"r"(a), "r"(a + 5));
					break;
				}
			}
		}
	}

	{
		u32 entry = plan->entry;
		__asm__ volatile("sync ; isync");
		((void (*)(void))entry)();
	}
	for (;;) {}
}

/* Marks where the stub ends. Must stay directly after sb_stub (built with -fno-toplevel-reorder). */
__attribute__((noinline)) void sb_stub_end(void) { __asm__ volatile("nop"); }

/* ---- reading the program ----------------------------------------------------- */

static int in_ram(u32 a, u32 n) {
	return a + n >= a && ((a >= 0x80000000u && a + n <= 0x81800000u) || (a >= 0x90000000u && a + n <= 0x94000000u));
}

static int overlaps(u32 a, u32 n, u32 lo, u32 hi) { return n && a < hi && a + n > lo; }

/* How much of [a, a+n) may be cleared. Some programs (MPlayer CE) declare one
 * block from MEM1 up into MEM2; their own start code clears what they use, so
 * stopping at the end of the memory or at the stub is enough. */
static u32 clearable(u32 a, u32 n, u32 keepLo, u32 keepHi) {
	u32 end = a < 0x81800000u ? 0x81800000u : 0x94000000u;
	if (a < 0x80000000u || a >= end) return 0;
	if (n > end - a) n = end - a;
	if (overlaps(a, n, STUB_ADDR, STUB_END)) n = a < STUB_ADDR ? STUB_ADDR - a : 0;
	if (overlaps(a, n, keepLo, keepHi)) n = a < keepLo ? keepLo - a : 0;
	return n;
}

static int add_piece(load_plan *plan, u32 src, u32 dst, u32 size, u32 clear, u32 keepLo, u32 keepHi) {
	piece *p;
	if (!size && !clear) return 1;
	if (plan->count >= MAX_PIECES || !in_ram(dst, size)) return 0;
	/* neither the stub nor the parked file may be overwritten while they are in use */
	if (overlaps(dst, size, STUB_ADDR, STUB_END) || overlaps(dst, size, keepLo, keepHi)) return 0;
	p = &plan->p[plan->count++];
	p->src = src;
	p->dst = dst;
	p->size = size;
	p->clear = clear ? clearable(dst + size, clear, keepLo, keepHi) : 0;
	return 1;
}

static int plan_dol(const u8 *file, u32 fileSize, load_plan *plan) {
	const dol_header *h = (const dol_header *)file;
	u32 i, lo = (u32)file, hi = lo + fileSize;
	if (fileSize < sizeof(dol_header)) return 0;
	/* The memory to clear goes first: in many DOLs sections lie inside it. */
	if (h->bssSize) {
		piece *p = &plan->p[plan->count++];
		p->src = 0;
		p->dst = h->bssAddr;
		p->size = 0;
		p->clear = clearable(h->bssAddr, h->bssSize, lo, hi);
	}
	for (i = 0; i < DOL_TEXT + DOL_DATA; i++) {
		u32 off, addr, size;
		if (i < DOL_TEXT) { off = h->textOffset[i]; addr = h->textAddr[i]; size = h->textSize[i]; }
		else { off = h->dataOffset[i - DOL_TEXT]; addr = h->dataAddr[i - DOL_TEXT]; size = h->dataSize[i - DOL_TEXT]; }
		if (!size) continue;
		if (off < sizeof(dol_header) || off > fileSize || size > fileSize - off) return 0;
		if (!add_piece(plan, lo + off, addr, size, 0, lo, hi)) return 0;
	}
	plan->entry = h->entry;
	return 1;
}

static int plan_elf(const u8 *file, u32 fileSize, load_plan *plan) {
	const u8 *ph;
	u32 lo = (u32)file, hi = lo + fileSize, phoff, i;
	u16 phentsize, phnum;
	/* 32-bit, big-endian, executable, PowerPC */
	if (fileSize < 52 || file[4] != 1 || file[5] != 2 || *(const u16 *)(file + 16) != 2 || *(const u16 *)(file + 18) != 20) return 0;
	phoff = *(const u32 *)(file + 28);
	phentsize = *(const u16 *)(file + 42);
	phnum = *(const u16 *)(file + 44);
	if (phentsize < 32 || phoff > fileSize || (u32)phentsize * phnum > fileSize - phoff) return 0;
	for (i = 0, ph = file + phoff; i < phnum; i++, ph += phentsize) {
		const u32 *p = (const u32 *)ph; /* type, offset, vaddr, paddr, filesz, memsz */
		if (p[0] != 1 || !p[5]) continue; /* PT_LOAD only */
		if (p[4] > p[5] || p[1] > fileSize || p[4] > fileSize - p[1]) return 0;
		if (!add_piece(plan, lo + p[1], (p[3] & 0x3fffffffu) | 0x80000000u, p[4], p[5] - p[4], lo, hi)) return 0;
	}
	plan->entry = (*(const u32 *)(file + 24) & 0x3fffffffu) | 0x80000000u;
	return 1;
}

int program_plan(const u8 *file, u32 fileSize, load_plan *plan) {
	u32 i;
	memset(plan, 0, sizeof(*plan));
	if (fileSize < 52) return 0;
	if (!(memcmp(file, "\177ELF", 4) == 0 ? plan_elf(file, fileSize, plan) : plan_dol(file, fileSize, plan))) return 0;
	for (i = 0; i < plan->count; i++)
		if (plan->p[i].size && plan->entry >= plan->p[i].dst && plan->entry < plan->p[i].dst + plan->p[i].size) return 1;
	return 0; /* nothing was loaded where the program starts */
}

/* ---- starting it --------------------------------------------------------------- */

/* Homebrew Channel convention: a record at 0x80001800 that tells the program
 * its own path, which most apps use to find their data files, and the options
 * from meta.xml. The list and the text follow the record. */
void program_set_argv(int argc, const char *const *argv) {
	volatile u32 *a = (volatile u32 *)0x80001800;
	char **vec = (char **)0x80001840;
	char *str = (char *)0x80001900, *end = (char *)0x80002f00, *s = str;
	int i, n = 0;

	memset((void *)0x80001800, 0, 0x1700);
	for (i = 0; i < argc && i < 40; i++) {
		size_t len = strlen(argv[i]) + 1;
		if (s + len > end) break;
		memcpy(s, argv[i], len);
		vec[n++] = s;
		s += len;
	}
	a[0] = 0x5f617267;           /* argvMagic */
	a[1] = (u32)str;             /* commandLine */
	a[2] = (u32)(s - str);       /* length */
	a[3] = (u32)n;               /* argc */
	a[4] = (u32)vec;             /* argv */
	a[5] = (u32)(vec + n);       /* endARGV */
	DCFlushRange((void *)0x80001800, 0x1700);
}

void program_launch(const load_plan *plan) {
	size_t stubLen = (size_t)((u8 *)sb_stub_end - (u8 *)sb_stub);
	load_plan *copy = (load_plan *)(STUB_ADDR + 0x8000);
	u32 level;

	_CPU_ISR_Disable(level);
	(void)level;

	memcpy((void *)STUB_ADDR, (void *)sb_stub, stubLen);
	memcpy(copy, plan, sizeof(*plan));
	DCFlushRange((void *)STUB_ADDR, stubLen + 32);
	ICInvalidateRange((void *)STUB_ADDR, stubLen + 32);

	/* Jump to the relocated stub on a stack that lives next to it, because the
	 * stack we are on sits in memory the program is about to overwrite. */
	__asm__ volatile(
		"mr 3,%0 ; mr 12,%1 ;"
		"lis 1,0x8179 ; subi 1,1,16 ;"
		"mtctr 12 ; bctr"
		:: "r"(copy), "r"(STUB_ADDR) : "r3", "r12", "memory");
	for (;;) {}
}
