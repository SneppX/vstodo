#include "../sha1_core.h"

#include <stdio.h>
#include <string.h>

static int expect_hex(const char *name, const uint8_t *digest, const char *expected) {
    static const char hex[] = "0123456789abcdef";
    char actual[41];
    for (size_t i = 0; i < VSTODO_SHA1_CORE_DIGEST_SIZE; ++i) {
        actual[i * 2u] = hex[digest[i] >> 4];
        actual[i * 2u + 1u] = hex[digest[i] & 15u];
    }
    actual[40] = '\0';
    if (strcmp(actual, expected) != 0) {
        fprintf(stderr, "%s: got %s, expected %s\n", name, actual, expected);
        return 1;
    }
    return 0;
}

int main(void) {
    uint8_t digest[VSTODO_SHA1_CORE_DIGEST_SIZE];
    int failures = 0;

    failures += vstodo_sha1_core_sum("", 0, digest) != 0;
    failures += expect_hex("empty", digest, "da39a3ee5e6b4b0d3255bfef95601890afd80709");

    failures += vstodo_sha1_core_sum("abc", 3, digest) != 0;
    failures += expect_hex("abc", digest, "a9993e364706816aba3e25717850c26c9cd0d89d");

    vstodo_sha1_core_ctx ctx;
    vstodo_sha1_core_init(&ctx);
    failures += vstodo_sha1_core_update(&ctx, "a", 1) != 0;
    failures += vstodo_sha1_core_update(&ctx, "b", 1) != 0;
    failures += vstodo_sha1_core_update(&ctx, "c", 1) != 0;
    failures += vstodo_sha1_core_final(&ctx, digest) != 0;
    failures += expect_hex("incremental", digest, "a9993e364706816aba3e25717850c26c9cd0d89d");

    failures += vstodo_sha1_core_object_id("blob", "hello\n", 6, digest) != 0;
    failures += expect_hex("git blob", digest, "ce013625030ba8dba906f756967f9e9ca394464a");

    failures += vstodo_sha1_core_object_id("blob", "", 0, digest) != 0;
    failures += expect_hex("empty git blob", digest, "e69de29bb2d1d6434b8b29ae775ad8c2e48c5391");

    if (vstodo_sha1_core_update(NULL, "x", 1) == 0) ++failures;
    if (vstodo_sha1_core_sum(NULL, 1, digest) == 0) ++failures;
    if (vstodo_sha1_core_object_id("bad type", "", 0, digest) == 0) ++failures;

    if (failures != 0) {
        fprintf(stderr, "SHA-1 core: %d check(s) failed\n", failures);
        return 1;
    }
    puts("SHA-1 core: all checks passed");
    return 0;
}
