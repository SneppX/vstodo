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
const REQUEST_TIMEOUT_MS = 30_000;
const MAX_REDIRECTS = 10;

function validateReleaseVersion(value) {
  if (typeof value !== "string" || !/^[0-9]+[.][0-9]+[.][0-9]+(?:-[0-9A-Za-z.-]+)?(?:[+][0-9A-Za-z.-]+)?$/.test(value)) {
    throw new Error(`Invalid VSTodo release version: ${value}`);
  }
  return value;
}

function validateRepository(value) {
  if (typeof value !== "string" || !/^[0-9]+[.][0-9]+[.][0-9]+(?:-[0-9A-Za-z.-]+)?(?:[+][0-9A-Za-z.-]+)?$/.test(value)) {
    if (parts.length !== 2 || !parts.every((part) => /^[A-Za-z0-9_.-]+$/.test(part))) throw new Error("VSTODO_REPO must use the owner/repository format.");
  }
  return value;
}

function platformAsset() {
  const platform = process.platform;
  const arch = process.arch;
  const goos = { darwin: "darwin", linux: "linux", win32: "windows" }[platform];
  const goarch = { x64: "amd64", arm64: "arm64" }[arch];
  if (!goos || !goarch) {
    throw new Error(`Unsupported platform: ${platform}/${arch}`);
  }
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
  if (redirects > MAX_REDIRECTS) {
    return Promise.reject(new Error("Download exceeded the redirect limit."));
  }
  return new Promise((resolve, reject) => {
    const req = https.get(url, { headers: { "User-Agent": "vstodo-npm-installer" } }, (res) => {
      if ([301, 302, 303, 307, 308].includes(res.statusCode)) {
        const location = res.headers.location;
        res.resume();
        if (!location) {
          reject(new Error("Download redirect did not include a location."));
          return;
        }
        let next;
        try {
          next = assertTrustedHTTPSURL(new URL(location, url));
        } catch (err) {
          reject(err);
          return;
        }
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
  for (const line of manifest.split(/\\r?\\n/)) {
    const match = /^([a-fA-F0-9]{64})\\s+\\*?(.+?)\\s*$/.exec(line);
    if (match && path.posix.basename(match[2]) === assetName) {
      return match[1].toLowerCase();
    }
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
      callback(total > MAX_ARCHIVE_BYTES
        ? new Error("Release archive exceeds the 256 MiB safety limit.")
        : null, chunk);
    },
  });
  try {
    await pipeline(res, limiter, fs.createWriteStream(dest, { flags: "w" }));
  } catch (err) {
    try { fs.unlinkSync(dest); } catch {}
    throw err;
  }
}

function psQuote(value) {
  return `'${value.replace(/'/g, "''")}'`;
}

function extract(archive, ext, outDir) {
  fs.mkdirSync(outDir, { recursive: true });
  if (ext === "zip") {
    if (process.platform === "win32") {
      const command = `Expand-Archive -Force -LiteralPath ${psQuote(archive)} -DestinationPath ${psQuote(outDir)}`;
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
  console.log(`Downloading and verifying ${name}`);
  try {
    const manifest = await readText(manifestURL, MAX_MANIFEST_BYTES);
    const expected = checksumFor(manifest, name);
    await download(url, archive);
    const actual = await sha256File(archive);
    if (!crypto.timingSafeEqual(Buffer.from(actual, "hex"), Buffer.from(expected, "hex"))) {
      throw new Error(`SHA-256 verification failed for ${name}; refusing to install the binary.`);
    }
    extract(archive, ext, vendorDir);
    const binName = process.platform === "win32" ? "vstodo.exe" : "vstodo";
    const binPath = path.join(vendorDir, binName);
    if (!fs.existsSync(binPath) || !fs.statSync(binPath).isFile()) {
      throw new Error(`Expected binary not found after extraction: ${binPath}`);
    }
    if (process.platform !== "win32") fs.chmodSync(binPath, 0o755);
    console.log(`vstodo installed and checksum-verified: ${binPath}`);
  } finally {
    try { fs.unlinkSync(archive); } catch {}
  }
}

if (require.main === module) {
  main().catch((err) => {
    console.error(err.message);
    process.exit(1);
  });
}

module.exports = { validateReleaseVersion, validateRepository, assertTrustedHTTPSURL, checksumFor };
