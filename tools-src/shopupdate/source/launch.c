/* The copying is done by a small piece of code moved to the top of memory first,
 * because the new program loads over this one. It must stand alone: no calls, no
 * globals. It ends as the system does: address translation off, at 0x3400. */
#include <gccore.h>
#include <ogc/cache.h>
#include <ogc/machine/processor.h>
#include <malloc.h>
#include <string.h>
#include "dol.h"
#include "launch.h"

__attribute__((noinline, noreturn)) void sb_stub(const load_plan *plan) {
	u32 i, n, k;
	for (i = 0; i < plan->count; i++) {
		volatile u8 *dst = (volatile u8 *)plan->p[i].dst, *src = (volatile u8 *)plan->p[i].src;
		u32 size = plan->p[i].size;
		if (src) for (n = 0; n < size; n++) dst[n] = src[n];
		else for (n = 0; n < size; n++) dst[n] = 0;
		for (k = 0; k < size + 32; k += 32) __asm__ volatile("dcbf 0,%0 ; sync ; icbi 0,%0" ::"r"((u32)dst + k));
	}
	__asm__ volatile("sync ; isync ; mtsrr0 %0 ; mfmsr 3 ; rlwinm 3,3,0,28,25 ; rlwinm 3,3,0,17,15 ; mtsrr1 3 ; rfi" ::"r"(plan->entry) : "r3");
	for (;;) {}
}
__attribute__((noinline)) void sb_stub_end(void) { __asm__ volatile("nop"); }

void launch_content(int index) {
	static load_plan plan;
	const dol_header *h;
	load_plan *copy = (load_plan *)(STUB_ADDR + 0x8000);
	u32 size, i, level, len = (u32)sb_stub_end - (u32)sb_stub;
	u8 *file;
	s32 fd = ES_OpenContent(index);
	if (fd < 0) return;
	size = ES_SeekContent(fd, 0, 2);
	ES_SeekContent(fd, 0, 0);
	if ((s32)size < 256 || size > 8 << 20 || (u32)SYS_GetArena2Hi() - (u32)SYS_GetArena2Lo() < size + 64) { ES_CloseContent(fd); return; }
	file = (u8 *)(((u32)SYS_GetArena2Hi() - size - 32) & ~31);
	i = ES_ReadContent(fd, file, size);
	ES_CloseContent(fd);
	if (i != size) return;
	h = (const dol_header *)file;
	plan.p[plan.count++] = (piece){0, h->bssAddr, h->bssSize, 0};
	for (i = 0; i < DOL_TEXT + DOL_DATA; i++) {
		u32 off = i < DOL_TEXT ? h->textOffset[i] : h->dataOffset[i - DOL_TEXT], n = i < DOL_TEXT ? h->textSize[i] : h->dataSize[i - DOL_TEXT];
		u32 to = i < DOL_TEXT ? h->textAddr[i] : h->dataAddr[i - DOL_TEXT];
		if (!n) continue;
		if (off > size || n > size - off || to < 0x80003000 || to + n > STUB_ADDR) return;
		plan.p[plan.count++] = (piece){(u32)file + off, to, n, 0};
	}
	plan.entry = h->entry & 0x3fffffff;

	SYS_ResetSystem(SYS_SHUTDOWN, 0, 0);
	_CPU_ISR_Disable(level);
	(void)level;
	memcpy((void *)STUB_ADDR, (void *)sb_stub, len);
	memcpy(copy, &plan, sizeof(plan));
	DCFlushRange((void *)STUB_ADDR, len + 32);
	ICInvalidateRange((void *)STUB_ADDR, len + 32);
	__asm__ volatile("mr 3,%0 ; mr 12,%1 ; lis 1,0x8179 ; subi 1,1,16 ; mtctr 12 ; bctr" ::"r"(copy), "r"(STUB_ADDR) : "r3", "r12", "memory");
	for (;;) {}
}
