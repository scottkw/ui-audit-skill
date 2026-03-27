#!/usr/bin/env node
// install.mjs — Install the ui-audit skill for Claude Code (cross-platform Node.js)
// Usage: node install.mjs

import { existsSync, mkdirSync, cpSync, rmSync } from "fs";
import { join, dirname } from "path";
import { homedir } from "os";
import { fileURLToPath } from "url";
import { createInterface } from "readline";

const __dirname = dirname(fileURLToPath(import.meta.url));

const SKILL_NAME = "ui-audit";
const SKILLS_DIR = join(homedir(), ".claude", "skills");
const TARGET_DIR = join(SKILLS_DIR, SKILL_NAME);

// Colors (ANSI)
const cyan = (s) => `\x1b[36m${s}\x1b[0m`;
const green = (s) => `\x1b[32m${s}\x1b[0m`;
const yellow = (s) => `\x1b[33m${s}\x1b[0m`;
const red = (s) => `\x1b[31m${s}\x1b[0m`;

const info = (msg) => console.log(`${cyan("[info]")}  ${msg}`);
const ok = (msg) => console.log(`${green("[ok]")}    ${msg}`);
const warn = (msg) => console.log(`${yellow("[warn]")}  ${msg}`);
const fail = (msg) => {
  console.log(`${red("[error]")} ${msg}`);
  process.exit(1);
};

function ask(question) {
  const rl = createInterface({ input: process.stdin, output: process.stdout });
  return new Promise((resolve) => {
    rl.question(question, (answer) => {
      rl.close();
      resolve(answer.trim());
    });
  });
}

async function main() {
  console.log("");
  console.log(cyan("ui-audit skill installer"));
  console.log("------------------------");
  console.log("");

  // Find source directory
  let sourceDir = null;
  const skillSubDir = join(__dirname, "skills", SKILL_NAME);

  if (existsSync(join(skillSubDir, "SKILL.md"))) {
    sourceDir = skillSubDir;
  } else if (existsSync(join(__dirname, "SKILL.md"))) {
    sourceDir = __dirname;
  } else {
    fail(
      "Could not find SKILL.md. Run this script from the ui-audit-skill repo root."
    );
  }

  info(`Installing from local directory: ${sourceDir}`);

  // Create skills directory
  mkdirSync(SKILLS_DIR, { recursive: true });

  // Check for existing installation
  if (existsSync(TARGET_DIR)) {
    warn(`Existing installation found at ${TARGET_DIR}`);
    const answer = await ask("Overwrite? [y/N] ");
    if (!["y", "yes"].includes(answer.toLowerCase())) {
      console.log("Aborted.");
      process.exit(0);
    }
    rmSync(TARGET_DIR, { recursive: true, force: true });
  }

  // Copy skill files
  mkdirSync(TARGET_DIR, { recursive: true });
  cpSync(sourceDir, TARGET_DIR, { recursive: true });
  ok(`Skill files copied to ${TARGET_DIR}`);

  // Verify
  if (existsSync(join(TARGET_DIR, "SKILL.md"))) {
    ok("SKILL.md verified");
  } else {
    fail("SKILL.md not found after copy - installation failed");
  }

  console.log("");
  ok("ui-audit skill installed successfully!");
  console.log("");
  console.log(`  Location: ${TARGET_DIR}`);
  console.log("");
  console.log("  Usage in Claude Code:");
  console.log("    /ui-audit          - full diagnose-redesign-verify cycle");
  console.log('    "audit my UI"      - same thing, natural language');
  console.log("");
  console.log(yellow("  Prerequisites:"));
  console.log("    - ui-ux-pro-max skill (design intelligence database)");
  console.log("    - frontend-design skill (creative UI generation)");
  console.log("");
}

main();
