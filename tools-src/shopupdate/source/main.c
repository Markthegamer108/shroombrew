/*
 * The Shroombrew channel's start program (boot content of the WAD).
 *
 * Normally it hands over to Nintendo's own start program at once. When the shop
 * has left the note "sbUpdate=N" in its settings and version N is newer than the
 * one installed, it first installs that version over this channel. That can only
 * be done here: the program is in memory and none of the channel's files is open
 * yet, while the running shop keeps them open and the system refuses the change.
 *
 * Nothing on the Wii is touched before every file is in memory and checked
 * against the list signed with Shroombrew's key.
 */
#define _GNU_SOURCE /* strcasestr */
#include <gccore.h>
#include <malloc.h>
#include <network.h>
#include <ogc/cache.h>
#include <ogc/machine/processor.h>
#include <ogc/video.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>
#include <wiiuse/wpad.h>
#include <zlib.h>

#include "sha256.h"
#include "texts.h"
#include "update.h"
#include "launch.h"

#define NEXT_CONTENT 17 /* Nintendo's start program, which loads the shop */

static u64 title;
static int err_line, err_detail; /* T_431... and the system's own number */

/* ---- the note ------------------------------------------------------------------ */

static const char KEY[] = "sbUpdate\0="; /* osc.cfg, where the shop pages' ec.setPersistentValue ends up, is a list of name\0=value\0 */

/* The version asked for, or 0. With clear set the digits are zeroed in place, so a
 * note is only ever followed once. */
static u32 read_note(int clear) {
	static u8 buf[8192] ATTRIBUTE_ALIGN(32);
	static char path[64] ATTRIBUTE_ALIGN(32);
	s32 fd, n, i;
	u32 v = 0;
	sprintf(path, "/title/%08x/%08x/data/osc.cfg", (u32)(title >> 32), (u32)title);
	fd = IOS_Open(path, clear ? 3 : 1);
	if (fd < 0) return 0;
	n = IOS_Read(fd, buf, sizeof(buf) - 32);
	for (i = 0; i + (s32)sizeof(KEY) - 1 < n; i++) {
		if (memcmp(buf + i, KEY, sizeof(KEY) - 1)) continue;
		for (i += sizeof(KEY) - 1; i < n && buf[i] >= '0' && buf[i] <= '9'; i++) {
			v = v * 10 + buf[i] - '0';
			buf[i] = '0';
		}
		if (clear && v) {
			IOS_Seek(fd, 0, 0);
			IOS_Write(fd, buf, n);
		}
		break;
	}
	IOS_Close(fd);
	return v;
}

static signed_blob *installed_tmd(u32 *size) {
	signed_blob *b;
	if (ES_GetStoredTMDSize(title, size) < 0 || *size > MAX_SIGNED_TMD_SIZE) return NULL;
	b = memalign(32, (*size + 31) & ~31);
	if (b && ES_GetStoredTMD(title, b, *size) < 0) { free(b); b = NULL; }
	return b;
}

/* ---- picture -------------------------------------------------------------------- */

static u8 *xfb;
static GXRModeObj *mode;
static u8 *pics; /* every line of texts.c, unpacked */
static int lang;

static void box(int x, int y, int w, int h, u32 yuyv) {
	int i, j;
	for (j = y; j < y + h; j++)
		for (i = x / 2; i < (x + w) / 2; i++) ((u32 *)(xfb + j * mode->fbWidth * 2))[i] = yuyv;
}
#define WHITE 0xEB80EB80
#define BLUE 0xA3A8A347 /* the shop's #34beed */
#define TEXT 0x3B803B80 /* and its #323232 */
#define GREY 0xD180D180

/* One picture of texts.c, its left edge at x. */
static void draw(int n, int x, int y, u32 ink) {
	int i, j, w = text_pics[n].w;
	const u8 *p = pics + text_pics[n].at;
	for (j = 0; j < TEXT_H; j++)
		for (i = 0; i < w; i += 2, p++) {
			/* the frame buffer is uncached: it only takes whole words */
			u32 *q = (u32 *)(xfb + ((y + j) * mode->fbWidth + (x & ~1) + i) * 2);
			int a = *p >> 4, b = *p & 15, c = a + b;
			if (!c) continue;
			*q = (u32)(235 + ((int)(ink >> 24) - 235) * a / 15) << 24 | (u32)(128 + ((int)(ink >> 16 & 255) - 128) * c / 30) << 16 |
			     (u32)(235 + ((int)(ink >> 8 & 255) - 235) * b / 15) << 8 | (u32)(128 + ((int)(ink & 255) - 128) * c / 30);
		}
}

static void say(int line, int y, u32 ink) {
	int n = lang * T_COUNT + line;
	box(0, y, mode->fbWidth, TEXT_H, WHITE);
	if (line >= 0) draw(n, (mode->fbWidth - text_pics[n].w) / 2, y, ink);
}

/* "Error Code: SB-432 (-6)" in the middle of the screen */
static void say_code(int y) {
	char t[32];
	const char *c = TEXT_CHARS;
	int i, x, first = TEXT_LANGS * T_COUNT, label = lang * T_COUNT + T_CODE, w = text_pics[label].w + 4;
	snprintf(t, sizeof(t), err_detail ? "SB-%d (%d)" : "SB-%d", 431 + err_line - T_431, err_detail);
	for (i = 0; t[i]; i++) w += text_pics[first + (strchr(c, t[i]) - c)].w - 4;
	x = (mode->fbWidth - w) / 2;
	box(0, y, mode->fbWidth, TEXT_H, WHITE);
	draw(label, x, y, TEXT);
	x += text_pics[label].w + 4;
	for (i = 0; t[i]; i++) {
		int n = first + (strchr(c, t[i]) - c);
		draw(n, x, y, TEXT);
		x += text_pics[n].w - 4;
	}
}

static int picture(void) {
	uLongf n = text_size;
	pics = malloc(text_size);
	if (!pics || uncompress(pics, &n, text_packed, text_packed_size) != Z_OK) return 0;
	lang = CONF_GetLanguage();
	if (lang < 0 || lang >= TEXT_LANGS) lang = CONF_LANG_ENGLISH;
	VIDEO_Init();
	mode = VIDEO_GetPreferredMode(NULL);
	xfb = MEM_K0_TO_K1(SYS_AllocateFramebuffer(mode));
	VIDEO_Configure(mode);
	VIDEO_ClearFrameBuffer(mode, xfb, WHITE);
	VIDEO_SetNextFramebuffer(xfb);
	VIDEO_SetBlack(FALSE);
	VIDEO_Flush();
	VIDEO_WaitVSync();
	return 1;
}

static void progress(u32 done, u32 all) {
	int w = mode->fbWidth - 160;
	box(80, 296, w, 14, GREY);
	box(80, 296, all ? (int)((u64)w * done / all) & ~1 : 0, 14, BLUE);
}

/* ---- network ---------------------------------------------------------------------- */

/* The Wii's own HTTPS (/dev/net/ssl), as the shop itself uses it. The certificate is
 * not looked at: everything that comes back is checked against the signed list. */
enum { SSL_NEW = 1, SSL_CONNECT, SSL_HANDSHAKE, SSL_READ, SSL_WRITE, SSL_SHUTDOWN };
#define CHUNK 8192
static s32 ssl = -1;
static s32 answer[8] ATTRIBUTE_ALIGN(32), context[8] ATTRIBUTE_ALIGN(32), option[8] ATTRIBUTE_ALIGN(32);
static u8 bounce[CHUNK] ATTRIBUTE_ALIGN(32);

/* data: where a read puts its bytes; more: a call's second argument */
static s32 ssl_call(int what, s32 *result, void *data, u32 data_size, void *first, void *more, u32 more_size) {
	static ioctlv v[4] ATTRIBUTE_ALIGN(32);
	int in = 0, n;
	s32 r;
	v[in].data = result; v[in++].len = 32;
	if (data) { v[in].data = data; v[in++].len = data_size; }
	n = in;
	v[n].data = first; v[n++].len = 32;
	if (more) { v[n].data = more; v[n++].len = more_size; }
	r = IOS_Ioctlv(ssl, what, in, n - in, v);
	DCInvalidateRange(result, 32);
	if (data) DCInvalidateRange(data, data_size);
	return r < 0 ? r : result[0];
}

static void hang_up(s32 s) {
	if (context[0] > 0) ssl_call(SSL_SHUTDOWN, answer, NULL, 0, context, NULL, 0);
	context[0] = 0;
	net_close(s);
}

static s32 receive(u32 most) {
	if (most > CHUNK) most = CHUNK;
	return ssl_call(SSL_READ, answer, bounce, (most + 31) & ~31, context, NULL, 0);
}

/* One GET. The answer may be shorter than want, never longer. */
static int get(const char *path, u8 *out, u32 want, u32 *got, u32 base, u32 all) {
	struct sockaddr_in to;
	struct hostent *h;
	static char head[2048];
	static char host[256] ATTRIBUTE_ALIGN(32) = UPDATE_HOST;
	u32 n = 0, len, size;
	s32 s, r;
	char *body, *c;
	if (ssl < 0 && (ssl = IOS_Open("/dev/net/ssl", 0)) < 0) return -7;
	if (!(h = net_gethostbyname(UPDATE_HOST))) return -1;
	if ((s = net_socket(AF_INET, SOCK_STREAM, IPPROTO_IP)) < 0) return -2;
	memset(&to, 0, sizeof(to));
	to.sin_family = AF_INET;
	to.sin_port = htons(UPDATE_PORT);
	memcpy(&to.sin_addr, h->h_addr_list[0], 4);
	if (net_connect(s, (struct sockaddr *)&to, sizeof(to)) < 0) { net_close(s); return -3; }
	option[0] = 0; /* no check of the certificate */
	r = ssl_call(SSL_NEW, context, NULL, 0, option, host, sizeof(host));
	if (r <= 0) { context[0] = 0; net_close(s); return -8; }
	option[0] = s;
	if ((r = ssl_call(SSL_CONNECT, answer, NULL, 0, context, option, 32)) < 0 ||
	    (r = ssl_call(SSL_HANDSHAKE, answer, NULL, 0, context, NULL, 0)) < 0) { hang_up(s); return -10 + r; }
	r = snprintf((char *)bounce, CHUNK, "GET %s HTTP/1.0\r\nHost: %s\r\nUser-Agent: ShroombrewUpdate/1\r\nConnection: close\r\n\r\n", path, UPDATE_HOST);
	if (ssl_call(SSL_WRITE, answer, NULL, 0, context, bounce, r) != r) { hang_up(s); return -9; }
	memset(head, 0, sizeof(head));
	while (!(body = strstr(head, "\r\n\r\n"))) {
		if (n >= sizeof(head) - 33 || (r = receive((sizeof(head) - 1 - n) & ~31)) <= 0) { hang_up(s); return -4; }
		memcpy(head + n, bounce, r);
		n += r;
	}
	*body = 0;
	if (memcmp(head, "HTTP/1.", 7) || memcmp(head + 9, "200", 3) || !(c = strcasestr(head, "\r\nContent-Length:"))) { hang_up(s); return -5; }
	size = strtoul(c + 17, NULL, 10);
	body += 4;
	len = n - (body - head);
	if (size > want || len > size) { hang_up(s); return -5; }
	memcpy(out, body, len);
	while (len < size) {
		if ((r = receive(size - len)) <= 0) { hang_up(s); return -6; }
		if ((u32)r > size - len) r = size - len;
		memcpy(out + len, bounce, r);
		len += r;
		if (all) progress(base + len, all);
	}
	hang_up(s);
	*got = len;
	return 0;
}

/* ---- the update --------------------------------------------------------------------- */

typedef struct { u32 cid, index, size; u8 sha[32]; } __attribute__((packed)) entry;
typedef struct {
	char magic[4]; /* SBU1 */
	u64 title;
	u32 version, count, tmd_size;
	u8 tmd_sha[32];
	entry e[64];
} __attribute__((packed)) list;

static int fail(int line, int detail) {
	err_line = line;
	err_detail = detail;
	return 0;
}

static int have(const tmd *old, const tmd_content *c) {
	u32 i;
	for (i = 0; i < old->num_contents; i++) {
		const tmd_content *o = &old->contents[i];
		if (!memcmp(o->hash, c->hash, 20) && ((o->type | c->type) & 0x8000 ? o->type == c->type : o->cid == c->cid)) return 1;
	}
	return 0;
}

static int install(u32 version, const signed_blob *old_blob) {
	static u8 raw[sizeof(list) + 64], sm[sizeof(list) + 64], m[sizeof(list) + 64];
	const tmd *old = SIGNATURE_PAYLOAD(old_blob), *t;
	const list *l = (const list *)raw;
	char path[128], dir[80];
	static u8 *data[64];
	static u8 certs[0xA00] ATTRIBUTE_ALIGN(32);
	u8 sha[32], *blob;
	unsigned long long mlen;
	u32 i, got = 0, size, all = 0, done = 0;
	s32 r, fd;

	for (i = 0; (r = net_init()) < 0; i++) {
		if (i == 40) return fail(T_431, r);
		usleep(250000);
	}
	snprintf(dir, sizeof(dir), "/shroombrew-update/%016llx/%u", title, version);
	snprintf(path, sizeof(path), "%s/list", dir);
	if ((r = get(path, raw, sizeof(raw), &got, 0, 0)) < 0) return fail(T_432, r);
	if (got < 64 + sizeof(list) - sizeof(l->e)) return fail(T_433, 0);
	size = got - 64;
	memcpy(sm, raw + size, 64); /* signature first, as NaCl wants it */
	memcpy(sm + 64, raw, size);
	if (update_sign_open(m, &mlen, sm, got)) return fail(T_434, 0);
	if (memcmp(l->magic, "SBU1", 4) || l->title != title || l->version != version || !l->count || l->count > 64 ||
	    size != sizeof(list) - sizeof(l->e) + l->count * sizeof(entry) || l->tmd_size > MAX_SIGNED_TMD_SIZE)
		return fail(T_433, 0);

	blob = memalign(32, (l->tmd_size + 31) & ~31);
	snprintf(path, sizeof(path), "%s/tmd", dir);
	if (!blob || get(path, blob, l->tmd_size, &got, 0, 0) < 0) return fail(T_432, 0);
	sha256(blob, got, sha);
	if (got != l->tmd_size || memcmp(sha, l->tmd_sha, 32)) return fail(T_433, 0);
	t = SIGNATURE_PAYLOAD((signed_blob *)blob);
	if (t->title_id != title || t->num_contents != l->count) return fail(T_433, 0);

	for (i = 0; i < l->count; i++) {
		if (t->contents[i].cid != l->e[i].cid) return fail(T_433, 0);
		if (!have(old, &t->contents[i])) all += l->e[i].size;
	}
	for (i = 0; i < l->count; i++) {
		if (have(old, &t->contents[i])) continue;
		if (!(data[i] = memalign(32, (l->e[i].size + 63) & ~31))) return fail(T_435, 0);
		snprintf(path, sizeof(path), "%s/%08x.app", dir, l->e[i].cid);
		if ((r = get(path, data[i], l->e[i].size, &got, done, all)) < 0) return fail(T_432, r);
		sha256(data[i], got, sha);
		if (got != l->e[i].size || memcmp(sha, l->e[i].sha, 32)) return fail(T_433, 0);
		done += got;
	}

	/* everything is here and checked: from now on the channel changes */
	say(T_INSTALL, 230, TEXT);
	r = IOS_Open("/sys/cert.sys", 1);
	if (r < 0) return fail(T_436, r);
	got = IOS_Read(r, certs, sizeof(certs));
	IOS_Close(r);
	r = ES_AddTitleStart((signed_blob *)blob, l->tmd_size, (signed_blob *)certs, got, NULL, 0);
	if (r < 0) return fail(T_436, r);
	for (i = 0; i < l->count; i++) {
		u32 at;
		if (!data[i]) continue;
		fd = ES_AddContentStart(title, l->e[i].cid);
		if (fd < 0) { r = fd; break; }
		for (at = 0; at < l->e[i].size; at += 32768) {
			u32 n = l->e[i].size - at > 32768 ? 32768 : l->e[i].size - at;
			if ((r = ES_AddContentData(fd, data[i] + at, n)) < 0) break;
		}
		if (r < 0 || (r = ES_AddContentFinish(fd)) < 0) break;
#ifdef STOP_HERE /* for trying out a power cut */
		for (;;) VIDEO_WaitVSync();
#endif
	}
	if (r >= 0) r = ES_AddTitleFinish();
	if (r < 0) {
		ES_AddTitleCancel();
		return fail(T_436, r);
	}
	return 1;
}

static void restart(void) {
	static tikview views[4] ATTRIBUTE_ALIGN(32);
	u32 n = 0;
	VIDEO_SetBlack(TRUE);
	VIDEO_Flush();
	VIDEO_WaitVSync();
	if (ES_GetNumTicketViews(title, &n) >= 0 && n) {
		if (n > 4) n = 4;
		if (ES_GetTicketViews(title, views, n) >= 0) ES_LaunchTitle(title, views);
	}
	SYS_ResetSystem(SYS_RETURNTOMENU, 0, 0);
}

int main(void) {
	signed_blob *old;
	u32 want, size, now;
	if (ES_GetTitleID(&title) >= 0 && (want = read_note(0)) && (old = installed_tmd(&size))) {
		now = ((const tmd *)SIGNATURE_PAYLOAD(old))->title_version;
		read_note(1);
		if (want > now && want < 0xffff) {
			if (!picture()) goto shop;
			say(T_TITLE, 150, BLUE);
			say(T_WAIT, 230, TEXT);
			progress(0, 1);
			if (install(want, old)) {
				progress(1, 1);
				say(T_DONE, 230, TEXT);
				sleep(1);
				restart();
			}
			{
				int i;
				box(0, 0, mode->fbWidth, mode->xfbHeight, WHITE);
				say_code(150);
				say(err_line, 200, TEXT);
				say(T_KEPT, 250, TEXT);
				WPAD_Init();
				for (i = 0; i < 60 * 30; i++) {
					WPAD_ScanPads();
					if (WPAD_ButtonsDown(0) & (WPAD_BUTTON_A | WPAD_CLASSIC_BUTTON_A)) break;
					VIDEO_WaitVSync();
				}
				WPAD_Shutdown();
				/* the network and the remote are in use now: start afresh */
				restart();
			}
		}
	}
shop:
	launch_content(NEXT_CONTENT);
	SYS_ResetSystem(SYS_RETURNTOMENU, 0, 0);
	return 0;
}
