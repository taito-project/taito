---
name: taito
description: "Use this skill whenever the user wants to install, update, list, package, or distribute AI skills/agents. Triggers include: any mention of 'install a skill', 'install an agent', 'update skills', 'list skills', 'package skill', or 'distribute skill'."
---

# Taito CLI - AI Skill and Agent Package Manager

## Overview
`taito` is a CLI package manager designed specifically for AI skills, agents, and bundles. It packages skills into OCI artifacts or handles them via GitHub repositories. Use this skill whenever a user wants to install, update, list, package, or distribute AI skills/agents.

## When to Use This Skill
- The user asks to "install a skill" or "install an agent" from GitHub or an OCI registry.
- The user wants to update or list their currently installed AI tools.
- The user is creating a new skill and wants to package it (`taito.spec`).

## Important AI Usage Constraints
⚠️ **Interactive Commands:** Some commands are interactive tools/wizards by default. **You must use their non-interactive flags** when running them via bash tools, otherwise they will hang waiting for user input.
- `taito setup`: Use the `--tools=` flag (e.g., `taito setup --tools=opencode,claude-code`) to bypass the prompt.
- `taito install`: Use the `--non-interactive` flag (e.g., `taito install github.com/org/repo --non-interactive`) to bypass bundle installation prompts.
- `taito init` and `taito update`: Do not run these directly. For `taito init`, write the `taito.spec` manually. For `taito update`, inform the user to run it themselves since there is no non-interactive flag.
- `taito login`: Provide both `--username` and `--password` (or `--password-stdin`) to run non-interactively.

## Core Workflows

### 1. Installing and Managing Skills
Ensure the user has run `taito setup` previously (or configured it themselves).
- **Install from GitHub:** `taito install github.com/organization/repository --non-interactive`
- **Install from OCI:** `taito install registry.example.com/namespace/artifact:tag --non-interactive`
- **List installed:** `taito list` (or `taito ls`)
- **Update skills:** `taito update` (checks and updates all installed skills)
- **Uninstall:** `taito uninstall <skill-id>`

### 2. Packaging a New Skill (Authoring)
When the user wants to bundle a new skill, they need a `taito.spec` file.
1. **Create Spec:** Do not run `taito init` (interactive). Instead, manually create a `taito.spec` file in the directory using the standard YAML format (v0.1.0 schema containing `name`, `type`, `description`, etc.).
2. **Validate Spec:** `taito check .`
3. **Package:** `taito package <reference> --spec taito.spec` (e.g., `taito package myregistry/myskill:latest --spec taito.spec`)
4. **Publish (Requires Login):** 
   - Login (non-interactive): `taito login <registry> --username <user> --password <pass>`
   - Push: `taito push <reference>`

## Examples

**Task:** "Install the anthropics skills package"
**Action:** Execute `taito install github.com/anthropics/skills --non-interactive`

**Task:** "Update my AI skills"
**Action:** Execute `taito update`

## Command Reference

### `taito check`
Checks whether a `taito.spec` file is valid according to the v0.1.0 specification.
By default, looks for a `taito.spec` file in the current directory. Pass a path as an argument or use `--path` to point to a specific file or directory.
Hard errors (missing type, missing name, invalid type) cause the check to fail. All other issues are reported as warnings.
**Usage:** `taito check [path] [flags]`
**Flags:** 
- `--path string`: Path to a taito.spec file or directory containing one (default ".")

### `taito completion`
Generate the autocompletion script for taito for the specified shell.
**Usage:** `taito completion [command]`
**Available Commands:** `bash`, `fish`, `powershell`, `zsh`

### `taito help`
Help provides help for any command in the application.
**Usage:** `taito help [command] [flags]`

### `taito init`
Initialize a new `taito.spec` file interactively.
*Warning: Interactive command. Avoid using in automated AI scripts.*
**Usage:** `taito init [flags]`

### `taito install`
Install a taito artifact from an OCI registry, a local OCI layout, or a GitHub repository into all configured AI coding tools (Cursor, Claude Code, OpenCode, etc.).
The source can be an OCI registry reference, a local OCI layout directory, or a public GitHub repository. Bundles are expanded.
You must run 'taito setup' first to configure your tools.
**Usage:** `taito install <reference|path> [flags]`
**Flags:** 
- `--non-interactive`: Install all items from bundles without prompting (useful for CI/automation)

### `taito list`
List all skills, agents, and bundles currently installed across your configured AI coding tools.
**Usage:** `taito list [flags]`
**Aliases:** `list`, `ls`

### `taito login`
Authenticate to an OCI registry and store credentials for push/pull.
Credentials are stored in `~/.config/taito/credentials.json`.
**Usage:** `taito login <registry> [flags]`
**Flags:** 
- `-p, --password string`: Registry password or token
- `--password-stdin`: Read password from stdin
- `-u, --username string`: Registry username

### `taito logout`
Remove stored credentials for an OCI registry.
**Usage:** `taito logout <registry> [flags]`

### `taito package`
Packages a skill, agent, or bundle into an OCI artifact for publication and distribution.
By default, artifacts are stored in the taito cache directory (e.g. `~/.cache/taito/packages/`). Use `--output` to write to a custom path.
**Usage:** `taito package [reference] [flags]`
**Flags:** 
- `--format string`: Packaging format: oci (default) or tar.gz (default "oci")
- `-o, --output string`: Output path (default: cache directory)
- `--spec string`: Path to a taito.spec file or directory containing one (default ".")

### `taito prune`
Removes all cached artifacts from the taito packages cache directory.
**Usage:** `taito prune [flags]`
**Flags:** 
- `--dry-run`: Show what would be removed without deleting

### `taito pull`
Pull a taito artifact from a remote OCI registry into a local OCI layout.
By default, the artifact is stored in the taito cache directory. You must be logged in first.
**Usage:** `taito pull <reference> [flags]`
**Flags:** 
- `-o, --output string`: Output OCI layout path (default: cache directory)

### `taito push`
Push a local OCI layout (created by taito package) to a remote OCI registry.
You must be logged in first.
**Usage:** `taito push <reference> [flags]`
**Flags:** 
- `-s, --source string`: Source OCI layout path (default: cache directory)

### `taito setup`
Interactive setup wizard for configuring the taito CLI.
Prompts for AI coding tools (Copilot, Claude Code, OpenCode).
**Usage:** `taito setup [flags]`
**Flags:** 
- `--tools string`: Comma-separated list of tools to configure (skips interactive prompt)

### `taito uninstall`
Uninstall a skill, agent, or bundle by its ID from all configured AI coding tools.
**Usage:** `taito uninstall <id> [flags]`
**Aliases:** `uninstall`, `rm`

### `taito update`
Check for newer versions of installed packages and update them.
*Warning: Interactive command. Confirmations are required before applying updates.*
**Usage:** `taito update [id] [flags]`
**Aliases:** `update`, `up`

### `taito version`
All software has versions. This is taito's.
**Usage:** `taito version [flags]`