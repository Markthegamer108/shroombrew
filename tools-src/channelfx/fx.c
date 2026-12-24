/* Shroombrew special days, drawn by the Wii Shop Channel itself.

   shop/fx.js's looks are CSS the channel's Opera 9.30 can't show (filters,
   transforms, overlays above the page and across the whole TV). The channel
   draws the browser page as a texture (ipl::scene::Setting::draw), so this
   code, patched into the channel by patch_dol.py, draws the page and the
   overlays the way the browser would, across the whole screen including the
   widescreen margins:

     - each CSS filter function is a colour matrix in sRGB, clamped after each
       step as Chrome does: per-channel steps run in the same GPU pass, each
       further cross-channel step gets its own pass (the frame buffer region
       is copied back to a texture and filtered again);
     - the page transform (rotate/skew/scale/translate) moves the page's quad;
     - the vignette, bars and fx.js's canvas drawing are drawn on top, over
       the whole screen.

   The page script sends what to draw as strings through shop.setWallpaper();
   numbers still pick the wallpaper as before. A string call returns the
   screen width (608 on 4:3, 832 on 16:9), so the page knows both that this
   channel can do it and how wide the screen is. Formats are in parse().
   Build: build.sh. No libc; channel functions are linked by address (fx.ld). */

typedef unsigned char u8;
typedef signed short s16;
typedef unsigned short u16;
typedef signed int s32;
typedef unsigned int u32;
typedef float f32;

typedef struct { f32 l, t, r, b; } Rect;
typedef struct { u32 d[8]; } GXTexObj;
typedef struct { u8 r, g, b, a; } GXColor;
typedef struct { s32 type, pad; union { double num; const char *str; } v; } JSVal;

/* ---- channel functions (addresses in fx.ld) ---------------------------------- */
void GXClearVtxDesc(void);
void GXInvalidateVtxCache(void);
void GXInvalidateTexAll(void);
void GXSetVtxDesc(int attr, int type);
void GXSetVtxAttrFmt(int fmt, int attr, int cnt, int type, int frac);
void GXSetNumChans(int n);
void GXSetChanCtrl(int chan, int enable, int amb, int mat, int lights, int diff, int attn);
void GXSetNumTexGens(int n);
void GXSetTexCoordGen2(int dst, int type, int src, int mtx, int norm, int ptmtx);
void GXSetNumIndStages(int n);
void GXSetNumTevStages(int n);
void GXSetTevDirect(int stage);
void GXSetTevColorIn(int stage, int a, int b, int c, int d);
void GXSetTevAlphaIn(int stage, int a, int b, int c, int d);
void GXSetTevColorOp(int stage, int op, int bias, int scale, int clamp, int out);
void GXSetTevAlphaOp(int stage, int op, int bias, int scale, int clamp, int out);
void GXSetTevOrder(int stage, int coord, int map, int color);
void GXSetTevKColor(int id, const GXColor *c);
void GXSetTevKColorSel(int stage, int sel);
void GXSetTevKAlphaSel(int stage, int sel);
void GXSetTevColor(int id, const GXColor *c);
void GXSetTevSwapMode(int stage, int ras, int tex);
void GXSetTevSwapModeTable(int table, int r, int g, int b, int a);
void GXSetBlendMode(int type, int src, int dst, int op);
void GXSetZMode(int enable, int func, int update);
void GXSetAlphaCompare(int c0, int r0, int op, int c1, int r1);
void GXSetCullMode(int mode);
void GXSetClipMode(int mode);
void GXSetColorUpdate(int on);
void GXSetAlphaUpdate(int on);
void GXLoadTexObj(GXTexObj *o, int map);
void GXInitTexObj(GXTexObj *o, const void *img, int w, int h, int fmt, int ws, int wt, int mip);
void GXInitTexObjLOD(GXTexObj *o, int minf, int magf, f32 minlod, f32 maxlod, f32 bias, int clamp, int edge, int aniso);
void GXBegin(int prim, int fmt, int n);
void GXSetTexCopySrc(int x, int y, int w, int h);
void GXSetTexCopyDst(int w, int h, int fmt, int mip);
void GXCopyTex(void *dst, int clear);
void GXPixModeSync(void);
void GXGetViewportv(f32 *vp);
void GXGetProjectionv(f32 *p);
void DCFlushRange(const void *p, u32 n);
int SCGetAspectRatio(void);
void getProjectionRect4x3(Rect *r);
void getProjectionRect16x9(Rect *r);
void *GetBrowser(void);
u8 *GetWindow(void *browser, int n);
void drawTexture(const Rect *r, const GXTexObj *t, const GXColor *c, int tcmax);
u8 *OSGetMEM2ArenaLo(void);
void DCInvalidateRange(const void *p, u32 n);
void GXSetCopyFilter(int aa, const u8 *pattern, int vf, const u8 *vfilter);
int OSDisableInterrupts(void);
int OSRestoreInterrupts(int level);
/* bgm.c */
int bgm_command(const char *q, double *out);
void bgm_tick(void);
u8 *bgm_reserve(u8 *lo);

/* The compiler may call these for struct copies; there is no libc here. */
void *memcpy(void *d, const void *s, unsigned long n) { u8 *a = d; const u8 *b = s; while (n--) *a++ = *b++; return d; }
void *memset(void *d, int c, unsigned long n) { u8 *a = d; while (n--) *a++ = (u8)c; return d; }

#define FIFO (*(volatile union { f32 f; u32 u; u8 b; } *)0xCC008000)
#define ZDEPTH (*(const f32 *)0x80361610) /* the depth drawTexture uses */

enum { CC_CPREV = 0, CC_C0 = 2, CC_TEXC = 8, CC_TEXA = 9, CC_RASC = 10, CC_KONST = 14, CC_ZERO = 15 };
enum { CA_APREV = 0, CA_TEXA = 4, CA_RASA = 5, CA_KONST = 6, CA_ZERO = 7 };
enum { VA_POS = 9, VA_CLR0 = 11, VA_TEX0 = 13, FMT = 7, QUADS = 0x80 };

/* ---- what the page asked for ------------------------------------------------- */
/* Fixed point: matrix entries and offsets in 1/4096; positions in 1/16 px. */
#define MAXPASS 4
#define MAXDIAG 3
typedef struct { s32 m[9], o[3]; int nd; s32 dk[MAXDIAG], doff[MAXDIAG]; } Pass;
typedef struct { int n; Pass p[MAXPASS]; } Filter;
typedef struct { s16 x0, y0, x1, y1; u32 c0, c1; } Bar;
#define MAXBAR 48
typedef struct {
	Filter all, page;    /* html{filter} (everything) and the page's own */
	int hasTf; s32 tf[6]; /* page transform: a b c d (1/4096), e f (1/16 px) */
	u32 vig; s32 vstart; /* vignette colour RGBA, start (1/4096) */
	int nbar; Bar bar[MAXBAR];
} Look;
typedef struct { u8 tex, frame; s16 cx, cy, w, h, rot; u32 rgba; } Sprite; /* rot 1/1000 rad */
#define MAXSPR 192
typedef struct { int n; Sprite s[MAXSPR]; } Sprites;

/* Three buffers each: the page's thread writes one, the drawing reads another.
   Choosing a buffer and taking the newest happen with interrupts off, so a
   thread switch can't put both on the same buffer. */
static Look looks[3];
static Sprites sprs[3];
static volatile int lookFront = -1, lookRead = -1, sprFront = -1, sprRead = -1;
static volatile u32 lookSeq, sprSeq;
static u32 frame, lookSeen, lookAt;

static int pick(volatile int *front, volatile int *reading) {
	int i, b = 0, lv = OSDisableInterrupts();
	for (i = 0; i < 3; i++) if (i != *front && i != *reading) { b = i; break; }
	OSRestoreInterrupts(lv);
	return b;
}
static int take(volatile int *front, volatile int *reading) {
	int lv = OSDisableInterrupts(), b = *front;
	*reading = b;
	OSRestoreInterrupts(lv);
	return b;
}

static const char *num(const char *s, s32 *out) {
	s32 v = 0; int neg = 0;
	if (*s == '-') { neg = 1; s++; }
	while (*s >= '0' && *s <= '9') v = v * 10 + (*s++ - '0');
	*out = neg ? -v : v;
	return *s == ',' ? s + 1 : s;
}
static const char *hex(const char *s, u32 *out) {
	u32 v = 0; int i;
	for (i = 0; i < 8; i++, s++) {
		int c = *s, d = c >= '0' && c <= '9' ? c - '0' : (c | 32) >= 'a' && (c | 32) <= 'f' ? (c | 32) - 'a' + 10 : -1;
		if (d < 0) break;
		v = (v << 4) | (u32)d;
	}
	*out = v;
	return *s == ',' ? s + 1 : s;
}
static const char *nextRec(const char *s) { while (*s && *s != ';') s++; return *s ? s + 1 : s; }

/* "L|" look:  M,g|p,m0..m8,o0..o2   a pass (matrix, offset) for all / the page
               D,g|p,k,off           a per-channel step after the last pass
               T,a,b,c,d,e,f         page transform
               V,rrggbbaa,start      vignette
               B,x0,y0,x1,y1,rrggbbaa,rrggbbaa  bar with a vertical gradient
   "P|" particles: S,tex,frame,cx,cy,w,h,rot,rrggbbaa  (tex d/q/n/c)
   Empty "L|" or "P|" clears it. */
static void parse(const char *s) {
	s32 v; int i;
	if (s[0] == 'L' && s[1] == '|') {
		int b = pick(&lookFront, &lookRead);
		Look *L = &looks[b];
		L->all.n = L->page.n = 0; L->hasTf = 0; L->vig = 0; L->nbar = 0;
		for (s += 2; *s; s = nextRec(s)) {
			char c = *s;
			if (s[1] != ',') continue;
			if (c == 'M' || c == 'D') {
				Filter *f = s[2] == 'p' ? &L->page : &L->all;
				const char *p = s + 4;
				if (c == 'M') {
					Pass *ps;
					if (f->n >= MAXPASS) continue;
					ps = &f->p[f->n++];
					for (i = 0; i < 9; i++) p = num(p, &ps->m[i]);
					for (i = 0; i < 3; i++) p = num(p, &ps->o[i]);
					ps->nd = 0;
				} else if (f->n && f->p[f->n - 1].nd < MAXDIAG) {
					Pass *ps = &f->p[f->n - 1];
					p = num(p, &ps->dk[ps->nd]);
					num(p, &ps->doff[ps->nd]);
					ps->nd++;
				}
			} else if (c == 'T') {
				const char *p = s + 2;
				for (i = 0; i < 6; i++) p = num(p, &L->tf[i]);
				L->hasTf = 1;
			} else if (c == 'V') {
				const char *p = hex(s + 2, &L->vig);
				num(p, &L->vstart);
			} else if (c == 'B' && L->nbar < MAXBAR) {
				Bar *br = &L->bar[L->nbar++];
				const char *p = s + 2;
				p = num(p, &v); br->x0 = v; p = num(p, &v); br->y0 = v;
				p = num(p, &v); br->x1 = v; p = num(p, &v); br->y1 = v;
				p = hex(p, &br->c0); hex(p, &br->c1);
			}
		}
		lookFront = b; lookSeq++;
	} else if (s[0] == 'P' && s[1] == '|') {
		int b = pick(&sprFront, &sprRead);
		Sprites *P = &sprs[b];
		P->n = 0;
		for (s += 2; *s && P->n < MAXSPR; s = nextRec(s)) {
			Sprite *sp;
			const char *p;
			if (s[0] != 'S' || s[1] != ',') continue;
			sp = &P->s[P->n++];
			sp->tex = (u8)s[2];
			p = num(s + 4, &v); sp->frame = v;
			p = num(p, &v); sp->cx = v; p = num(p, &v); sp->cy = v;
			p = num(p, &v); sp->w = v; p = num(p, &v); sp->h = v;
			p = num(p, &v); sp->rot = v;
			hex(p, &sp->rgba);
		}
		sprFront = b; sprSeq++;
	}
}

#ifdef FX_TEST
/* Test builds (build.sh --test) read the result back: "C" captures the next
   finished frame (after the html filter) into the pass buffer, "Q,x,y" reads
   a pixel of it (screen px) as 0xRRGGBB, "R" lets the filter use the buffer
   again. "D,n" returns what the last copy saw (dbg[]). */
static f32 dbg[16];
#define DBG(i, v) (dbg[i] = (v))
static volatile int capture;
static int capW, capH;
static f32 capS0, capT0, capS1, capT1;
static double pixel(s32 x, s32 y);
#else
#define DBG(i, v) ((void)0)
#endif

/* ---- shop.setWallpaper(n | "string") ------------------------------------------- */
int fx_setWallpaper(void *obj, void *thisObj, int argc, JSVal *args, JSVal *result) {
	if (argc >= 1 && args[0].type == 2) {
		/* the original: the wallpaper for this page */
		s32 n = (s32)args[0].v.num;
		*(s32 *)(GetWindow(GetBrowser(), 0) + 0x254) = n;
		return 17;
	}
	if (argc >= 1 && args[0].type == 1 && args[0].v.str) {
		const char *q = args[0].v.str;
		result->type = 2;
#ifdef FX_TEST
		if (q[0] == 'D' && q[1] == ',') { s32 i; num(q + 2, &i); result->v.num = i >= 0 && i < 16 ? dbg[i] : -1; return 16; }
		if (q[0] == 'C' && q[1] == 0) { capture = 1; result->v.num = 0; return 16; }
		if (q[0] == 'R' && q[1] == 0) { capture = 0; result->v.num = 0; return 16; }
		if (q[0] == 'Q' && q[1] == ',') { s32 x, y; num(num(q + 2, &x), &y); result->v.num = pixel(x, y); return 16; }
#endif
		if (bgm_command(q, &result->v.num)) return 16;
		parse(q);
		result->v.num = SCGetAspectRatio() ? 832.0 : 608.0;
		return 16;
	}
	return 19;
}

/* ---- the current look ------------------------------------------------------------ */
/* A page that stops sending (another page, an error) loses its look after 5 s. */
#define STALE 300
static Look *curLook(void) {
	if (lookFront < 0) return 0;
	if (lookSeq != lookSeen) { lookSeen = lookSeq; lookAt = frame; }
	if (frame - lookAt > STALE) return 0;
	return &looks[take(&lookFront, &lookRead)];
}
static Sprites *curSprites(void) {
	if (sprFront < 0) return 0;
	/* P| is a complete frame, including an intentional empty frame. Keep the
	   last one until the page replaces it; timer throttling must not erase snow. */
	return &sprs[take(&sprFront, &sprRead)];
}

/* ---- the GPU side of a filter pass -------------------------------------------------- */
static int nconst, nscalar, stage, ops[16];
static GXColor kcol[4];
static u8 kalpha[4];

static u8 to8(s32 v4096) { s32 v = (v4096 * 255 + 2048) >> 12; return v < 0 ? 0 : v > 255 ? 255 : (u8)v; }

/* A colour constant for a TEV input: K0..K3, then C0..C2. Returns the input id. */
static int constRGB(s32 r, s32 g, s32 b, int *ksel) {
	GXColor c;
	c.r = to8(r); c.g = to8(g); c.b = to8(b); c.a = 255;
	if (nconst < 4) { kcol[nconst].r = c.r; kcol[nconst].g = c.g; kcol[nconst].b = c.b; *ksel = 0x0C + nconst; nconst++; return CC_KONST; }
	if (nconst < 7) { int i = nconst - 4; GXSetTevColor(i + 1, &c); nconst++; *ksel = -1; return CC_C0 + 2 * i; }
	*ksel = -1;
	return CC_ZERO;
}
/* A scalar constant (all three channels), kept in a konst colour's alpha. */
static int constScalar(s32 v, int *ksel) {
	if (nscalar >= 4) { *ksel = -1; return CC_ZERO; }
	kalpha[nscalar] = to8(v);
	*ksel = 0x1C + nscalar;
	nscalar++;
	return CC_KONST;
}
static void stageCommon(int s, int swap) {
	GXSetTevOrder(s, 0, 0, 0xFF);
	GXSetTevSwapMode(s, 0, swap);
	GXSetTevAlphaIn(s, CA_ZERO, CA_ZERO, CA_ZERO, s == 0 ? CA_TEXA : CA_APREV);
	GXSetTevAlphaOp(s, 0, 0, 0, 1, 0);
	GXSetTevDirect(s);
}
/* out (+/-)= column * texture channel ch, as many stages as the size needs */
static void addColumn(const Pass *p, int ch, int sign) {
	s32 v[3], mx = 0; int i, n, ksel, in;
	for (i = 0; i < 3; i++) { v[i] = p->m[i * 3 + ch] * sign; if (v[i] < 0) v[i] = 0; if (v[i] > mx) mx = v[i]; }
	if (mx < 8) return;
	/* a constant holds at most 1.0: an entry above that is split into equal
	   parts, one stage each */
	n = (mx + 4095) / 4096;
	if (n > 1) for (i = 0; i < 3; i++) v[i] = (v[i] + n / 2) / n;
	in = constRGB(v[0], v[1], v[2], &ksel);
	while (n-- && stage < 16) {
		stageCommon(stage, ch + 1);
		if (ksel >= 0) GXSetTevKColorSel(stage, ksel);
		GXSetTevColorIn(stage, CC_ZERO, in, CC_TEXC, stage ? CC_CPREV : CC_ZERO);
		ops[stage] = sign < 0;
		GXSetTevColorOp(stage, ops[stage], 0, 0, 0, 0);
		stage++;
	}
}
static void addOffset(s32 o0, s32 o1, s32 o2, int sign) {
	s32 v[3]; int i, ksel, in;
	v[0] = o0 * sign; v[1] = o1 * sign; v[2] = o2 * sign;
	for (i = 0; i < 3; i++) if (v[i] < 0) v[i] = 0;
	if (v[0] < 8 && v[1] < 8 && v[2] < 8) return;
	if (stage >= 16) return;
	in = constRGB(v[0], v[1], v[2], &ksel);
	stageCommon(stage, 0);
	if (ksel >= 0) GXSetTevKColorSel(stage, ksel);
	GXSetTevColorIn(stage, in, CC_ZERO, CC_ZERO, stage ? CC_CPREV : CC_ZERO);
	ops[stage] = sign < 0;
	GXSetTevColorOp(stage, ops[stage], 0, 0, 0, 0);
	stage++;
}

/* The TEV program for one pass: clamp(M * tex + o), then each per-channel
   step clamp(k * prev + off). Additions come before subtractions so the
   running sum stays in range. */
static void tevPass(const Pass *p) {
	int ch, i, ksel, in;
	nconst = nscalar = stage = 0;
	for (i = 0; i < 4; i++) { kcol[i].r = kcol[i].g = kcol[i].b = 0; kalpha[i] = 0; }
	GXSetTevSwapModeTable(1, 0, 0, 0, 3);
	GXSetTevSwapModeTable(2, 1, 1, 1, 3);
	GXSetTevSwapModeTable(3, 2, 2, 2, 3);
	for (ch = 0; ch < 3; ch++) addColumn(p, ch, 1);
	addOffset(p->o[0], p->o[1], p->o[2], 1);
	for (ch = 0; ch < 3; ch++) addColumn(p, ch, -1);
	addOffset(p->o[0], p->o[1], p->o[2], -1);
	if (!stage) { /* all zero: black */
		stageCommon(0, 0);
		GXSetTevColorIn(0, CC_ZERO, CC_ZERO, CC_ZERO, CC_ZERO);
		ops[0] = 0;
		stage = 1;
	}
	GXSetTevColorOp(stage - 1, ops[stage - 1], 0, 0, 1, 0); /* clamp after the matrix */
	for (i = 0; i < p->nd && stage < 15; i++) {
		s32 k = p->dk[i], off = p->doff[i];
		int neg = k < 0, scale;
		if (neg) k = -k; /* invert: off - |k| * prev */
		scale = k > 4096 ? 1 : 0; /* x2 for k up to 2 */
		in = constScalar(scale ? (k + 1) / 2 : k, &ksel);
		stageCommon(stage, 0);
		if (ksel >= 0) GXSetTevKColorSel(stage, ksel);
		GXSetTevColorIn(stage, CC_ZERO, in, CC_CPREV, CC_ZERO);
		GXSetTevColorOp(stage, neg, 0, scale, off == 0, 0);
		stage++;
		if (off) {
			in = constScalar(off < 0 ? -off : off, &ksel);
			stageCommon(stage, 0);
			if (ksel >= 0) GXSetTevKColorSel(stage, ksel);
			GXSetTevColorIn(stage, in, CC_ZERO, CC_ZERO, CC_CPREV);
			GXSetTevColorOp(stage, off < 0, 0, 0, 1, 0);
			stage++;
		}
	}
	for (i = 0; i < 4; i++) { GXColor c = kcol[i]; c.a = kalpha[i]; GXSetTevKColor(i, &c); }
	GXSetNumTevStages(stage);
}

/* Everything drawTexture sets up, except the TEV program. */
static void setupTextured(void) {
	GXClearVtxDesc();
	GXInvalidateVtxCache();
	GXSetVtxDesc(VA_POS, 1);
	GXSetVtxDesc(VA_TEX0, 1);
	GXSetVtxAttrFmt(FMT, VA_POS, 1, 4, 0);   /* XYZ f32 */
	GXSetVtxAttrFmt(FMT, VA_TEX0, 1, 4, 0);  /* ST f32 */
	GXSetNumChans(0);
	GXSetNumTexGens(1);
	GXSetNumIndStages(0);
	GXSetTexCoordGen2(0, 1, 4, 60, 0, 125);
	GXSetColorUpdate(1);
	GXSetAlphaUpdate(1);
	GXSetBlendMode(1, 4, 5, 15);
	GXSetZMode(0, 7, 0);
	GXSetAlphaCompare(7, 0, 1, 7, 0);
	GXSetCullMode(0);
	GXSetClipMode(0);
}
static void restoreTev(void) {
	int i;
	for (i = 0; i < 16; i++) GXSetTevSwapMode(i, 0, 0);
}

/* A textured quad: corners x[4], y[4] (clockwise from top-left), texture box. */
static void quad(const f32 *x, const f32 *y, f32 s0, f32 t0, f32 s1, f32 t1) {
	f32 z = ZDEPTH;
	GXBegin(QUADS, FMT, 4);
	FIFO.f = x[0]; FIFO.f = y[0]; FIFO.f = z; FIFO.f = s0; FIFO.f = t0;
	FIFO.f = x[1]; FIFO.f = y[1]; FIFO.f = z; FIFO.f = s0; FIFO.f = t1;
	FIFO.f = x[2]; FIFO.f = y[2]; FIFO.f = z; FIFO.f = s1; FIFO.f = t1;
	FIFO.f = x[3]; FIFO.f = y[3]; FIFO.f = z; FIFO.f = s1; FIFO.f = t0;
}

/* ---- copying the frame buffer for the next pass -------------------------------------- */
#define PASSBUF_MAX (640 * 528 * 4)
static u8 *passBuf;

/* The channel hands all of MEM2 to its heaps when it starts
   (ipl::Mem2::createRootHeap). That call asks here where MEM2 starts; the
   first PASSBUF_MAX bytes are kept for the copies, the heaps get the rest. */
u8 *fx_mem2lo(void) {
	u8 *lo = (u8 *)(((u32)OSGetMEM2ArenaLo() + 31) & ~31u);
	passBuf = lo;
	return bgm_reserve(lo + PASSBUF_MAX);
}

/* Where a rectangle (ortho units) lands in the frame buffer, rounded out to
   what a copy needs, and the texture box of the rectangle inside the copy. */
static int efbBox(const Rect *r, int *ex, int *ey, int *ew, int *eh, f32 *s0, f32 *t0, f32 *s1, f32 *t1) {
	f32 vp[6], pj[7], ax, bx, ay, by, x0, x1, y0, y1, t;
	int ix0, iy0, ix1, iy1;
	GXGetViewportv(vp);
	GXGetProjectionv(pj);
	if (pj[0] != 1.0f) return 0; /* expect an orthographic projection */
	/* ndc = p1*x + p2 (x), p3*y + p4 (y); pixels from the viewport */
	ax = pj[1] * vp[2] / 2; bx = vp[0] + (pj[2] + 1) * vp[2] / 2;
	ay = -pj[3] * vp[3] / 2; by = vp[1] + (1 - pj[4]) * vp[3] / 2;
	x0 = ax * r->l + bx; x1 = ax * r->r + bx; y0 = ay * r->t + by; y1 = ay * r->b + by;
	if (x0 > x1) { t = x0; x0 = x1; x1 = t; }
	if (y0 > y1) { t = y0; y0 = y1; y1 = t; }
	ix0 = (int)x0 & ~3; iy0 = (int)y0 & ~3;
	ix1 = ((int)(x1 + 0.999f) + 3) & ~3; iy1 = ((int)(y1 + 0.999f) + 3) & ~3;
	if (ix0 < 0) ix0 = 0;
	if (iy0 < 0) iy0 = 0;
	if (ix1 > 640) ix1 = 640;
	if (iy1 > 528) iy1 = 528;
	if (ix1 <= ix0 || iy1 <= iy0) return 0;
	*ex = ix0; *ey = iy0; *ew = ix1 - ix0; *eh = iy1 - iy0;
	/* the rectangle's own corners inside the copy, in texture units; a
	   rectangle drawn mirrored (right strip) keeps its texture direction */
	{
		f32 l = ax * r->l + bx, rr = ax * r->r + bx, tp = ay * r->t + by, bt = ay * r->b + by;
		*s0 = (l - ix0) / *ew; *s1 = (rr - ix0) / *ew;
		*t0 = (tp - iy0) / *eh; *t1 = (bt - iy0) / *eh;
	}
	return 1;
}

static void corners(const Rect *r, const Look *L, int transform, f32 *x, f32 *y) {
	/* page pixels (0..W, 0..H) of the four corners, through the transform */
	static const f32 cu[4] = { 0, 0, 1, 1 }, cv[4] = { 0, 1, 1, 0 };
	f32 w = r->r - r->l, h = r->b - r->t;
	int i;
	for (i = 0; i < 4; i++) {
		f32 u = cu[i] * 608 - 304, v = cv[i] * 456 - 228, uu = u, vv = v;
		if (transform && L && L->hasTf) {
			const s32 *m = L->tf;
			uu = (m[0] * u + m[2] * v) / 4096.0f + m[4] / 16.0f;
			vv = (m[1] * u + m[3] * v) / 4096.0f + m[5] / 16.0f;
		}
		x[i] = r->l + w * (uu + 304) / 608;
		y[i] = r->t + h * (vv + 228) / 456;
	}
}

/* Copy a screen region from the frame buffer into the pass buffer. */
static int copyRegion(const Rect *r, GXTexObj *out, f32 *s0, f32 *t0, f32 *s1, f32 *t1) {
	int ex, ey, ew, eh;
	if (!passBuf) return 0;
	if (!efbBox(r, &ex, &ey, &ew, &eh, s0, t0, s1, t1)) return 0;
	DBG(13, ex); DBG(14, ew); DBG(15, eh);
	/* The render mode's copy filter (anti-aliasing samples, the vertical
	   deflicker filter) would blur every pass; copy the pixels as they are,
	   then put the channel's own settings back, as shopMiiManager::createIcon
	   does after its copies. */
	GXSetCopyFilter(0, 0, 0, 0);
	GXSetTexCopySrc(ex, ey, ew, eh);
	GXSetTexCopyDst(ew, eh, 6, 0);
	GXCopyTex(passBuf, 0);
	{
		const u8 *rm = *(const u8 **)(*(u8 **)(0x8036C408 + 0xC));
		GXSetCopyFilter(rm[25], rm + 26, 1, rm + 50);
	}
	GXPixModeSync();
	GXInvalidateTexAll();
	GXInitTexObj(out, passBuf, ew, eh, 6, 0, 0, 0);
	GXInitTexObjLOD(out, 0, 0, 0, 0, 0, 0, 0, 0); /* nearest: texel = pixel */
	return 1;
}

static const Pass IDENTITY = { { 4096, 0, 0, 0, 4096, 0, 0, 0, 4096 }, { 0, 0, 0 }, 0 };

/* ---- the hooks in Setting::draw ---------------------------------------------------- */
/* The page: its own filter (fx.js's frame filter, glitch) and transform. The
   filter on html (everything) runs over the finished screen, fx_overlays. */
static Rect pageRect;
static GXTexObj pageTex;
static int pageTc, pageSaved;
static void setupColoured(int textured);
static void vtx(f32 x, f32 y, u32 rgba, f32 s, f32 t, int textured);

/* The page through its transform. Where it turns away from its own place the
   browser shows the white page behind; so does this. */
static void drawPage(const Look *L, int fillUnder) {
	f32 x[4], y[4];
	if (fillUnder) {
		const Rect *r = &pageRect;
		setupColoured(0);
		GXSetTevColorIn(0, CC_ZERO, CC_ZERO, CC_ZERO, CC_RASC);
		GXSetTevAlphaIn(0, CA_ZERO, CA_ZERO, CA_ZERO, CA_RASA);
		GXSetTevColorOp(0, 0, 0, 0, 1, 0);
		GXSetTevAlphaOp(0, 0, 0, 0, 1, 0);
		GXBegin(QUADS, FMT, 4);
		vtx(r->l, r->t, 0xFFFFFFFF, 0, 0, 0); vtx(r->l, r->b, 0xFFFFFFFF, 0, 0, 0);
		vtx(r->r, r->b, 0xFFFFFFFF, 0, 0, 0); vtx(r->r, r->t, 0xFFFFFFFF, 0, 0, 0);
	}
	setupTextured();
	GXLoadTexObj(&pageTex, 0);
	tevPass(L->page.n ? &L->page.p[0] : &IDENTITY);
	corners(&pageRect, L, 1, x, y);
	quad(x, y, 0, 0, (f32)pageTc, (f32)pageTc);
	restoreTev();
}

void fx_page(const Rect *r, const GXTexObj *tex, const GXColor *col, int tcmax) {
	Look *L = curLook();
	pageSaved = 0;
	if (!L || (!L->page.n && !L->hasTf)) { drawTexture(r, tex, col, tcmax); return; }
	pageRect = *r; pageTex = *tex; pageTc = tcmax; pageSaved = 1;
	drawPage(L, L->hasTf);
}

/* ---- overlays, over the whole screen ------------------------------------------------- */
static GXTexObj tDisc, tSquare, tNotes, tCoins, tVig;
static u8 vigTex[64 * 64] __attribute__((aligned(32)));
static s32 vigBuilt = -1;
static int texReady;
#include "textures.h"

static f32 sqrtf_(f32 x) { f32 g = x > 1 ? x : 1; int i; if (x <= 0) return 0; for (i = 0; i < 12; i++) g = 0.5f * (g + x / g); return g; }
static f32 sinf_(f32 x) {
	/* x in any range: reduce to [-pi, pi], then a Taylor series */
	const f32 PI = 3.14159265f;
	f32 x2, r;
	while (x > PI) x -= 2 * PI;
	while (x < -PI) x += 2 * PI;
	x2 = x * x;
	r = x * (1 - x2 / 6 * (1 - x2 / 20 * (1 - x2 / 42 * (1 - x2 / 72 * (1 - x2 / 110)))));
	return r;
}
static f32 cosf_(f32 x) { return sinf_(x + 1.57079633f); }

static void initTextures(void) {
	if (texReady) return;
	DCFlushRange(tex_disc, sizeof tex_disc);
	DCFlushRange(tex_square, sizeof tex_square);
	DCFlushRange(tex_notes, sizeof tex_notes);
	DCFlushRange(tex_coins, sizeof tex_coins);
	GXInitTexObj(&tDisc, tex_disc, 32, 32, 1, 0, 0, 0);
	GXInitTexObj(&tSquare, tex_square, 16, 16, 1, 0, 0, 0);
	GXInitTexObj(&tNotes, tex_notes, NOTES_W, NOTES_H, 1, 0, 0, 0);
	GXInitTexObj(&tCoins, tex_coins, 64, 16, 6, 0, 0, 0);
	GXInitTexObjLOD(&tDisc, 1, 1, 0, 0, 0, 0, 0, 0);
	GXInitTexObjLOD(&tSquare, 1, 1, 0, 0, 0, 0, 0, 0);
	GXInitTexObjLOD(&tNotes, 1, 1, 0, 0, 0, 0, 0, 0);
	GXInitTexObjLOD(&tCoins, 1, 1, 0, 0, 0, 0, 0, 0);
	texReady = 1;
}
/* radial-gradient(ellipse at center, transparent start, colour 100%): the
   ramp over a texture stretched to the screen (farthest-corner ellipse). */
static void buildVignette(s32 start) {
	int x, y;
	f32 st = start / 4096.0f;
	for (y = 0; y < 64; y++) for (x = 0; x < 64; x++) {
		f32 u = (x + 0.5f) / 64 - 0.5f, v = (y + 0.5f) / 64 - 0.5f, t = sqrtf_(u * u + v * v) / 0.70710678f, a = (t - st) / (1 - st);
		int tx = x >> 3, ty = y >> 2, i = ((ty * 8 + tx) * 32) + (y & 3) * 8 + (x & 7);
		vigTex[i] = (u8)(a <= 0 ? 0 : a >= 1 ? 255 : a * 255 + 0.5f);
	}
	DCFlushRange(vigTex, sizeof vigTex);
	GXInvalidateTexAll();
	GXInitTexObj(&tVig, vigTex, 64, 64, 1, 0, 0, 0);
	GXInitTexObjLOD(&tVig, 1, 1, 0, 0, 0, 0, 0, 0);
	vigBuilt = start;
}

static Rect scr;
static f32 scrW;
static void screenRect(void) {
	if (SCGetAspectRatio()) { getProjectionRect16x9(&scr); scrW = 832; }
	else { getProjectionRect4x3(&scr); scrW = 608; }
}
/* screen pixels (1/16, y down) to ortho (the projection rectangle's y goes up) */
static f32 sx(s32 v) { return scr.l + (scr.r - scr.l) * (v / 16.0f) / scrW; }
static f32 sy(s32 v) { return scr.b + (scr.t - scr.b) * (v / 16.0f) / 456; }

static void setupColoured(int textured) {
	GXClearVtxDesc();
	GXInvalidateVtxCache();
	GXSetVtxDesc(VA_POS, 1);
	GXSetVtxDesc(VA_CLR0, 1);
	if (textured) GXSetVtxDesc(VA_TEX0, 1);
	GXSetVtxAttrFmt(FMT, VA_POS, 1, 4, 0);
	GXSetVtxAttrFmt(FMT, VA_CLR0, 1, 5, 0);  /* RGBA8 */
	GXSetVtxAttrFmt(FMT, VA_TEX0, 1, 4, 0);
	GXSetNumChans(1);
	GXSetChanCtrl(4, 0, 0, 1, 0, 0, 2);       /* colour from the vertex */
	GXSetNumTexGens(textured ? 1 : 0);
	GXSetNumIndStages(0);
	if (textured) GXSetTexCoordGen2(0, 1, 4, 60, 0, 125);
	GXSetNumTevStages(1);
	GXSetTevDirect(0);
	GXSetTevSwapMode(0, 0, 0);
	GXSetTevOrder(0, textured ? 0 : 0xFF, textured ? 0 : 0xFF, 4);
	GXSetColorUpdate(1);
	GXSetAlphaUpdate(1);
	GXSetBlendMode(1, 4, 5, 15);
	GXSetZMode(0, 7, 0);
	GXSetAlphaCompare(7, 0, 1, 7, 0);
	GXSetCullMode(0);
	GXSetClipMode(0);
}
static void vtx(f32 x, f32 y, u32 rgba, f32 s, f32 t, int textured) {
	FIFO.f = x; FIFO.f = y; FIFO.f = ZDEPTH; FIFO.u = rgba;
	if (textured) { FIFO.f = s; FIFO.f = t; }
}

static void drawBars(const Look *L) {
	int i;
	if (!L->nbar) return;
	setupColoured(0);
	GXSetTevColorIn(0, CC_ZERO, CC_ZERO, CC_ZERO, CC_RASC);
	GXSetTevAlphaIn(0, CA_ZERO, CA_ZERO, CA_ZERO, CA_RASA);
	GXSetTevColorOp(0, 0, 0, 0, 1, 0);
	GXSetTevAlphaOp(0, 0, 0, 0, 1, 0);
	GXBegin(QUADS, FMT, 4 * L->nbar);
	for (i = 0; i < L->nbar; i++) {
		const Bar *b = &L->bar[i];
		f32 x0 = sx(b->x0), x1 = sx(b->x1), y0 = sy(b->y0), y1 = sy(b->y1);
		vtx(x0, y0, b->c0, 0, 0, 0); vtx(x0, y1, b->c1, 0, 0, 0);
		vtx(x1, y1, b->c1, 0, 0, 0); vtx(x1, y0, b->c0, 0, 0, 0);
	}
}

static void drawVignette(const Look *L) {
	GXColor k;
	if (!(L->vig & 0xFF)) return;
	if (vigBuilt != L->vstart) buildVignette(L->vstart);
	setupTextured();
	GXLoadTexObj(&tVig, 0);
	GXSetNumTevStages(1);
	GXSetTevDirect(0);
	GXSetTevSwapMode(0, 0, 0);
	GXSetTevOrder(0, 0, 0, 0xFF);
	k.r = L->vig >> 24; k.g = L->vig >> 16; k.b = L->vig >> 8; k.a = L->vig;
	GXSetTevKColor(0, &k);
	GXSetTevKColorSel(0, 0x0C);
	GXSetTevKAlphaSel(0, 0x1C);
	GXSetTevColorIn(0, CC_ZERO, CC_ZERO, CC_ZERO, CC_KONST);
	GXSetTevAlphaIn(0, CA_ZERO, CA_TEXA, CA_KONST, CA_ZERO);
	GXSetTevColorOp(0, 0, 0, 0, 1, 0);
	GXSetTevAlphaOp(0, 0, 0, 0, 1, 0);
	{
		f32 x[4], y[4];
		x[0] = x[1] = scr.l; x[2] = x[3] = scr.r;
		y[0] = y[3] = scr.t; y[1] = y[2] = scr.b;
		quad(x, y, 0, 0, 1, 1);
	}
}

static void drawSprites(const Sprites *P) {
	static const u8 kinds[4] = { 'd', 'q', 'n', 'c' };
	int k, i, n;
	for (k = 0; k < 4; k++) {
		u8 kind = kinds[k];
		for (n = 0, i = 0; i < P->n; i++) if (P->s[i].tex == kind) n++;
		if (!n) continue;
		setupColoured(1);
		GXLoadTexObj(kind == 'd' ? &tDisc : kind == 'q' ? &tSquare : kind == 'n' ? &tNotes : &tCoins, 0);
		if (kind == 'c') GXSetTevColorIn(0, CC_ZERO, CC_TEXC, CC_RASC, CC_ZERO);
		else GXSetTevColorIn(0, CC_ZERO, CC_ZERO, CC_ZERO, CC_RASC);
		GXSetTevAlphaIn(0, CA_ZERO, CA_TEXA, CA_RASA, CA_ZERO);
		GXSetTevColorOp(0, 0, 0, 0, 1, 0);
		GXSetTevAlphaOp(0, 0, 0, 0, 1, 0);
		GXBegin(QUADS, FMT, 4 * n);
		for (i = 0; i < P->n; i++) {
			const Sprite *s = &P->s[i];
			f32 hw = s->w / 32.0f, hh = s->h / 32.0f, c, sn, cxp = s->cx / 16.0f, cyp = s->cy / 16.0f;
			f32 s0 = 0, t0 = 0, s1 = 1, t1 = 1, px[4], py[4];
			static const f32 dx[4] = { -1, -1, 1, 1 }, dy[4] = { -1, 1, 1, -1 };
			int j;
			if (s->tex != kind) continue;
			if (kind == 'd') { hw *= 32.0f / 31; hh *= 32.0f / 31; }
			else if (kind == 'q') { hw *= 16.0f / 15; hh *= 16.0f / 15; }
			else if (kind == 'n') {
				int col = s->frame % 9, row = s->frame / 9;
				s0 = col * 24.0f / NOTES_W; s1 = (col + 1) * 24.0f / NOTES_W;
				t0 = row * 26.0f / NOTES_H; t1 = (row + 1) * 26.0f / NOTES_H;
			} else { s0 = (s->frame & 3) / 4.0f; s1 = s0 + 0.25f; }
			c = cosf_(s->rot / 1000.0f); sn = sinf_(s->rot / 1000.0f);
			for (j = 0; j < 4; j++) {
				f32 lx = dx[j] * hw, ly = dy[j] * hh;
				px[j] = scr.l + (scr.r - scr.l) * (cxp + lx * c - ly * sn) / scrW;
				py[j] = scr.b + (scr.t - scr.b) * (cyp + lx * sn + ly * c) / 456;
			}
			vtx(px[0], py[0], s->rgba, s0, t0, 1); vtx(px[1], py[1], s->rgba, s0, t1, 1);
			vtx(px[2], py[2], s->rgba, s1, t1, 1); vtx(px[3], py[3], s->rgba, s1, t0, 1);
		}
	}
}

/* html{filter}: each pass over the whole finished screen (page, margins,
   overlays), from a copy of it, as the browser filters the html element. */
static void postProcess(const Filter *f) {
	int i;
	GXTexObj t;
	f32 s0, t0, s1, t1, x[4], y[4];
	x[0] = x[1] = scr.l; x[2] = x[3] = scr.r;
	y[0] = y[3] = scr.t; y[1] = y[2] = scr.b;
	for (i = 0; i < f->n; i++) {
		if (!copyRegion(&scr, &t, &s0, &t0, &s1, &t1)) return;
		setupTextured();
		GXSetBlendMode(0, 1, 0, 15); /* replace */
		GXLoadTexObj(&t, 0);
		tevPass(&f->p[i]);
		quad(x, y, s0, t0, s1, t1);
	}
}

#ifdef FX_TEST
static double pixel(s32 x, s32 y) {
	u8 *t;
	int ex, ey, i;
	if (capture != 2 || !passBuf) return -1;
	/* screen px -> place in the copy */
	ex = (int)((capS0 + (capS1 - capS0) * (x + 0.5f) / scrW) * capW);
	ey = (int)((capT0 + (capT1 - capT0) * (y + 0.5f) / 456) * capH);
	if (ex < 0 || ey < 0 || ex >= capW || ey >= capH) return -2;
	DCInvalidateRange(passBuf, capW * capH * 4);
	t = passBuf + ((ey >> 2) * (capW >> 2) + (ex >> 2)) * 64;
	i = ((ey & 3) * 4 + (ex & 3)) * 2;
	return (double)(((u32)t[i + 1] << 16) | ((u32)t[32 + i] << 8) | t[32 + i + 1]);
}
#endif

/* After the page and the margins (Setting::draw's last drawTexture). */
void fx_overlays(void) {
	Look *L = curLook();
	Sprites *P = curSprites();
	bgm_tick();
	frame++;
	if (!L && !P) return;
	initTextures();
	screenRect();
	/* a moved page lies over the margins, as the frame over the browser window */
	if (L && L->hasTf && pageSaved) drawPage(L, 0);
	if (L) { drawVignette(L); drawBars(L); }
	if (P && P->n) drawSprites(P);
#ifdef FX_TEST
	/* while a capture waits to be read, the pass buffer holds it */
	if (capture == 2) { restoreTev(); return; }
#endif
	if (L && L->all.n) postProcess(&L->all);
#ifdef FX_TEST
	if (capture == 1) {
		GXTexObj t;
		Rect top = scr;
		/* the copy's corner order follows the screen: top-left first */
		top.t = scr.b; top.b = scr.t;
		if (copyRegion(&top, &t, &capS0, &capT0, &capS1, &capT1)) {
			capW = (int)dbg[14]; capH = (int)dbg[15];
			capture = 2;
		}
	}
#endif
	restoreTev();
}
