# install.ps1 — Install the ui-audit skill for Claude Code on Windows
# Usage: .\install.ps1
#    or: powershell -ExecutionPolicy Bypass -File install.ps1

$ErrorActionPreference = "Stop"

$SkillName = "ui-audit"
$SkillsDir = Join-Path $env:USERPROFILE ".claude\skills"
$TargetDir = Join-Path $SkillsDir $SkillName

function Write-Info  { param($msg) Write-Host "[info]  $msg" -ForegroundColor Cyan }
function Write-Ok    { param($msg) Write-Host "[ok]    $msg" -ForegroundColor Green }
function Write-Warn  { param($msg) Write-Host "[warn]  $msg" -ForegroundColor Yellow }
function Write-Fail  { param($msg) Write-Host "[error] $msg" -ForegroundColor Red; exit 1 }

Write-Host ""
Write-Host "ui-audit skill installer" -ForegroundColor Cyan
Write-Host "------------------------"
Write-Host ""

# Determine source directory
$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path

# Find SKILL.md
$SourceDir = $null
$SkillSubDir = Join-Path $ScriptDir "skills\$SkillName"
if (Test-Path (Join-Path $SkillSubDir "SKILL.md")) {
    $SourceDir = $SkillSubDir
    Write-Info "Installing from local directory: $SourceDir"
}
elseif (Test-Path (Join-Path $ScriptDir "SKILL.md")) {
    $SourceDir = $ScriptDir
    Write-Info "Installing from local directory: $SourceDir"
}
else {
    Write-Fail "Could not find SKILL.md. Run this script from the ui-audit-skill repo root."
}

# Create skills directory
if (-not (Test-Path $SkillsDir)) {
    New-Item -ItemType Directory -Path $SkillsDir -Force | Out-Null
}

# Check for existing installation
if (Test-Path $TargetDir) {
    Write-Warn "Existing installation found at $TargetDir"
    $answer = Read-Host "Overwrite? [y/N]"
    if ($answer -notin @("y", "Y", "yes", "Yes", "YES")) {
        Write-Host "Aborted."
        exit 0
    }
    Remove-Item -Recurse -Force $TargetDir
}

# Copy skill files
New-Item -ItemType Directory -Path $TargetDir -Force | Out-Null
Copy-Item -Recurse -Force "$SourceDir\*" $TargetDir
Write-Ok "Skill files copied to $TargetDir"

# Verify
if (Test-Path (Join-Path $TargetDir "SKILL.md")) {
    Write-Ok "SKILL.md verified"
}
else {
    Write-Fail "SKILL.md not found after copy - installation failed"
}

Write-Host ""
Write-Ok "ui-audit skill installed successfully!"
Write-Host ""
Write-Host "  Location: $TargetDir"
Write-Host ""
Write-Host "  Usage in Claude Code:"
Write-Host "    /ui-audit          - full diagnose-redesign-verify cycle"
Write-Host '    "audit my UI"      - same thing, natural language'
Write-Host ""
Write-Host "  Prerequisites:" -ForegroundColor Yellow
Write-Host "    - ui-ux-pro-max skill (design intelligence database)"
Write-Host "    - frontend-design skill (creative UI generation)"
Write-Host ""
