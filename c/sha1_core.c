#include "sha1_core.h"

#include <limits.h>
#include <string.h>

_Static_assert(CHAR_BIT == 8, "SHA-1 requires 8-bit bytes");
_Static_assert(sizeof(uint32_t) == 4, "SHA-1 requires 32-bit uint32_t");
_Static_assert(sizeof(uint64_t) == 8, "SHA-1 requires 64-bit uint64_t");

static uint32_t rol32(uint32_t x, unsigned int n) {
    return (uint32_t)((x << n) | (x >> (32u - n)));
}

static uint32_t load_be32(const uint8_t *p) {
    return ((uint32_t)p[0] << 24) | ((uint32_t)p[1] << 16) |
           ((uint32_t)p[2] << 8) | (uint32_t)p[3];
}

static void store_be32(uint8_t *p, uint32_t x) {
    p[0] = (uint8_t)(x >> 24);
    p[1] = (uint8_t)(x >> 16);
    p[2] = (uint8_t)(x >> 8);
    p[3] = (uint8_t)x;
}

static void store_be64(uint8_t *p, uint64_t x) {
    for (unsigned int i = 0; i < 8; ++i) {
        p[7u - i] = (uint8_t)(x >> (i * 8u));
    }
}

static void transform(vstodo_sha1_core_ctx *ctx, const uint8_t block[64]) {
    uint32_t w[80];
    for (unsigned int i = 0; i < 16; ++i) {
        w[i] = load_be32(block + (size_t)i * 4u);
    }
    for (unsigned int i = 16; i < 80; ++i) {
        w[i] = rol32(w[i - 3] ^ w[i - 8] ^ w[i - 14] ^ w[i - 16], 1);
    }

    uint32_t a = ctx->state[0], b = ctx->state[1], c = ctx->state[2];
    uint32_t d = ctx->state[3], e = ctx->state[4];
    for (unsigned int i = 0; i < 80; ++i) {
        uint32_t f, k;
        if (i < 20) {
            f = (b & c) | ((~b) & d);
            k = UINT32_C(0x5a827999);
        } else if (i < 40) {
            f = b ^ c ^ d;
            k = UINT32_C(0x6ed9eba1);
        } else if (i < 60) {
            f = (b & c) | (b & d) | (c & d);
            k = UINT32_C(0x8f1bbcdc);
        } else {
            f = b ^ c ^ d;
            k = UINT32_C(0xca62c1d6);
        }
        uint32_t temp = rol32(a, 5) + f + e + k + w[i];
        e = d;
        d = c;
        c = rol32(b, 30);
        b = a;
        a = temp;
    }
    ctx->state[0] += a;
    ctx->state[1] += b;
    ctx->state[2] += c;
    ctx->state[3] += d;
    ctx->state[4] += e;
}

void vstodo_sha1_core_init(vstodo_sha1_core_ctx *ctx) {
    if (ctx == NULL) return;
    ctx->state[0] = UINT32_C(0x67452301);
    ctx->state[1] = UINT32_C(0xefcdab89);
    ctx->state[2] = UINT32_C(0x98badcfe);
    ctx->state[3] = UINT32_C(0x10325476);
    ctx->state[4] = UINT32_C(0xc3d2e1f0);
    ctx->total_bytes = 0;
    ctx->block_len = 0;
    memset(ctx->block, 0, sizeof(ctx->block));
}

int vstodo_sha1_core_update(vstodo_sha1_core_ctx *ctx, const void *data, size_t len) {
    if (ctx == NULL || (data == NULL && len != 0)) return -1;
    if ((uint64_t)len > UINT64_MAX / 8u - ctx->total_bytes) return -1;
    const uint8_t *input = (const uint8_t *)data;
    ctx->total_bytes += (uint64_t)len;

    while (len != 0) {
        size_t available = sizeof(ctx->block) - ctx->block_len;
        size_t take = len < available ? len : available;
        memcpy(ctx->block + ctx->block_len, input, take);
        ctx->block_len += take;
        input += take;
        len -= take;
        if (ctx->block_len == sizeof(ctx->block)) {
            transform(ctx, ctx->block);
            ctx->block_len = 0;
        }
    }
    return 0;
}

int vstodo_sha1_core_final(const vstodo_sha1_core_ctx *ctx,
                           uint8_t digest[VSTODO_SHA1_CORE_DIGEST_SIZE]) {
    if (ctx == NULL || digest == NULL || ctx->block_len >= sizeof(ctx->block)) return -1;
    vstodo_sha1_core_ctx copy = *ctx;
    uint64_t bit_length = copy.total_bytes * 8u;
    copy.block[copy.block_len++] = 0x80u;

    if (copy.block_len > 56u) {
        memset(copy.block + copy.block_len, 0, sizeof(copy.block) - copy.block_len);
        transform(&copy, copy.block);
        copy.block_len = 0;
    }
    memset(copy.block + copy.block_len, 0, 56u - copy.block_len);
    store_be64(copy.block + 56u, bit_length);
    transform(&copy, copy.block);

    for (unsigned int i = 0; i < 5; ++i) store_be32(digest + (size_t)i * 4u, copy.state[i]);
    return 0;
}

int vstodo_sha1_core_sum(const void *data, size_t len,
                         uint8_t digest[VSTODO_SHA1_CORE_DIGEST_SIZE]) {
    vstodo_sha1_core_ctx ctx;
    vstodo_sha1_core_init(&ctx);
    if (vstodo_sha1_core_update(&ctx, data, len) != 0) return -1;
    return vstodo_sha1_core_final(&ctx, digest);
}

int vstodo_sha1_core_object_id(const char *type, const void *data, size_t len,
                               uint8_t digest[VSTODO_SHA1_CORE_DIGEST_SIZE]) {
    if (type == NULL || type[0] == '\0' || (data == NULL && len != 0)) return -1;
    for (const unsigned char *p = (const unsigned char *)type; *p != '\0'; ++p) {
        if (*p <= 0x20u || *p >= 0x7fu) return -1;
    }

    char header[64];
    size_t type_len = strlen(type);
    if (type_len + 2u >= sizeof(header)) return -1;
    memcpy(header, type, type_len);
    header[type_len] = ' ';
    size_t pos = type_len + 1u;
    size_t value = len;
    char digits[3u * sizeof(size_t) + 1u];
    size_t count = 0;
    do {
        digits[count++] = (char)('0' + (value % 10u));
        value /= 10u;
    } while (value != 0 && count < sizeof(digits));
    if (value != 0 || pos + count + 1u > sizeof(header)) return -1;
    while (count != 0) header[pos++] = digits[--count];
    header[pos++] = '\0';

    vstodo_sha1_core_ctx ctx;
    vstodo_sha1_core_init(&ctx);
    if (vstodo_sha1_core_update(&ctx, header, pos) != 0 ||
        vstodo_sha1_core_update(&ctx, data, len) != 0) return -1;
    return vstodo_sha1_core_final(&ctx, digest);
}
