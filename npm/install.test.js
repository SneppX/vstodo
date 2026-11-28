"use strict";

const test = require("node:test");
const assert = require("node:assert/strict");
const {
  validateReleaseVersion,
  validateRepository,
  assertTrustedHTTPSURL,
  checksumFor,
} = require("./install");

test("accepts stable and prerelease versions", () => {
  assert.equal(validateReleaseVersion("1.2.3"), "1.2.3");
  assert.equal(validateReleaseVersion("1.2.3-rc.1"), "1.2.3-rc.1");
});

test("rejects unsafe release version strings", () => {
  for (const value of ["../latest", "1.2", "v1.2.3", "1.2.3/../../x", ""]) {
    assert.throws(() => validateReleaseVersion(value));
  }
});

test("validates GitHub repository coordinates", () => {
  assert.equal(validateRepository("SneppX/vstodo"), "SneppX/vstodo");
  assert.throws(() => validateRepository("https://example.com/repo"));
  assert.throws(() => validateRepository("../vstodo"));
});

test("accepts HTTPS GitHub release and CDN URLs only", () => {
  assert.equal(assertTrustedHTTPSURL("https://github.com/SneppX/vstodo").hostname, "github.com");
  assert.equal(assertTrustedHTTPSURL("https://release-assets.githubusercontent.com/file").hostname, "release-assets.githubusercontent.com");
  for (const value of [
    "http://github.com/SneppX/vstodo",
    "https://example.com/file",
    "https://user:pass@github.com/file",
  ]) {
    assert.throws(() => assertTrustedHTTPSURL(value));
  }
});

test("reads the exact archive checksum from a GoReleaser manifest", () => {
  const expected = "a".repeat(64);
  const manifest = `${expected}  vstodo_0.2.0_linux_amd64.tar.gz\n${"b".repeat(64)}  checksums.txt\n`;
  assert.equal(checksumFor(manifest, "vstodo_0.2.0_linux_amd64.tar.gz"), expected);
  assert.throws(() => checksumFor(manifest, "vstodo_0.2.0_linux_arm64.tar.gz"), /No SHA-256 checksum/);
});
