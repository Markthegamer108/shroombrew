/* Special-day music for the Wii Shop Channel.

   The shop starts its music once per session by label: the frame after a
   page calls snd.playBGM(), it asks the sound archive for WIPL_BGM_SHOP's
   number and starts that sequence on PLAYER_BGM. bgm_brsar.py adds one more
   sound to the archive, a wave sound on the same player that loops a mono
   PCM16 buffer. When a page has armed a song ("M|name") before that moment,
   fx_soundId hands the shop that sound's number instead and points its wave
   at the ring buffer here (kept in MEM2 by fx_mem2lo).

   The page fetches the song from the server in pieces and passes them in
   ("A|sample|base64"). Where the shop's player is in the ring is worked out
   from the clock: the music starts when fx_soundId answers, stands still
   while the shop pauses it (the HOME Menu; pauseOnBGM/pauseOffBGM are
   hooked) and otherwise runs at BGM_RATE. Samples are numbered from the
   start of the music; sample s lives at ring[s % BGM_RING]. If the page
   falls behind (another page loading, an error page), silence is written
   ahead of the player instead of letting it replay old sound.

   Queries (shop.setWallpaper("?X") returns a number):
     ?V  3: this channel plays special-day music
     ?N  the next sample the ring wants
     ?P  the sample being played now
     ?R  how far ahead of ?P the ring takes samples
     ?T  the armed song's name hash (0: none)
     ?S  1 once the special-day music has started, -1 if the shop's own did
     ?F  samples per second
     ?O  the sample the song began at (-1: not yet); "O|n" sets it once, so
         every page of the session asks the server for the same song time
   Commands: "M|name" arms a song (answers 1 if that song is the armed one),
   "A|sample|base64" adds samples (answers ?N). */

#include "bgm.h"

typedef unsigned char u8;
typedef signed short s16;
typedef unsigned short u16;
typedef signed int s32;
typedef unsigned int u32;
typedef unsigned long long u64;

u32 ConvertLabelStringToSoundId(void *archive, const char *label);
void BgmHandlePause(void *handle, int pause, int frames);
void DCFlushRange(const void *p, u32 n);
void *memset(void *d, int c, unsigned long n);

#ifndef BGM_SELFTEST
#define BGM_SELFTEST 0 /* build.sh --bgm-test: armed from the start, the ring holds a 440 Hz tone */
#endif
#define TB_HZ 60750000u /* bus clock / 4 */
/* The DSP mixes at 32 kHz and steps through the wave by a 16.16 ratio that
   nw4r truncates (22050 Hz: 45158/65536 instead of 45158.4), so the ring is
   read at 22049.80 samples a second; the clock follows that. */
#define AX_RATE 32000u
#define SRC_RATIO ((u32)(((u64)BGM_RATE << 16) / AX_RATE))
#define K_SAMP ((u32)((((u64)SRC_RATIO * AX_RATE) << 16) / TB_HZ))
#define RING_BYTES (BGM_RING * 2)
#define SAFETY BGM_RATE /* never write within 1 s of what the player may still read */
#define MEMARCHIVE_DATA 264 /* nw4r::snd::MemorySoundArchive: the archive in memory */

static u8 *ring;
static int armed, started, shopStarted, paused, originSet;
static u32 armHash, basePos, filled, origin;
static u64 baseTB;

static u64 timebase(void) {
	u32 hi, lo, hi2;
	do {
		__asm__ volatile("mftbu %0" : "=r"(hi));
		__asm__ volatile("mftb %0" : "=r"(lo));
		__asm__ volatile("mftbu %0" : "=r"(hi2));
	} while (hi != hi2);
	return ((u64)hi << 32) | lo;
}

static u32 mulhi(u32 a, u32 b) {
	u32 r;
	__asm__("mulhwu %0,%1,%2" : "=r"(r) : "r"(a), "r"(b));
	return r;
}

static u32 pos(void) {
	u64 t;
	if (!started) return 0;
	if (paused) return basePos;
	t = timebase() - baseTB;
	return basePos + (u32)(t >> 32) * K_SAMP + mulhi((u32)t, K_SAMP);
}

static int before(u32 a, u32 b) { return (s32)(a - b) < 0; }

static void flush(u32 from, u32 n) {
	u32 o = (from * 2) & (RING_BYTES - 1), len = n * 2;
	if (o + len > RING_BYTES) {
		DCFlushRange(ring + o, RING_BYTES - o);
		DCFlushRange(ring, o + len - RING_BYTES);
	} else
		DCFlushRange(ring + o, len);
}

static void silence(u32 from, u32 to) {
	u32 o, n;
	if (!before(from, to)) return;
	n = to - from;
	if (n > BGM_RING) n = BGM_RING;
	o = (from * 2) & (RING_BYTES - 1);
	if (o + n * 2 > RING_BYTES) {
		memset(ring + o, 0, RING_BYTES - o);
		memset(ring, 0, o + n * 2 - RING_BYTES);
	} else
		memset(ring + o, 0, n * 2);
	flush(from, n);
}

static u32 next(void) {
	u32 p = pos(), n = filled;
	if (before(n, p + BGM_RATE / 8)) n = started ? p + BGM_RATE / 8 : filled;
	return n;
}

/* called every frame (fx_overlays) */
void bgm_tick(void) {
	u32 p;
	if (!started || !ring || BGM_SELFTEST) return;
	p = pos();
	if (before(filled, p + BGM_RATE / 4)) {
		u32 from = before(filled, p) ? p : filled, to = p + BGM_RATE / 2;
		silence(from, to);
		filled = to;
	}
}

static u32 hash(const char *s) {
	u32 h = 2166136261u;
	while (*s) h = (h ^ (u8)*s++) * 16777619u;
	return h ? h : 1;
}

static int b64(int c) {
	if (c >= 'A' && c <= 'Z') return c - 'A';
	if (c >= 'a' && c <= 'z') return c - 'a' + 26;
	if (c >= '0' && c <= '9') return c - '0' + 52;
	if (c == '+' || c == '-') return 62;
	if (c == '/' || c == '_') return 63;
	return -1;
}

/* "A|start|base64": samples from start on (big-endian PCM16, as the ring) */
static u32 add(const char *s) {
	u32 start = 0, n, lo, hi, p, i, k, acc = 0, byte = 0;
	int bits = 0, v;
	const char *d;
	while (*s >= '0' && *s <= '9') start = start * 10 + (u32)(*s++ - '0');
	if (*s++ != '|' || !ring) return next();
	for (d = s, n = 0; *d; d++) if (b64(*d) >= 0) n++;
	n = n * 6 / 16; /* whole samples */
	p = pos();
	lo = before(start, p) ? p : start;
	hi = start + n;
	if (before(p + BGM_RING - SAFETY, hi)) hi = p + BGM_RING - SAFETY;
	if (!before(lo, hi)) return next();
	if (before(filled, lo)) silence(before(filled, p) ? p : filled, lo);
	/* decode, keeping only the samples in [lo, hi) */
	k = (lo - start) * 2; /* bytes to skip */
	for (d = s, i = 0; *d && i < (hi - start) * 2; d++) {
		if ((v = b64(*d)) < 0) continue;
		acc = (acc << 6) | (u32)v;
		bits += 6;
		if (bits >= 8) {
			bits -= 8;
			byte = (acc >> bits) & 0xFF;
			if (i >= k) ring[((start * 2) + i) & (RING_BYTES - 1)] = (u8)byte;
			i++;
		}
	}
	flush(lo, hi - lo);
	if (before(filled, hi)) filled = hi;
	return next();
}

int bgm_command(const char *q, double *out) {
	if (q[0] == '?' && q[1] && !q[2]) {
		switch (q[1]) {
		case 'V': *out = 3; return 1;
		case 'N': *out = (double)next(); return 1;
		case 'P': *out = (double)pos(); return 1;
		case 'R': *out = (double)(BGM_RING - SAFETY); return 1;
		case 'T': *out = (double)(armed ? armHash : 0); return 1;
		case 'S': *out = started ? 1 : shopStarted ? -1 : 0; return 1;
		case 'F': *out = BGM_RATE; return 1;
		case 'O': *out = originSet ? (double)origin : -1; return 1;
		}
		return 0;
	}
	if (q[0] == 'M' && q[1] == '|') {
		u32 h = hash(q + 2);
		if (!armed && !started && !shopStarted && ring && q[2]) { armed = 1; armHash = h; }
		*out = armed && armHash == h ? 1 : 0;
		return 1;
	}
	if (q[0] == 'O' && q[1] == '|') {
		u32 v = 0;
		const char *d = q + 2;
		while (*d >= '0' && *d <= '9') v = v * 10 + (u32)(*d++ - '0');
		if (!originSet && armed) { origin = v; originSet = 1; }
		*out = originSet ? (double)origin : -1;
		return 1;
	}
	if (q[0] == 'A' && q[1] == '|') {
		*out = (double)add(q + 2);
		return 1;
	}
	return 0;
}

/* The shop asks for a sound's number by label; the music's is swapped. */
u32 fx_soundId(void *archive, const char *label) {
	static const char shop[] = "WIPL_BGM_SHOP";
	const char *a = label, *b = shop;
	while (*a && *a == *b) a++, b++;
	if (!started && *a == 0 && *b == 0) {
		u8 *ar = archive ? *(u8 **)((u8 *)archive + MEMARCHIVE_DATA) : 0;
		if ((armed || BGM_SELFTEST) && ring && ar && ar[0] == 'R' && ar[1] == 'S' && ar[2] == 'A' && ar[3] == 'R' &&
		    *(u32 *)(ar + 8) > BGM_WAVEINFO + 0x20) {
			u8 *wi = ar + BGM_WAVEINFO;
			if (wi[-8] == 'I' && wi[-7] == 'N' && wi[-6] == 'F' && wi[-5] == 'O' && wi[0] == 1) {
#if !BGM_TEST_TONE
				wi[6] = 1; /* data location: an address */
				*(u32 *)(wi + 0x14) = (u32)ring;
#endif
				started = 1; paused = 0; basePos = 0; baseTB = timebase();
				return BGM_SOUND;
			}
		}
		shopStarted = 1;
	}
	return ConvertLabelStringToSoundId(archive, label);
}

void fx_bgmPause(void *handle, int pause, int frames) {
	/* the sound fades out over `frames` video frames before it stops, and
	   plays on meanwhile */
	if (started && !paused) { basePos = pos() + (u32)frames * (BGM_RATE / 60); paused = 1; }
	BgmHandlePause(handle, pause, frames);
}

void fx_bgmResume(void *handle, int pause, int frames) {
	if (started && paused) { baseTB = timebase(); paused = 0; }
	BgmHandlePause(handle, pause, frames);
}

/* fx_mem2lo: the ring goes after the frame-copy buffer */
u8 *bgm_reserve(u8 *lo) {
	ring = lo;
	memset(ring, 0, RING_BYTES);
#if BGM_SELFTEST
	{
		u32 i;
		for (i = 0; i < BGM_RING; i++) ((s16 *)ring)[i] = (s16)(((i * 880u / BGM_RATE) & 1) ? 6000 : -6000);
	}
#endif
	DCFlushRange(ring, RING_BYTES);
	return lo + RING_BYTES;
}
