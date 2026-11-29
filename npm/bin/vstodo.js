#!/usr/bin/env node
"use strict";

const path = require("path");
const fs = require("fs");
const { spawn, spawnSync } = require("child_process");

const binName = process.platform === "win32" ? "vstodo.exe" : "vstodo";
const packageRoot = path.join(__dirname, "..");
const vendorBin = path.join(packageRoot, "vendor", binName);
const installScript = path.join(packageRoot, "install.js");

function hasNativeBinary() {
  try {
    const stat = fs.lstatSync(vendorBin);
    return stat.isFile() &&
      !stat.isSymbolicLink() &&
      (process.platform === "win32" || (stat.mode & 0o111) !== 0);
  } catch (error) {
    if (error.code === "ENOENT") return false;
    throw error;
  }
}

function runInstaller(env) {
  const result = spawnSync(process.execPath, [installScript], {
    stdio: "inherit",
    env: env || process.env
  });
  if (result.error) {
    console.error("VSTodo native installation failed: " + result.error.message);
    return 1;
  }
  return result.status === 0 ? 0 : (result.status || 1);
}

function runNpmUpdate() {
  const npmCommand = process.platform === "win32" ? "npm.cmd" : "npm";
  const update = spawnSync(npmCommand, ["install", "--global", "vstodo@latest", "--ignore-scripts"], {
    stdio: "inherit",
    shell: process.platform === "win32"
  });
  if (update.error || update.status !== 0) {
    console.error("Could not update the global npm package.");
    if (update.error) console.error(update.error.message);
    process.exit(update.status || 1);
  }

  const env = { ...process.env };
  delete env.VSTODO_VERSION;
  delete env.VSTODO_REPO;
  const installStatus = runInstaller(env);
  if (installStatus !== 0) process.exit(installStatus);
  if (!hasNativeBinary()) {
    console.error("The updated package did not produce a valid native VSTodo executable.");
    process.exit(1);
  }

  const child = spawn(vendorBin, ["--version"], { stdio: "inherit" });
  child.on("error", (error) => {
    console.error("Could not start the updated VSTodo executable: " + error.message);
    process.exit(1);
  });
  child.on("exit", (code, signal) => {
    if (signal) process.kill(process.pid, signal);
    process.exit(code == null ? 1 : code);
  });
}

const args = process.argv.slice(2);
const updateRequested = args.length === 1 && (args[0] === "--update" || args[0] === "update");

if (updateRequested) {
  runNpmUpdate();
} else {
  if (!hasNativeBinary()) {
    console.error("VSTodo native binary is missing. Downloading and verifying the matching release...");
    const status = runInstaller();
    if (status !== 0) process.exit(status);
  }
  if (!hasNativeBinary()) {
    console.error("VSTodo installation completed without a valid native executable.");
    process.exit(1);
  }

  const child = spawn(vendorBin, args, {
    stdio: "inherit",
    env: { ...process.env, VSTODO_NPM_PACKAGE: "1" }
  });
  child.on("exit", (code, signal) => {
    if (signal) process.kill(process.pid, signal);
    process.exit(code == null ? 1 : code);
  });
  child.on("error", (error) => {
    console.error(error.message);
    process.exit(1);
  });
}
