#!/usr/bin/env node
"use strict";

const crypto = require("crypto");
const fs = require("fs");
const path = require("path");
const https = require("https");
const { Transform } = require("stream");
const { pipeline } = require("stream/promises");
const { spawnSync } = require("child_process");

const pkg = require("./package.json");
const version = process.env.VSTODO_VERSION || pkg.version;
const repo = process.env.VSTODO_REPO || "SneppX/vstodo";
const MAX_ARCHIVE_BYTES = 256 * 1024 * 1024;
const MAX_MANIFEST_BYTES = 1024 * 1024;
const MAX_ARCHIVE_ENTRIES = 16;
const REQUEST_TIMEOUT_MS = 30_000;
const MAX_REDIRECTS = 10;

function validateReleaseVersion(value) {
  if (typeof value !== "string" || !/^[0-9]+\.[0-9]+\.[0-9]+(?:-[0-9A-Za-z.-]+)?(?:\+[0-9A-Za-z.-]+)?$/.test(value)) {
    throw new Error(`Invalid VSTodo release version: ${value}`);
  }
  return value;
}

function validateRepository(value) {
  const parts = typeof value === "string" ? value.split("/") : [];
  if (parts.length !== 2 || parts.some((part) => part === "." || part === ".." || !/^[A-Za-z0-9_.-]+$/.test(part))) {
    throw new Error("VSTODO_REPO must use the owner/repository format.");
  }
  return value;
}

function platformAsset() {
  const platform = process.platform;
  const arch = process.arch;
  const goos = { darwin: "darwin", linux: "linux", win32: "windows" }[platform];
  const goarch = { x64: "amd64", arm64: "arm64" }[arch];
  if (!goos || !goarch) throw new Error(`Unsupported platform: ${platform}/${arch}`);
  const ext = platform === "win32" ? "zip" : "tar.gz";
  const name = `vstodo_${version}_${goos}_${goarch}.${ext}`;
  const base = `https://github.com/${repo}/releases/download/v${version}/`;
  return { name, url: new URL(name, base).toString(), manifestURL: new URL("checksums.txt", base).toString(), ext };
}

function assertTrustedHTTPSURL(value) {
  const url = value instanceof URL ? value : new URL(value);
  const host = url.hostname.toLowerCase();
  if (url.protocol !== "https:" || url.username || url.password ||
      (host !== "github.com" && !host.endsWith(".githubusercontent.com"))) {
    throw new Error(`Refusing untrusted download redirect: ${url.origin}`);
  }
  return url;
}

function getResponse(value, redirects = 0) {
  const url = assertTrustedHTTPSURL(value);
  if (redirects > MAX_REDIRECTS) return Promise.reject(new Error("Download exceeded the redirect limit."));
  return new Promise((resolve, reject) => {
    const req = https.get(url, { headers: { "User-Agent": "vstodo-npm-installer" } }, (res) => {
      if ([301, 302, 303, 307, 308].includes(res.statusCode)) {
        const location = res.headers.location;
        res.resume();
        if (!location) return reject(new Error("Download redirect did not include a location."));
        let next;
        try { next = assertTrustedHTTPSURL(new URL(location, url)); } catch (err) { return reject(err); }
        getResponse(next, redirects + 1).then(resolve, reject);
        return;
      }
      resolve(res);
    });
    req.setTimeout(REQUEST_TIMEOUT_MS, () => req.destroy(new Error("Download request timed out.")));
    req.on("error", reject);
  });
}

async function readText(url, maxBytes) {
  const res = await getResponse(url);
  if (res.statusCode !== 200) {
    res.resume();
    throw new Error(`Request failed with HTTP ${res.statusCode}.`);
  }
  const chunks = [];
  let total = 0;
  for await (const chunk of res) {
    total += chunk.length;
    if (total > maxBytes) {
      res.destroy();
      throw new Error("Download response exceeded its size limit.");
    }
    chunks.push(chunk);
  }
  return Buffer.concat(chunks).toString("utf8");
}

function checksumFor(manifest, assetName) {
  for (const line of manifest.split(/\r?\n/)) {
    const match = /^([a-fA-F0-9]{64})\s+\*?(.+?)\s*$/.exec(line);
    if (match && path.posix.basename(match[2]) === assetName) return match[1].toLowerCase();
  }
  throw new Error(`No SHA-256 checksum found for ${assetName} in checksums.txt.`);
}

async function sha256File(filePath) {
  const hash = crypto.createHash("sha256");
  for await (const chunk of fs.createReadStream(filePath)) hash.update(chunk);
  return hash.digest("hex");
}

async function download(url, dest) {
  const res = await getResponse(url);
  if (res.statusCode !== 200) {
    res.resume();
    throw new Error(`Download failed with HTTP ${res.statusCode}.`);
  }
  const declaredLength = Number(res.headers["content-length"] || 0);
  if (declaredLength > MAX_ARCHIVE_BYTES) {
    res.destroy();
    throw new Error("Release archive exceeds the 256 MiB safety limit.");
  }
  let total = 0;
  const limiter = new Transform({
    transform(chunk, encoding, callback) {
      total += chunk.length;
      callback(total > MAX_ARCHIVE_BYTES ? new Error("Release archive exceeds the 256 MiB safety limit.") : null, chunk);
    },
  });
  try {
    await pipeline(res, limiter, fs.createWriteStream(dest, { flags: "wx", mode: 0o600 }));
  } catch (err) {
    try { fs.unlinkSync(dest); } catch {}
    throw err;
  }
}

function allowedArchiveNames(platform) {
  const binary = platform === "win32" ? "vstodo.exe" : "vstodo";
  const installer = platform === "win32" ? "vstodo-installer.exe" : "vstodo-installer";
  return new Set([binary, installer, "LICENSE", "README.md"]);
}

function validateArchiveName(name, allowed) {
  if (typeof name !== "string" || name.length === 0 || name.length > 128 ||
      name.includes("\\") || name.includes("/") || name.includes("\0") ||
      /[\x00-\x1f\x7f]/.test(name) || name === "." || name === ".." ||
      path.isAbsolute(name) || !allowed.has(name)) {
    throw new Error(`Unsafe or unexpected archive entry: ${JSON.stringify(name)}`);
  }
}

function findZipEndRecord(data) {
  const min = Math.max(0, data.length - 22 - 0xffff);
  for (let i = data.length - 22; i >= min; i--) {
    if (data.readUInt32LE(i) === 0x06054b50) {
      const commentLength = data.readUInt16LE(i + 20);
      if (i + 22 + commentLength === data.length) return i;
    }
  }
  throw new Error("ZIP archive has no valid end-of-central-directory record.");
}

function validateZipArchive(data, allowed) {
  if (!Buffer.isBuffer(data) || data.length < 22 || data.length > MAX_ARCHIVE_BYTES) throw new Error("Invalid ZIP archive size.");
  const end = findZipEndRecord(data);
  if (data.readUInt16LE(end + 4) !== 0 || data.readUInt16LE(end + 6) !== 0) throw new Error("Multi-disk ZIP archives are not supported.");
  const diskEntries = data.readUInt16LE(end + 8);
  const totalEntries = data.readUInt16LE(end + 10);
  const centralSize = data.readUInt32LE(end + 12);
  const centralOffset = data.readUInt32LE(end + 16);
  if (diskEntries !== totalEntries || totalEntries === 0 || totalEntries > MAX_ARCHIVE_ENTRIES ||
      centralSize === 0xffffffff || centralOffset === 0xffffffff ||
      centralOffset + centralSize !== end) throw new Error("ZIP archive directory is invalid or exceeds its limits.");
  const seen = new Set();
  let offset = centralOffset;
  let expandedBytes = 0;
  for (let i = 0; i < totalEntries; i++) {
    if (offset + 46 > end || data.readUInt32LE(offset) !== 0x02014b50) throw new Error("ZIP central directory entry is malformed.");
    const madeBy = data.readUInt16LE(offset + 4);
    const flags = data.readUInt16LE(offset + 8);
    const method = data.readUInt16LE(offset + 10);
    const compressedSize = data.readUInt32LE(offset + 20);
    const uncompressedSize = data.readUInt32LE(offset + 24);
    const nameLength = data.readUInt16LE(offset + 28);
    const extraLength = data.readUInt16LE(offset + 30);
    const commentLength = data.readUInt16LE(offset + 32);
    const diskStart = data.readUInt16LE(offset + 34);
    const externalAttributes = data.readUInt32LE(offset + 38);
    const localOffset = data.readUInt32LE(offset + 42);
    const endEntry = offset + 46 + nameLength + extraLength + commentLength;
    if (endEntry > end || diskStart !== 0 || compressedSize === 0xffffffff ||
        uncompressedSize === 0xffffffff || localOffset === 0xffffffff ||
        (flags & 1) !== 0 || ![0, 8].includes(method)) throw new Error("ZIP entry uses unsupported or unsafe features.");
    const nameBytes = data.subarray(offset + 46, offset + 46 + nameLength);
    const name = nameBytes.toString("utf8");
    if (!Buffer.from(name, "utf8").equals(nameBytes)) throw new Error("ZIP entry name is not valid UTF-8.");
    validateArchiveName(name, allowed);
    if (seen.has(name)) throw new Error(`ZIP archive contains duplicate entry: ${name}`);
    seen.add(name);
    const hostOS = madeBy >>> 8;
    const unixMode = externalAttributes >>> 16;
    const dosAttributes = externalAttributes & 0xffff;
    const fileType = unixMode & 0o170000;
    if ((hostOS === 3 && fileType !== 0 && fileType !== 0o100000) ||
        (dosAttributes & 0x10) !== 0 || (dosAttributes & 0x400) !== 0) {
      throw new Error(`ZIP archive contains a non-regular file or reparse point: ${name}`);
    }
    expandedBytes += uncompressedSize;
    if (expandedBytes > MAX_ARCHIVE_BYTES) throw new Error("ZIP archive expands beyond the 256 MiB safety limit.");
    if (localOffset + 30 > data.length || data.readUInt32LE(localOffset) !== 0x04034b50) throw new Error("ZIP local file header is invalid.");
    const localFlags = data.readUInt16LE(localOffset + 6);
    const localMethod = data.readUInt16LE(localOffset + 8);
    const localCompressedSize = data.readUInt32LE(localOffset + 18);
    const localUncompressedSize = data.readUInt32LE(localOffset + 22);
    const localNameLength = data.readUInt16LE(localOffset + 26);
    const localExtraLength = data.readUInt16LE(localOffset + 28);
    const localName = data.subarray(localOffset + 30, localOffset + 30 + localNameLength);
    if (!localName.equals(nameBytes) || localFlags !== flags || localMethod !== method ||
        ((flags & 0x08) === 0 && (localCompressedSize !== compressedSize || localUncompressedSize !== uncompressedSize)) ||
        localOffset + 30 + localNameLength + localExtraLength + compressedSize > centralOffset) {
      throw new Error(`ZIP local and central headers disagree for ${name}`);
    }
    offset = endEntry;
  }
  if (offset !== end || !seen.has(process.platform === "win32" ? "vstodo.exe" : "vstodo")) {
    throw new Error("ZIP archive is missing the VSTodo executable or has trailing directory data.");
  }
  return [...seen];
}

function runListing(command, args) {
  const result = spawnSync(command, args, { encoding: "utf8", maxBuffer: 1024 * 1024 });
  if (result.error) throw result.error;
  if (result.status !== 0) throw new Error(result.stderr || `${command} failed while inspecting archive.`);
  return result.stdout;
}

function validateTarArchive(archive, allowed) {
  const names = runListing("tar", ["-tzf", archive]).split(/\r?\n/).filter(Boolean);
  const details = runListing("tar", ["-tvzf", archive]).split(/\r?\n/).filter(Boolean);
  if (names.length === 0 || names.length > MAX_ARCHIVE_ENTRIES || details.length !== names.length) {
    throw new Error("Tar archive contains an invalid number of entries.");
  }
  const seen = new Set();
  let expandedBytes = 0;
  for (let i = 0; i < names.length; i++) {
    const name = names[i];
    validateArchiveName(name, allowed);
    if (seen.has(name)) throw new Error(`Tar archive contains duplicate entry: ${name}`);
    seen.add(name);
    if (!details[i].startsWith("-")) throw new Error(`Tar archive contains a link or non-regular file: ${name}`);
    if (!details[i].endsWith(name)) throw new Error(`Tar archive listing could not be safely parsed: ${name}`);
    const dateMatch = /\s(?:\d{4}-\d{2}-\d{2}|Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec)\s/.exec(details[i]);
    if (!dateMatch) throw new Error(`Tar archive entry metadata could not be validated: ${name}`);
    const metadata = details[i].slice(0, dateMatch.index).trim().split(/\s+/);
    const sizeField = metadata[metadata.length - 1];
    if (!/^\d+$/.test(sizeField || "")) throw new Error(`Tar archive entry size could not be validated: ${name}`);
    expandedBytes += Number(sizeField);
    if (!Number.isSafeInteger(expandedBytes) || expandedBytes > MAX_ARCHIVE_BYTES) {
      throw new Error("Tar archive expands beyond the 256 MiB safety limit.");
    }
  }
  if (!seen.has("vstodo")) throw new Error("Tar archive is missing the VSTodo executable.");
  return names;
}

function extract(archive, ext, outDir) {
  fs.mkdirSync(outDir, { recursive: false, mode: 0o700 });
  if (ext === "zip") {
    if (process.platform === "win32") {
      const command = `Expand-Archive -Force -LiteralPath '${archive.replace(/'/g, "''")}' -DestinationPath '${outDir.replace(/'/g, "''")}'`;
      const r = spawnSync("powershell", ["-NoProfile", "-NonInteractive", "-Command", command], { stdio: "inherit" });
      if (r.status !== 0) throw new Error("Failed to extract zip");
      return;
    }
    const r = spawnSync("unzip", ["-o", archive, "-d", outDir], { stdio: "inherit" });
    if (r.status !== 0) throw new Error("Failed to extract zip (unzip required)");
    return;
  }
  const r = spawnSync("tar", ["-xzf", archive, "-C", outDir], { stdio: "inherit" });
  if (r.status !== 0) throw new Error("Failed to extract tar.gz");
}

function replaceVendorDirectory(staging, vendorDir) {
  const parent = path.dirname(vendorDir);
  const backup = path.join(parent, `.vendor-backup-${process.pid}-${Date.now()}`);
  let hadVendor = false;
  try {
    const existing = fs.lstatSync(vendorDir);
    if (existing.isSymbolicLink() || !existing.isDirectory()) throw new Error("Refusing to replace a non-directory or symlink vendor path.");
    hadVendor = true;
  } catch (err) {
    if (err.code !== "ENOENT") throw err;
  }
  if (hadVendor) fs.renameSync(vendorDir, backup);
  try {
    fs.renameSync(staging, vendorDir);
  } catch (err) {
    if (hadVendor) fs.renameSync(backup, vendorDir);
    throw err;
  }
  if (hadVendor) fs.rmSync(backup, { recursive: true, force: true });
}

async function main() {
  if (version === "0.0.0") {
    console.log("vstodo npm wrapper: development version (0.0.0), skipping binary download.");
    console.log("Install a released version or set VSTODO_VERSION to download a binary.");
    return;
  }
  validateReleaseVersion(version);
  validateRepository(repo);
  const { name, url, manifestURL, ext } = platformAsset();
  const vendorDir = path.join(__dirname, "vendor");
  const archive = path.join(__dirname, name);
  try { fs.rmSync(archive, { force: true }); } catch {}
  const stagingRoot = fs.mkdtempSync(path.join(__dirname, ".vstodo-install-"));
  const stagingVendor = path.join(stagingRoot, "vendor");
  console.log(`Downloading and verifying ${name}`);
  try {
    const manifest = await readText(manifestURL, MAX_MANIFEST_BYTES);
    const expected = checksumFor(manifest, name);
    await download(url, archive);
    const actual = await sha256File(archive);
    if (!crypto.timingSafeEqual(Buffer.from(actual, "hex"), Buffer.from(expected, "hex"))) {
      throw new Error(`SHA-256 verification failed for ${name}; refusing to install the binary.`);
    }
    const allowed = allowedArchiveNames(process.platform);
    if (ext === "zip") validateZipArchive(fs.readFileSync(archive), allowed);
    else validateTarArchive(archive, allowed);
    extract(archive, ext, stagingVendor);
    const binName = process.platform === "win32" ? "vstodo.exe" : "vstodo";
    const binPath = path.join(stagingVendor, binName);
    const extractedEntries = fs.readdirSync(stagingVendor, { withFileTypes: true });
    if (extractedEntries.length === 0 || extractedEntries.length > MAX_ARCHIVE_ENTRIES) {
      throw new Error("Extracted archive contains an invalid number of files.");
    }
    let extractedBytes = 0;
    for (const entry of extractedEntries) {
      validateArchiveName(entry.name, allowed);
      const entryPath = path.join(stagingVendor, entry.name);
      const stat = fs.lstatSync(entryPath);
      if (entry.isSymbolicLink() || !stat.isFile()) {
        throw new Error(`Extracted archive contains a non-regular file: ${entry.name}`);
      }
      extractedBytes += stat.size;
      if (!Number.isSafeInteger(extractedBytes) || extractedBytes > MAX_ARCHIVE_BYTES) {
        throw new Error("Extracted archive exceeds the 256 MiB safety limit.");
      }
    }
    const stat = fs.lstatSync(binPath);
    if (stat.isSymbolicLink() || !stat.isFile()) throw new Error("Downloaded VSTodo executable is not a regular file.");
    if (process.platform !== "win32") fs.chmodSync(binPath, 0o755);
    replaceVendorDirectory(stagingVendor, vendorDir);
    console.log(`vstodo installed and checksum-verified: ${path.join(vendorDir, binName)}`);
  } finally {
    try { fs.unlinkSync(archive); } catch {}
    try { fs.rmSync(stagingRoot, { recursive: true, force: true }); } catch {}
  }
}

if (require.main === module) {
  main().catch((err) => {
    console.error(err.message);
    process.exit(1);
  });
}

module.exports = {
  validateReleaseVersion,
  validateRepository,
  assertTrustedHTTPSURL,
  checksumFor,
  validateArchiveName,
  validateZipArchive,
};
