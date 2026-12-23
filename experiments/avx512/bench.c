// Checks the tags against the reference code, then measures one long message.
#include <stdint.h>
#include <stdio.h>
#include <string.h>
#include <time.h>

#include "crypto_auth.h"

// state has room for 8 words and is aligned for a 512 bit register
void blocks(uint64_t* state, const uint8_t* p, long n);

static uint8_t msg[65536];

int main(void) {
  uint8_t key[16], block[32] = {0}, tag[16];
  _Alignas(64) uint64_t s[8];
  for (int i = 0; i < 16; i++) key[i] = i * 37 + 1;
  for (int i = 0; i < 65536; i++) msg[i] = i * 31 + (i >> 3);

  for (int n = 1; n <= 100; n++) {
    memset(s, 0, sizeof s);
    s[0] = 5 | 12 << 16 | 12 << 20 | 128ull << 24 | 32ull << 40 | 16ull << 48;
    memcpy(s + 1, key, 16);
    block[0] = 0;
    blocks(s, block, 1);  // a zero block is just the permutation
    blocks(s, msg, n);
    block[0] = 1;
    s[4] ^= 1ull << 63;
    blocks(s, block, 1);
    crypto_auth(tag, msg, 32 * n, key);
    if (memcmp(s, tag, 16)) {
      printf("wrong tag for %d blocks\n", n);
      return 1;
    }
  }

  double best = 0;
  for (int r = 0; r < 7; r++) {
    struct timespec a, b;
    clock_gettime(CLOCK_MONOTONIC, &a);
    for (int i = 0; i < 2048; i++) blocks(s, msg, sizeof msg / 32);
    clock_gettime(CLOCK_MONOTONIC, &b);
    double ns = (b.tv_sec - a.tv_sec) * 1e9 + b.tv_nsec - a.tv_nsec;
    double mbs = 2048.0 * sizeof msg / ns * 1e3;
    if (mbs > best) best = mbs;
  }
  printf("%.0f MB/s, tags correct\n", best);
}
