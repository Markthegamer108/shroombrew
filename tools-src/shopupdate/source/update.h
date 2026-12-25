#ifndef UPDATE_H
#define UPDATE_H
#ifndef UPDATE_HOST
#define UPDATE_HOST "oss-auth.wiirw.bot.nu"
#endif
#ifndef UPDATE_PORT
#define UPDATE_PORT 443
#endif
/* 0 when sm (64-byte ed25519 signature, then the text) was signed with Shroombrew's update key. */
int update_sign_open(unsigned char *m, unsigned long long *mlen, const unsigned char *sm, unsigned long long n);
#endif
