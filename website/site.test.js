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
  assert.match(html, /id="attestation-link"/);
  assert.ok(script.includes("attestation.sigstore.json"), "missing signed provenance asset mapping");
  for (const platform of ["windows", "macos", "linux", "freebsd", "openbsd", "netbsd", "dragonfly", "illumos", "solaris"]) {
    assert.ok(html.includes(`value="${platform}"`), `missing platform selector option: ${platform}`);
  }
  assert.ok(script.includes("vstodo_${version}_${platform}_${arch}.tar.gz"), "missing portable Unix archive mapping");
  assert.ok(script.includes("vstodo-setup-${version}-windows-${arch}.exe"), "missing architecture-specific Windows EXE installer mapping");
  assert.ok(script.includes("vstodo-${version}-windows-${arch}.msi"), "missing architecture-specific Windows MSI mapping");
  assert.ok(script.includes("function updateArchitectureOptions()"), "architecture selector must disable unsupported ARM64 targets");
});


test("documentation explains global help, fsck and release updates", () => {
  const html = fs.readFileSync(path.join(website, "docs.html"), "utf8");
  assert.match(html, /vstodo --help/);
  assert.match(html, /vstodo --update --check/);
  assert.match(html, /vstodo fsck/);
});

test("project licensing is consistently Apache License 2.0", () => {
  const license = fs.readFileSync(path.join(root, "LICENSE"), "utf8");
  const readme = fs.readFileSync(path.join(root, "README.md"), "utf8");
  const contributing = fs.readFileSync(path.join(root, "CONTRIBUTING.md"), "utf8");
  assert.match(license, /Apache License[\s\S]*?Version 2\.0/);
  assert.match(readme, /Apache License 2\.0/);
  assert.match(contributing, /Apache License 2\.0/);
  for (const file of ["index.html", "docs.html", "download.html", "releases.html"]) {
    const html = fs.readFileSync(path.join(website, file), "utf8");
    assert.match(html, /Apache License 2\.0/);
    assert.doesNotMatch(html, /MIT licensed|MIT License|<strong>MIT<\/strong>/i);
  }
});

test("contributor guide documents the explicit maintainer release process", () => {
  const contributing = fs.readFileSync(path.join(root, "CONTRIBUTING.md"), "utf8");
  assert.match(contributing, /Maintainer Release Process/);
  assert.match(contributing, /annotated semantic-version tag/);
  assert.match(contributing, /authorize_release/);
  assert.match(contributing, /Pushing a tag alone does not publish a release/);
});
test("native release requires explicit authorization and attests every asset", () => {
  const releaseWorkflow = fs.readFileSync(path.join(root, ".github", "workflows", "release.yml"), "utf8");
  const automaticTagWorkflow = path.join(root, ".github", "workflows", "release-tag.yml");
  assert.match(releaseWorkflow, /workflow_dispatch:/);
  assert.match(releaseWorkflow, /authorize_release:[\s\S]*?type: boolean[\s\S]*?default: false/);
  assert.match(releaseWorkflow, /AUTHORIZE_RELEASE: \$\{\{ inputs\.authorize_release \}\}/);
  assert.match(releaseWorkflow, /if \[\[ "\$AUTHORIZE_RELEASE" != "true" \]\]; then/);
  assert.match(releaseWorkflow, /test "\$GITHUB_REF_TYPE" = "tag"/);
  assert.match(releaseWorkflow, /test "\$RELEASE_TAG" = "\$GITHUB_REF_NAME"/);
  assert.match(releaseWorkflow, /git cat-file -t "\$tag_object"/);
  assert.match(releaseWorkflow, /git merge-base --is-ancestor/);
  assert.doesNotMatch(releaseWorkflow, /^\s+tags:/m, "tag pushes must not publish automatically");
  assert.match(releaseWorkflow, /needs: authorize-release/);
  assert.match(releaseWorkflow, /needs\.authorize-release\.result == 'success'/);
  assert.match(releaseWorkflow, /actions\/attest@1e69f48acb82d1966a394da916b4c1698aa569d6/);
  assert.match(releaseWorkflow, /subject-path: dist\/\*/);
  assert.match(releaseWorkflow, /gh attestation verify/);
  assert.match(releaseWorkflow, /attestation\.sigstore\.json/);
  assert.equal(fs.existsSync(automaticTagWorkflow), false, "release tags must not be created automatically after ordinary CI");
});;;

test("release checksum regeneration removes a previous attestation bundle", () => {
  const releaseWorkflow = fs.readFileSync(path.join(root, ".github", "workflows", "release.yml"), "utf8");
  assert.match(releaseWorkflow, /rm -f checksums\.txt attestation\.sigstore\.json/);
});


test("release provenance verification requires patched GitHub CLI", () => {
  const releaseWorkflow = fs.readFileSync(path.join(root, ".github", "workflows", "release.yml"), "utf8");
  const gate = releaseWorkflow.indexOf("Verify patched GitHub CLI for provenance");
  const verify = releaseWorkflow.indexOf("gh attestation verify");
  assert.ok(gate >= 0 && verify > gate, "the patched CLI gate must run before attestation verification");
  assert.match(releaseWorkflow, /2\.102\.0/);
  assert.doesNotMatch(releaseWorkflow, /apt-get install --yes gh/);
});
