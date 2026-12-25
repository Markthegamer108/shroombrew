/*
 * Shroombrew channel.
 *
 * One small program, built once, that the server turns into a Wii Menu channel
 * for each homebrew app by patching the CONFIG block below and attaching the
 * app's files as a package inside the channel (see internal/channelpkg).
 *
 * On launch it
 *   1. makes sure the app is on the SD card: if the files are missing, or an
 *      older version is there, it unpacks the package it carries;
 *   2. loads the app's boot.dol (or boot.elf) from the SD card and runs it the
 *      way the Homebrew Channel does: with the options and hardware access its
 *      meta.xml asks for.
 *
 * Started as a plain DOL (development) there is no package, and it simply runs
 * what is already on the card.
 *
 * A short log is kept at sd:/shroombrew-channel.log so a console that shows an
 * error can be diagnosed without special tools.
 *
 * Original work for Shroombrew. Built with devkitPPC + libogc + libfat + zlib.
 */
#include <dirent.h>
#include <gccore.h>
#include <fat.h>
#include <malloc.h>
#include <sdcard/wiisd_io.h>
#include <stdarg.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>

#include "dol.h"
#include "payload.h"

#define CFG_MAGIC "SHROOMBREW-FWD-CFG\0"
#define CFG_AREA 192

/* Layout after the magic: "<boot.dol path>\0<version>\0". The synthesizer must find
 * exactly one copy of the magic in the DOL to patch. */
__attribute__((used, aligned(4))) static volatile char config[sizeof(CFG_MAGIC) + CFG_AREA] =
	CFG_MAGIC "sd:/apps/shroombrew-unconfigured/boot.dol\0unconfigured";

static GXRModeObj *rmode = NULL;
static int video_ready = 0;
static FILE *g_log = NULL;

static void video_start(void) {
	if (video_ready) return;
	video_ready = 1;
	VIDEO_Init();
	rmode = VIDEO_GetPreferredMode(NULL);
	void *xfb = MEM_K0_TO_K1(SYS_AllocateFramebuffer(rmode));
	console_init(xfb, 20, 20, rmode->fbWidth, rmode->xfbHeight, rmode->fbWidth * VI_DISPLAY_PIX_SZ);
	VIDEO_Configure(rmode);
	VIDEO_SetNextFramebuffer(xfb);
	VIDEO_SetBlack(false);
	VIDEO_Flush();
	VIDEO_WaitVSync();
	if (rmode->viTVMode & VI_NON_INTERLACE) VIDEO_WaitVSync();
}

static void log_open(void) {
	g_log = fopen("sd:/shroombrew-channel.log", "wb");
}

static void log_add(const char *fmt, ...) {
	va_list ap;
	if (!g_log) return;
	va_start(ap, fmt);
	vfprintf(g_log, fmt, ap);
	va_end(ap);
	fputc('\n', g_log);
	fflush(g_log);
}

static void log_close(void) {
	if (g_log) {
		fclose(g_log);
		g_log = NULL;
	}
}

static void fail(const char *what, const char *detail) {
	log_add("FAILED: %s", what);
	log_add("detail: %s", detail);
	log_close();
	video_start();
	printf("\n\n  Shroombrew\n\n  %s\n\n  %s\n\n", what, detail);
	printf("  Download the app again from the Shroombrew shop,\n  then start this channel again.\n\n");
	printf("  Returning to the Wii Menu...\n");
	sleep(7);
	SYS_ResetSystem(SYS_RETURNTOMENU, 0, 0);
	exit(1);
}

static void show_progress(u32 done, u32 total) {
	printf("\r  Installing... %u / %u MB   ", (unsigned)(done >> 20), (unsigned)(total >> 20));
}

static int file_exists(const char *path) {
	FILE *f = fopen(path, "rb");
	if (!f) return 0;
	fclose(f);
	return 1;
}

/* "<dir of boot.dol>/.shroombrew-version" */
static void marker_path(const char *bootPath, char *out, size_t cap) {
	const char *slash = strrchr(bootPath, '/');
	size_t dir = slash ? (size_t)(slash - bootPath) : 0;
	if (dir + 24 > cap) dir = cap - 24;
	memcpy(out, bootPath, dir);
	strcpy(out + dir, "/.shroombrew-version");
}

static int marker_matches(const char *marker, const char *version) {
	char buf[64];
	size_t n;
	FILE *f = fopen(marker, "rb");
	if (!f) return 0;
	n = fread(buf, 1, sizeof(buf) - 1, f);
	fclose(f);
	buf[n] = 0;
	return strcmp(buf, version) == 0;
}

/* Development aid: what the channel can actually see on the card. */
static void log_card_root(void) {
	DIR *d = opendir("sd:/");
	struct dirent *e;
	if (!d) {
		log_add("could not list the SD card");
		return;
	}
	while ((e = readdir(d)) != NULL) log_add("sd: %s", e->d_name);
	closedir(d);
}

static void log_file_size(const char *p) {
	FILE *f = fopen(p, "rb");
	long n;
	if (!f) {
		log_add("cannot open %s", p);
		return;
	}
	fseek(f, 0, SEEK_END);
	n = ftell(f);
	fclose(f);
	log_add("%s: %ld bytes", p, n);
}

/* What the Homebrew Channel reads from meta.xml besides the name. */
typedef struct {
	int keep_ios;           /* <ahb_access/> or its older name <no_ios_reload/> */
	int argc;               /* argv[0] is the program itself */
	const char *argv[32];
	char text[0x1400];
} meta_info;

/* Turns &amp; &lt; &gt; &quot; &apos; back into characters, in place. */
static void unescape(char *s) {
	static const struct { const char *name; char c; } e[] = {{"&amp;", '&'}, {"&lt;", '<'}, {"&gt;", '>'}, {"&quot;", '"'}, {"&apos;", '\''}};
	char *out = s;
	while (*s) {
		size_t i, n = 0;
		for (i = 0; *s == '&' && i < 5; i++)
			if (strncmp(s, e[i].name, strlen(e[i].name)) == 0) { n = strlen(e[i].name); *out++ = e[i].c; break; }
		if (n) s += n;
		else *out++ = *s++;
	}
	*out = 0;
}

static int has_tag(const char *xml, const char *name) {
	const char *p = xml;
	size_t n = strlen(name);
	while ((p = strchr(p, '<')) != NULL) {
		p++;
		if (strncmp(p, name, n) == 0 && strchr(" \t\r\n/>", p[n])) return 1;
	}
	return 0;
}

static void read_meta(const char *program, meta_info *m) {
	char path[CFG_AREA + 16], *xml, *p, *q, *out = m->text, *end = m->text + sizeof(m->text);
	long size;
	FILE *f;

	memset(m, 0, sizeof(*m));
	m->argv[m->argc++] = program;
	strcpy(path, program);
	strcpy(strrchr(path, '/'), "/meta.xml");
	f = fopen(path, "rb");
	if (!f) return;
	fseek(f, 0, SEEK_END);
	size = ftell(f);
	fseek(f, 0, SEEK_SET);
	xml = (size > 0 && size < 0x40000) ? malloc((size_t)size + 1) : NULL;
	if (!xml || fread(xml, 1, (size_t)size, f) != (size_t)size) {
		free(xml);
		fclose(f);
		return;
	}
	fclose(f);
	xml[size] = 0;
	/* comments often hold example options: blank them */
	for (p = xml; (p = strstr(p, "<!--")) != NULL; p = q) {
		q = strstr(p, "-->");
		q = q ? q + 3 : p + strlen(p);
		memset(p, ' ', (size_t)(q - p));
	}
	m->keep_ios = has_tag(xml, "ahb_access") || has_tag(xml, "no_ios_reload");
	for (p = xml; m->argc < 32 && (p = strstr(p, "<arg>")) != NULL; p = q) {
		p += 5;
		q = strstr(p, "</arg>");
		if (!q || out + (q - p) + 1 > end) break;
		memcpy(out, p, (size_t)(q - p));
		out[q - p] = 0;
		unescape(out);
		m->argv[m->argc++] = out;
		out += (q - p) + 1;
	}
	free(xml);
}

/* A few apps come with boot.elf instead of boot.dol. */
static int find_program(char *path) {
	size_t n = strlen(path);
	if (file_exists(path)) return 1;
	if (n > 4 && strcmp(path + n - 4, ".dol") == 0) {
		strcpy(path + n - 4, ".elf");
		if (file_exists(path)) return 1;
		strcpy(path + n - 4, ".dol");
	}
	return 0;
}

int main(void) {
	static meta_info meta;
	static load_plan plan;
	const char *cfg = (const char *)config + sizeof(CFG_MAGIC) - 1;
	char path[CFG_AREA + 1], version[64], marker[CFG_AREA + 32];
	const char *v;
	long size;
	FILE *f;
	u32 base, top;
	int i;

	strncpy(path, cfg, CFG_AREA);
	path[CFG_AREA] = 0;
	v = cfg + strlen(path) + 1;
	strncpy(version, (v < cfg + CFG_AREA) ? v : "", sizeof(version) - 1);
	version[sizeof(version) - 1] = 0;

	/* only the SD slot: an attached USB drive must not hide a missing card */
	if (!fatMountSimple("sd", &__io_wiisd)) fail("Could not read the SD card.", "Is it inserted, and formatted as FAT32?");
	log_open();
	log_add("Shroombrew channel %s", version);
	log_add("app: %s", path);

	marker_path(path, marker, sizeof(marker));
	{
		int present = find_program(path);
		int current = marker_matches(marker, version);
		log_add("app present: %s, version marker: %s", present ? "yes" : "no", current ? "match" : "stale");
		if (!present || !current) {
			u32 pkgSize = payload_open();
			if (!pkgSize) {
				log_card_root();
				log_file_size("sd:/shroombrew-payload.zip");
				pkgSize = payload_open_file("sd:/shroombrew-payload.zip");
				if (pkgSize) log_add("package: %u bytes from sd:/shroombrew-payload.zip (development)", (unsigned)pkgSize);
			} else {
				log_add("package: %u bytes from the channel", (unsigned)pkgSize);
			}
			if (pkgSize) {
				int rc;
				video_start();
				printf("\n\n  Shroombrew\n\n  Setting up the app on your SD card.\n  Please do not remove the card.\n\n");
				rc = payload_extract(show_progress);
				payload_close();
				if (rc < 0) fail(payload_error_text(rc), payload_last_name());
				log_add("extracted %d files", rc);
				f = fopen(marker, "wb");
				if (f) {
					fwrite(version, 1, strlen(version), f);
					fclose(f);
					log_add("version marker written");
				} else {
					log_add("could not write the version marker");
				}
				printf("\n  Done.\n");
			} else if (!present) {
				fail("Could not find the app on the SD card:", path);
			}
		}
	}

	if (!find_program(path)) fail("Could not find the app on the SD card:", path);
	read_meta(path, &meta);
	for (i = 1; i < meta.argc; i++) log_add("option: %s", meta.argv[i]);
	f = fopen(path, "rb");
	if (!f) fail("Could not find the app on the SD card:", path);
	fseek(f, 0, SEEK_END);
	size = ftell(f);
	fseek(f, 0, SEEK_SET);
	log_add("program: %s, %ld bytes", path, size);
	if (size < 52 || size > 24 * 1024 * 1024) {
		fclose(f);
		fail("That file is not a usable program:", path);
	}

	/* Park the file at the top of MEM2, far from where programs load. */
	top = (u32)SYS_GetArena2Hi();
	base = (top - (u32)size) & ~31u;
	if (base < (u32)SYS_GetArena2Lo() + 0x10000) {
		fclose(f);
		fail("Not enough memory to load the app:", path);
	}
	if (fread((void *)base, 1, size, f) != (size_t)size) {
		fclose(f);
		fail("Could not read the whole app:", path);
	}
	fclose(f);

	if (!program_plan((const u8 *)base, (u32)size, &plan))
		fail("That file is not a valid Wii program:", path);

	/* Programs find their own folder from argv[0], exactly as under the Homebrew Channel. */
	program_set_argv(meta.argc, meta.argv);
	log_add("hardware access: %s", !meta.keep_ios ? "not asked for" : *(vu32 *)0xCD800064 == 0xFFFFFFFFu ? "yes" : "asked for, not granted");
	log_add("launching");
	log_close();

	/* The app is about to load over the picture on screen. */
	if (video_ready) {
		VIDEO_SetBlack(TRUE);
		VIDEO_Flush();
		VIDEO_WaitVSync();
	}
	fatUnmount("sd");
	__io_wiisd.shutdown();
	/* Restart IOS so the program starts from a clean slate instead of inheriting
	 * our open handles. That also takes the hardware access away, so apps that
	 * ask for it start on the running IOS, as under the Homebrew Channel. */
	if (!meta.keep_ios) IOS_ReloadIOS(IOS_GetVersion());

	program_launch(&plan);
	return 0; /* not reached */
}
