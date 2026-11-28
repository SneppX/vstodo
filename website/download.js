"use strict";

const API = "https://api.github.com/repos/SneppX/vstodo";
const releaseStatus = document.getElementById("release-status");
const platformSelect = document.getElementById("platform");
const architectureSelect = document.getElementById("architecture");
const results = document.getElementById("download-results");
const checksumLink = document.getElementById("checksum-link");
const releaseList = document.getElementById("release-list");

function detectPlatform() {
  const ua = navigator.userAgent.toLowerCase();
  if (ua.includes("windows")) return "windows";
  if (ua.includes("macintosh") || ua.includes("mac os")) return "macos";
  if (ua.includes("linux")) return "linux";
  return "windows";
}

async function detectArchitecture() {
  if (navigator.userAgentData && navigator.userAgentData.getHighEntropyValues) {
    try {
      const data = await navigator.userAgentData.getHighEntropyValues(["architecture"]);
      if (data.architecture && /arm/i.test(data.architecture)) return "arm64";
    } catch {}
  }
  return /arm64|aarch64/i.test(navigator.userAgent) ? "arm64" : "amd64";
}

function element(tag, className, text) {
  const node = document.createElement(tag);
  if (className) node.className = className;
  if (text !== undefined) node.textContent = text;
  return node;
}

function formatBytes(value) {
  if (!Number.isFinite(value) || value <= 0) return "Size unavailable";
  const units = ["B", "KB", "MB", "GB"];
  let size = value;
  let index = 0;
  while (size >= 1024 && index < units.length - 1) {
    size /= 1024;
    index++;
  }
  return `${size.toFixed(index === 0 ? 0 : 1)} ${units[index]}`;
}

function assetNames(version, platform, arch) {
  if (platform === "windows") {
    const assets = [{ name: `vstodo_${version}_windows_${arch}.zip`, label: "Portable ZIP", detail: "Extract and run without an installer." }];
    if (arch === "amd64") {
      assets.unshift(
        { name: `vstodo-setup-${version}-windows-amd64.exe`, label: "Windows setup (.exe)", detail: "Interactive setup wizard." },
        { name: `vstodo-${version}-windows-amd64.msi`, label: "Windows Installer (.msi)", detail: "Standard MSI package." }
      );
    }
    return assets;
  }
  if (platform === "macos") {
    return [
      { name: `vstodo-${version}-macos-${arch}.dmg`, label: "Disk image (.dmg)", detail: "Open the image to access the package." },
      { name: `vstodo-${version}-macos-${arch}.pkg`, label: "Installer package (.pkg)", detail: "Native macOS installer." },
      { name: `vstodo_${version}_darwin_${arch}.tar.gz`, label: "Portable archive (.tar.gz)", detail: "Command-line archive." }
    ];
  }
  return [
    { name: `vstodo_${version}_linux_${arch}.deb`, label: "Debian package (.deb)", detail: "Debian, Ubuntu and compatible distributions." },
    { name: `vstodo_${version}_linux_${arch}.rpm`, label: "RPM package (.rpm)", detail: "Fedora, RHEL and compatible distributions." },
    { name: `vstodo_${version}_linux_${arch}.apk`, label: "Alpine package (.apk)", detail: "Alpine Linux." },
    { name: `vstodo_${version}_linux_${arch}.pkg.tar.zst`, label: "Arch package (.pkg.tar.zst)", detail: "Arch Linux package format." },
    { name: `vstodo_${version}_linux_${arch}.tar.gz`, label: "Portable archive (.tar.gz)", detail: "Distribution-independent archive." }
  ];
}

function renderDownloads(release) {
  if (!results || !platformSelect || !architectureSelect) return;
  const version = String(release.tag_name || "").replace(/^v/, "");
  const assets = Array.isArray(release.assets) ? release.assets : [];
  const byName = new Map(assets.map((asset) => [asset.name, asset]));
  results.replaceChildren();
  const requested = assetNames(version, platformSelect.value, architectureSelect.value);
  let found = 0;
  for (const item of requested) {
    const asset = byName.get(item.name);
    if (!asset) continue;
    found++;
    const row = element("article", "asset-row");
    const copy = element("div", "asset-copy");
    copy.append(element("strong", "", item.label));
    copy.append(element("span", "asset-detail", item.detail));
    copy.append(element("small", "asset-meta", `${formatBytes(asset.size)} · ${Number(asset.download_count || 0).toLocaleString()} downloads`));
    const link = element("a", "button button-small", "Download");
    link.href = asset.browser_download_url;
    link.rel = "noopener noreferrer";
    row.append(copy, link);
    results.append(row);
  }
  if (!found) {
    results.append(element("p", "notice warning", "No published package matches this platform and architecture in the latest release. Check the full release page for alternatives."));
  }
  if (checksumLink) {
    const checksum = byName.get("checksums.txt");
    checksumLink.href = checksum ? checksum.browser_download_url : (release.html_url || "https://github.com/SneppX/vstodo/releases");
  }
}

function renderReleaseHistory(releases) {
  if (!releaseList) return;
  releaseList.replaceChildren();
  if (!Array.isArray(releases) || releases.length === 0) {
    releaseList.append(element("p", "notice", "No published releases were found."));
    return;
  }
  for (const release of releases) {
    const card = element("article", "release-card");
    const header = element("div", "release-card-header");
    const title = element("h2", "", release.tag_name || "Release");
    const date = element("time", "release-date", release.published_at ? new Date(release.published_at).toLocaleDateString() : "Date unavailable");
    if (release.published_at) date.dateTime = release.published_at;
    header.append(title, date);
    const notes = element("p", "release-notes", (release.body || "No release notes were provided.").trim());
    const link = element("a", "text-link", "Release assets and details ↗");
    link.href = release.html_url || "https://github.com/SneppX/vstodo/releases";
    link.target = "_blank";
    link.rel = "noopener noreferrer";
    card.append(header, notes, link);
    releaseList.append(card);
  }
}

async function loadReleases() {
  try {
    const response = await fetch(`${API}/releases?per_page=10`, { headers: { Accept: "application/vnd.github+json" } });
    if (!response.ok) throw new Error(`GitHub returned HTTP ${response.status}`);
    const releases = await response.json();
    if (!Array.isArray(releases) || releases.length === 0) throw new Error("No published releases are available yet.");
    renderDownloads(releases[0]);
    renderReleaseHistory(releases);
    if (releaseStatus) releaseStatus.textContent = `Latest release: ${releases[0].tag_name}. Assets are served by GitHub Releases.`;
  } catch (error) {
    if (releaseStatus) releaseStatus.textContent = "Could not load release metadata. You can still browse all official releases on GitHub.";
    if (results) {
      results.replaceChildren();
      const link = element("a", "button", "Open GitHub Releases");
      link.href = "https://github.com/SneppX/vstodo/releases/latest";
      results.append(link);
    }
    if (releaseList) {
      releaseList.replaceChildren();
      const link = element("a", "text-link", "Open release history on GitHub ↗");
      link.href = "https://github.com/SneppX/vstodo/releases";
      releaseList.append(link);
    }
    console.error("VSTodo release metadata:", error);
  }
}

if (platformSelect && architectureSelect) {
  platformSelect.value = detectPlatform();
  detectArchitecture().then((arch) => {
    architectureSelect.value = arch;
    if (window.vstodoRelease) renderDownloads(window.vstodoRelease);
  });
  platformSelect.addEventListener("change", () => window.vstodoRelease && renderDownloads(window.vstodoRelease));
  architectureSelect.addEventListener("change", () => window.vstodoRelease && renderDownloads(window.vstodoRelease));
}

const originalLoad = loadReleases;
loadReleases = async function () {
  try {
    const response = await fetch(`${API}/releases?per_page=10`, { headers: { Accept: "application/vnd.github+json" } });
    if (!response.ok) throw new Error(`GitHub returned HTTP ${response.status}`);
    const releases = await response.json();
    if (!Array.isArray(releases) || releases.length === 0) throw new Error("No published releases are available yet.");
    window.vstodoRelease = releases[0];
    renderDownloads(releases[0]);
    renderReleaseHistory(releases);
    if (releaseStatus) releaseStatus.textContent = `Latest release: ${releases[0].tag_name}. Assets are served by GitHub Releases.`;
  } catch (error) {
    if (releaseStatus) releaseStatus.textContent = "Could not load release metadata. You can still browse all official releases on GitHub.";
    if (results) {
      results.replaceChildren();
      const link = element("a", "button", "Open GitHub Releases");
      link.href = "https://github.com/SneppX/vstodo/releases/latest";
      results.append(link);
    }
    if (releaseList) {
      releaseList.replaceChildren();
      const link = element("a", "text-link", "Open release history on GitHub ↗");
      link.href = "https://github.com/SneppX/vstodo/releases";
      releaseList.append(link);
    }
    console.error("VSTodo release metadata:", error);
  }
};
loadReleases();
