"use strict";

const test = require("node:test");
const assert = require("node:assert/strict");
const {
  validateReleaseVersion,
  validateRepository,
  assertTrustedHTTPSURL,
  checksumFor,
  validateArchiveName,
  validateZipArchive,
} = require("./install");


function makeZip(entries) {
  const local = [], central = [];
  let offset = 0;
  for (const entry of entries) {
    const name = Buffer.from(entry.name, "utf8");
    const body = Buffer.from(entry.body || "x");
    const header = Buffer.alloc(30);
    header.writeUInt32LE(0x04034b50, 0);
    header.writeUInt16LE(20, 4);
    header.writeUInt16LE(0x800, 6);
    header.writeUInt16LE(name.length, 26);
    header.writeUInt32LE(body.length, 18);
    header.writeUInt32LE(body.length, 22);
    local.push(header, name, body);
    const dir = Buffer.alloc(46);
    dir.writeUInt32LE(0x02014b50, 0);
    dir.writeUInt16LE((3 << 8) | 20, 4);
    dir.writeUInt16LE(20, 6);
    dir.writeUInt16LE(0x800, 8);
    dir.writeUInt16LE(name.length, 28);
    dir.writeUInt32LE(body.length, 20);
    dir.writeUInt32LE(body.length, 24);
    dir.writeUInt32LE((((entry.mode || 0o100755) * 0x10000) | (entry.dosAttributes || 0)) >>> 0, 38);
    dir.writeUInt32LE(offset, 42);
    central.push(dir, name);
    offset += header.length + name.length + body.length;
  }
  const directory = Buffer.concat(central);
  const end = Buffer.alloc(22);
  end.writeUInt32LE(0x06054b50, 0);
  end.writeUInt16LE(entries.length, 8);
  end.writeUInt16LE(entries.length, 10);
  end.writeUInt32LE(directory.length, 12);
  end.writeUInt32LE(offset, 16);
  return Buffer.concat([...local, directory, end]);
}

const binaryName = process.platform === "win32" ? "vstodo.exe" : "vstodo";
const allowed = new Set([binaryName, "vstodo-installer", "vstodo-installer.exe", "LICENSE", "README.md"]);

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
  const manifest = [
    expected + "  vstodo_0.2.0_linux_amd64.tar.gz",
    "b".repeat(64) + "  checksums.txt",
  ].join(String.fromCharCode(10));
  assert.equal(checksumFor(manifest, "vstodo_0.2.0_linux_amd64.tar.gz"), expected);
  assert.throws(() => checksumFor(manifest, "vstodo_0.2.0_linux_arm64.tar.gz"), /No SHA-256 checksum/);
});

test("rejects traversal, absolute, nested, and unexpected archive paths", () => {
  for (const name of ["../vstodo", "/vstodo", "C:\\vstodo.exe", "folder/vstodo", "folder\\vstodo", "evil.txt"]) {
    assert.throws(() => validateArchiveName(name, allowed));
  }
});

test("accepts a regular ZIP archive with the expected executable", () => {
  const entries = [{ name: binaryName, body: "binary" }, { name: "LICENSE", body: "license" }];
  assert.deepEqual(validateZipArchive(makeZip(entries), allowed), entries.map((entry) => entry.name));
});

test("rejects ZIP symlinks, Windows reparse points, and duplicate entries", () => {
  assert.throws(() => validateZipArchive(makeZip([{ name: binaryName, mode: 0o120777 }]), allowed), /non-regular file/);
  assert.throws(() => validateZipArchive(makeZip([{ name: binaryName, dosAttributes: 0x400 }]), allowed), /reparse point/);
  assert.throws(() => validateZipArchive(makeZip([{ name: binaryName }, { name: binaryName }]), allowed), /duplicate/);
  assert.throws(() => validateZipArchive(makeZip([{ name: "../" + binaryName }]), allowed), /Unsafe/);
});

test("rejects ZIP archives that declare excessive expanded size", () => {
  const archive = makeZip([{ name: binaryName, body: "small" }]);
  const central = archive.indexOf(Buffer.from([0x50, 0x4b, 0x01, 0x02]));
  archive.writeUInt32LE(256 * 1024 * 1024 + 1, central + 24);
  assert.throws(() => validateZipArchive(archive, allowed), /expands beyond/);
});


test("npm installation does not depend on lifecycle scripts", () => {
  const packageJson = require("./package.json");
  assert.equal(packageJson.scripts, undefined);
});
