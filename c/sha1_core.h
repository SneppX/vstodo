#ifndef VSTODO_C_SHA1_CORE_H
#define VSTODO_C_SHA1_CORE_H

#include <stddef.h>
#include <stdint.h>

#define VSTODO_SHA1_CORE_DIGEST_SIZE 20u
#define VSTODO_SHA1_CORE_BLOCK_SIZE 64u

typedef struct {
    uint32_t state[5];
    uint64_t total_bytes;
    uint8_t block[VSTODO_SHA1_CORE_BLOCK_SIZE];
    size_t block_len;
} vstodo_sha1_core_ctx;

/* Initialize a streaming SHA-1 context. */
void vstodo_sha1_core_init(vstodo_sha1_core_ctx *ctx);
/* Append bytes. Returns 0 on success, -1 for invalid input or length overflow. */
int vstodo_sha1_core_update(vstodo_sha1_core_ctx *ctx, const void *data, size_t len);
/* Finalize without modifying the context. Returns 0 on success, -1 for invalid input. */
int vstodo_sha1_core_final(const vstodo_sha1_core_ctx *ctx, uint8_t digest[VSTODO_SHA1_CORE_DIGEST_SIZE]);
/* One-shot SHA-1. */
int vstodo_sha1_core_sum(const void *data, size_t len, uint8_t digest[VSTODO_SHA1_CORE_DIGEST_SIZE]);
/* Git object ID: SHA-1("<type> <length>\\0" || data). */
int vstodo_sha1_core_object_id(const char *type, const void *data, size_t len,
                               uint8_t digest[VSTODO_SHA1_CORE_DIGEST_SIZE]);

#endif
