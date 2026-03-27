#!/usr/bin/env bash
# install.sh — Install the ui-audit skill for Claude Code
# Usage: curl -fsSL <raw-url>/install.sh | bash
#    or: ./install.sh

set -euo pipefail

SKILL_NAME="ui-audit"
SKILLS_DIR="${HOME}/.claude/skills"
TARGET_DIR="${SKILLS_DIR}/${SKILL_NAME}"

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[0;33m'
CYAN='\033[0;36m'
NC='\033[0m'

info()  { echo -e "${CYAN}[info]${NC}  $1"; }
ok()    { echo -e "${GREEN}[ok]${NC}    $1"; }
warn()  { echo -e "${YELLOW}[warn]${NC}  $1"; }
fail()  { echo -e "${RED}[error]${NC} $1"; exit 1; }

echo ""
echo -e "${CYAN}ui-audit skill installer${NC}"
echo "────────────────────────"
echo ""

# Determine source directory (where this script lives)
if [ -n "${BASH_SOURCE[0]:-}" ] && [ -f "${BASH_SOURCE[0]}" ]; then
    SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
else
    # Running from pipe — need to clone or download
    SCRIPT_DIR=""
fi

# Check if skills/ui-audit/SKILL.md exists relative to script
if [ -n "$SCRIPT_DIR" ] && [ -f "${SCRIPT_DIR}/skills/${SKILL_NAME}/SKILL.md" ]; then
    SOURCE_DIR="${SCRIPT_DIR}/skills/${SKILL_NAME}"
    info "Installing from local directory: ${SOURCE_DIR}"
elif [ -n "$SCRIPT_DIR" ] && [ -f "${SCRIPT_DIR}/SKILL.md" ]; then
    SOURCE_DIR="${SCRIPT_DIR}"
    info "Installing from local directory: ${SOURCE_DIR}"
else
    fail "Could not find SKILL.md. Run this script from the ui-audit-skill repo root, or use: git clone <repo> && cd ui-audit-skill && ./install.sh"
fi

# Create skills directory
mkdir -p "${SKILLS_DIR}"

# Check for existing installation
if [ -d "$TARGET_DIR" ]; then
    warn "Existing installation found at ${TARGET_DIR}"
    read -rp "Overwrite? [y/N] " answer
    case "$answer" in
        [yY]|[yY][eE][sS]) rm -rf "$TARGET_DIR" ;;
        *) echo "Aborted."; exit 0 ;;
    esac
fi

# Copy skill files
mkdir -p "$TARGET_DIR"
cp -r "${SOURCE_DIR}/"* "$TARGET_DIR/"
ok "Skill files copied to ${TARGET_DIR}"

# Verify installation
if [ -f "${TARGET_DIR}/SKILL.md" ]; then
    ok "SKILL.md verified"
else
    fail "SKILL.md not found after copy — installation failed"
fi

echo ""
ok "ui-audit skill installed successfully!"
echo ""
echo "  Location: ${TARGET_DIR}"
echo ""
echo "  Usage in Claude Code:"
echo "    /ui-audit          — full diagnose-redesign-verify cycle"
echo "    \"audit my UI\"      — same thing, natural language"
echo ""
echo -e "  ${YELLOW}Prerequisites:${NC}"
echo "    - ui-ux-pro-max skill (design intelligence database)"
echo "    - frontend-design skill (creative UI generation)"
echo ""
