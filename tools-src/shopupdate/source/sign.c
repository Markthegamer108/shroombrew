#include "tweetnacl.h"
#include "update.h"
#include "pubkey.h"
void randombytes(unsigned char *p, unsigned long long n) { (void)p; (void)n; } /* only for making keys, which happens elsewhere */
int update_sign_open(unsigned char *m, unsigned long long *mlen, const unsigned char *sm, unsigned long long n) {
	return crypto_sign_open(m, mlen, sm, n, PUBKEY);
}
