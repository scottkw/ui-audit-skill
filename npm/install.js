"use strict";
const fs = require("fs");
const path = require("path");
const https = require("https");

const PKG = require("./package.json");
const PKG_VERSION = PKG.version;
const PKG_NAME = PKG.name;

// Files to install: [source path relative to npm package, dest path relative to CWD]
const SKILL_FILES = [
  ["assets/skills/ui-audit/SKILL.md",        "skills/ui-audit/SKILL.md"],
  ["assets/.cursor/rules/ui-audit.mdc",      ".cursor/rules/ui-audit.mdc"],
  ["assets/.windsurf/rules/ui-audit.md",     ".windsurf/rules/ui-audit.md"],
  ["assets/AGENTS.md",                        "AGENTS.md"],
  ["assets/.continue/rules/ui-audit.md",     ".continue/rules/ui-audit.md"],
];

const UI_AUDIT_DIR = path.join(process.cwd(), ".ui-audit");
const VERSION_FILE = path.join(UI_AUDIT_DIR, ".version");
const MANIFEST_FILE = path.join(UI_AUDIT_DIR, ".manifest");

function cyan(s) { return "\x1b[36m" + s + "\x1b[0m"; }
function green(s) { return "\x1b[32m" + s + "\x1b[0m"; }
function red(s) { return "\x1b[31m" + s + "\x1b[0m"; }
function yellow(s) { return "\x1b[33m" + s + "\x1b[0m"; }

function info(msg) { console.log(cyan("[ui-audit]") + " " + msg); }
function ok(msg) { console.log(green("[ui-audit]") + " " + msg); }
function warn(msg) { console.log(yellow("[ui-audit]") + " " + msg); }
function fail(msg) { console.error(red("[ui-audit]") + " " + msg); process.exit(1); }

function ensureDir(filePath) {
  const dir = path.dirname(filePath);
  if (!fs.existsSync(dir)) {
    fs.mkdirSync(dir, { recursive: true });
  }
}

function doInstall() {
  info("Installing ui-audit v" + PKG_VERSION + " skill and rule files...");

  const pkgRoot = path.dirname(__filename);
  const installed = [];

  for (const entry of SKILL_FILES) {
    const src = entry[0];
    const dest = entry[1];
    const srcPath = path.join(pkgRoot, src);
    const destPath = path.join(process.cwd(), dest);

    if (!fs.existsSync(srcPath)) {
      warn("Source file not found: " + src + " (skipping)");
      continue;
    }

    ensureDir(destPath);
    fs.copyFileSync(srcPath, destPath);
    installed.push(dest);
    info("  Copied " + dest);
  }

  // Write version file
  ensureDir(VERSION_FILE);
  fs.writeFileSync(VERSION_FILE, PKG_VERSION, "utf8");

  // Write manifest (list of installed files for uninstall)
  fs.writeFileSync(MANIFEST_FILE, JSON.stringify(installed, null, 2), "utf8");

  ok("Installed " + installed.length + " files (v" + PKG_VERSION + ")");
}

function doUpdate() {
  info("Checking for updates...");

  // Read current installed version
  var currentVersion = null;
  if (fs.existsSync(VERSION_FILE)) {
    currentVersion = fs.readFileSync(VERSION_FILE, "utf8").trim();
  }

  if (!currentVersion) {
    warn("No installed version found. Running install instead.");
    doInstall();
    return;
  }

  // Fetch latest version from npm registry
  const url = "https://registry.npmjs.org/" + encodeURIComponent(PKG_NAME) + "/latest";
  const req = https.get(url, function(res) {
    var data = "";
    res.on("data", function(chunk) { data += chunk; });
    res.on("end", function() {
      if (res.statusCode !== 200) {
        fail("Failed to check npm registry (HTTP " + res.statusCode + ")");
      }
      try {
        const latest = JSON.parse(data).version;
        if (latest === currentVersion) {
          ok("Already up to date (v" + currentVersion + ")");
        } else {
          info("Updating from v" + currentVersion + " to v" + latest + "...");
          info("Run: npm install @kenstott/ui-audit@latest && npx @kenstott/ui-audit install");
        }
      } catch (e) {
        fail("Failed to parse npm registry response: " + e.message);
      }
    });
  });
  req.on("error", function(e) {
    fail("Failed to reach npm registry: " + e.message);
  });
}

function doUninstall() {
  info("Uninstalling ui-audit skill and rule files...");

  if (!fs.existsSync(MANIFEST_FILE)) {
    warn("No manifest found. Nothing to uninstall.");
    return;
  }

  var manifest;
  try {
    manifest = JSON.parse(fs.readFileSync(MANIFEST_FILE, "utf8"));
  } catch (e) {
    fail("Failed to read manifest: " + e.message);
  }

  var removed = 0;
  for (const relPath of manifest) {
    const fullPath = path.join(process.cwd(), relPath);
    if (fs.existsSync(fullPath)) {
      fs.unlinkSync(fullPath);
      info("  Removed " + relPath);
      removed++;
    }
  }

  // Clean up .ui-audit directory
  if (fs.existsSync(VERSION_FILE)) fs.unlinkSync(VERSION_FILE);
  if (fs.existsSync(MANIFEST_FILE)) fs.unlinkSync(MANIFEST_FILE);

  // Try to remove .ui-audit dir if empty
  try {
    const entries = fs.readdirSync(UI_AUDIT_DIR);
    if (entries.length === 0) {
      fs.rmdirSync(UI_AUDIT_DIR);
    }
  } catch (_) {
    // Directory may not exist or may have other files — that's fine
  }

  ok("Removed " + removed + " files");
}

module.exports = { install: doInstall, update: doUpdate, uninstall: doUninstall };
