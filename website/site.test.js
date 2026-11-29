"use strict";

const test = require("node:test");
const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const { spawnSync } = require("node:child_process");

const root = path.resolve(__dirname, "..");
const website = path.join(root, "website");
const deployed = path.join(root, "docs");
const pages = ["index.html", "download.html", "docs.html", "releases.html", "style.css", "download.js", "favicon.svg"];

test("website source and GitHub Pages deployment stay in sync", () => {
  for (const file of pages) {
    assert.equal(
      fs.readFileSync(path.join(website, file), "utf8"),
      fs.readFileSync(path.join(deployed, file), "utf8"),
      `${file} differs between website/ and docs/`
    );
  }
});

test("website pages reference existing local files and valid local anchors", () => {
  for (const file of pages.filter((name) => name.endsWith(".html"))) {
    const html = fs.readFileSync(path.join(website, file), "utf8");
    const ids = new Set([...html.matchAll(/\bid=["']([^"']+)["']/g)].map((match) => match[1]));
    for (const match of html.matchAll(/\bhref=["']([^"']+)["']/g)) {
      const href = match[1];
      if (href.startsWith("#")) {
        assert.ok(ids.has(href.slice(1)), `${file} links to missing anchor ${href}`);
      } else if (!/^(?:https?:|mailto:|tel:|data:)/i.test(href)) {
        const localPath = href.split("#", 1)[0].split("?", 1)[0];
        if (localPath) assert.ok(fs.existsSync(path.join(website, localPath)), `${file} links to missing file ${href}`);
      }
    }
  }
});

test("release download JavaScript has valid syntax in both site copies", () => {
  for (const file of [path.join(website, "download.js"), path.join(deployed, "download.js")]) {
    const result = spawnSync(process.execPath, ["--check", file], { encoding: "utf8" });
    assert.equal(result.status, 0, result.stderr || `${file} failed syntax validation`);
  }
});

test("download page exposes supported desktop and Unix platform choices", () => {
  const html = fs.readFileSync(path.join(website, "download.html"), "utf8");
  const script = fs.readFileSync(path.join(website, "download.js"), "utf8");
  assert.match(html, /id="platform"/);
  assert.match(html, /id="architecture"/);
  assert.match(html, /id="download-results"/);
  assert.match(html, /id="checksum-link"/);
  for (const platform of ["windows", "macos", "linux", "freebsd", "openbsd", "netbsd", "dragonfly", "illumos", "solaris"]) {
    assert.ok(html.includes(`value="${platform}"`), `missing platform selector option: ${platform}`);
  }
  assert.ok(script.includes("vstodo_${version}_${platform}_${arch}.tar.gz"), "missing portable Unix archive mapping");
  assert.ok(script.includes("vstodo-setup-${version}-windows-${arch}.exe"), "missing architecture-specific Windows EXE installer mapping");
  assert.ok(script.includes("vstodo-${version}-windows-${arch}.msi"), "missing architecture-specific Windows MSI mapping");
  assert.ok(script.includes("function updateArchitectureOptions()"), "architecture selector must disable unsupported ARM64 targets");
});


test("download page documents the published npm package and updater", () => {
  const html = fs.readFileSync(path.join(website, "download.html"), "utf8");
  assert.match(html, /npm install -g vstodo/);
  assert.match(html, /vstodo --update/);
  assert.doesNotMatch(html, /publication is pending/i);
});

test("documentation explains global help, fsck and release updates", () => {
  const html = fs.readFileSync(path.join(website, "docs.html"), "utf8");
  assert.match(html, /vstodo --help/);
  assert.match(html, /vstodo --update --check/);
  assert.match(html, /vstodo fsck/);
});
