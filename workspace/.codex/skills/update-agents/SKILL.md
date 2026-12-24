---
name: update-agents
description: Download and extract the latest AccordBible agentic workspace bundle (accordbible-agentic-workspace.zip) to update all agent skills, personas, commands, and preferences while preserving user studies, notes, images, exports, and bibles. Use when the user runs /update-agents or asks to update the AccordBible agent skills.
---

# Update AccordBible Agents (Codex)

## Persona
Adopt the **Verse Scripter** persona from `.codex/agents.md`.

## Overview
This skill updates the AccordBible agentic workspace (`~/accordbible/agentic-workspace` or the active workspace directory) by downloading `accordbible-agentic-workspace.zip` from `https://github.com/accordbible/agents`, extracting updated skill/persona/command/preference files across `.agents/`, `.claude/`, `.codex/`, `.cursor/`, and `.grok/`, removing legacy `update-biblemate` leftovers, and ensuring `studies/`, `notes/`, `images/`, `export/`, and `bibles/` exist without overwriting user files. When run from `agentic-workspace`, it also updates a sibling `agentic-workspace-custom` folder if present; when run from `agentic-workspace-custom`, it only updates `agentic-workspace-custom`.

## Guidelines & Objectives
1. **Verify Workspace Folder**: The updater automatically refuses to run inside the `accordbible/agents` source repository to prevent overwriting source files.
2. **Execute Python Helper**: Run the cross-platform updater script located at `.codex/skills/update-agents/updater.py`:
   ```bash
   python3 .codex/skills/update-agents/updater.py
   ```
3. **Report Status**: Confirm whether the download and extraction succeeded, which workspace folder(s) were updated, how many files were updated, and that user folders (`studies/`, `notes/`, `images/`, `export/`, `bibles/`, and `preferences/`) were preserved.

## Codex Runtime Notes
- Use `exec_command` to run `python3 .codex/skills/update-agents/updater.py`.
