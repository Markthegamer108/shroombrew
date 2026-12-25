#ifndef SHROOMBREW_DOL_H
#define SHROOMBREW_DOL_H

#include <gctypes.h>

#define DOL_TEXT 7
#define DOL_DATA 11

/* The 0x100-byte header of a DOL executable (all fields big-endian). */
typedef struct {
	u32 textOffset[DOL_TEXT];
	u32 dataOffset[DOL_DATA];
	u32 textAddr[DOL_TEXT];
	u32 dataAddr[DOL_DATA];
	u32 textSize[DOL_TEXT];
	u32 dataSize[DOL_DATA];
	u32 bssAddr;
	u32 bssSize;
	u32 entry;
	u32 pad[7];
} dol_header;

/* Where the position-independent stub runs from. Programs load low in MEM1, so
 * this sits near the top, clear of everything a normal program touches. The
 * copy list and the stub's stack live in the same 64 KB. */
#define STUB_ADDR 0x81780000u
#define STUB_END (STUB_ADDR + 0x10000u)

/* What the stub does: copy these pieces, clear the tails, jump to entry. */
#define MAX_PIECES 40
typedef struct {
	u32 src, dst, size, clear; /* clear: bytes to zero after the copied ones */
} piece;
typedef struct {
	u32 entry, count;
	piece p[MAX_PIECES];
} load_plan;

/* Reads a DOL or an ELF at file (fileSize bytes, which stay in place until the
 * program starts) into plan. Returns 0 when it is not a program we can start. */
int program_plan(const u8 *file, u32 fileSize, load_plan *plan);

/* argv[0] is the program's own path; more come from meta.xml. */
void program_set_argv(int argc, const char *const *argv);
void program_launch(const load_plan *plan) __attribute__((noreturn));

#endif
