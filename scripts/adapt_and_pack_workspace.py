#!/usr/bin/env python3
"""
Adapt copied biblemate-agentic-workspace files for AccordBible and pack
accordbible-agentic-workspace.zip at the repository root.

Usage:
    python3 scripts/adapt_and_pack_workspace.py            # adapt + pack
    python3 scripts/adapt_and_pack_workspace.py --pack-only # pack only
"""

import os
import py_compile
import re
import sys
import zipfile
from pathlib import Path

REPO_ROOT = Path(__file__).resolve().parent.parent
WORKSPACE_DIR = REPO_ROOT / "workspace"
ZIP_PATH = REPO_ROOT / "accordbible-agentic-workspace.zip"

DATA_BASE_EXPR = (
    "(os.environ.get('ACCORDBIBLE_HOME') or os.environ.get('ACCORDBIBLE_DATA') "
    "or os.environ.get('BIBLEMATE_DATA') or os.path.join(home, 'accordbible'))"
)
DATA_BASE_EXPR_EXPAND = (
    "(os.environ.get('ACCORDBIBLE_HOME') or os.environ.get('ACCORDBIBLE_DATA') "
    "or os.environ.get('BIBLEMATE_DATA') or os.path.join(os.path.expanduser('~'), 'accordbible'))"
)


PANDOC_HELPER = '''def find_pandoc():
    import shutil
    found = shutil.which("pandoc")
    if found:
        return found
    for cand in ("/opt/homebrew/bin/pandoc", "/usr/local/bin/pandoc", "/usr/bin/pandoc"):
        if os.path.isfile(cand) and os.access(cand, os.X_OK):
            return cand
    print("Error: 'pandoc' was not found on PATH. Install pandoc to convert documents.", file=sys.stderr)
    sys.exit(1)
'''

BRAIN_TRANSCRIPT_SEARCH = '''    home = os.path.expanduser("~")
    brain_dirs = [
        os.path.join(home, ".gemini", "antigravity", "brain"),
        os.path.join(home, ".gemini", "antigravity-ide", "brain"),
        os.path.join(home, ".gemini", "agy", "brain"),
    ]
    transcripts = []
    for bdir in brain_dirs:
        transcripts.extend(glob.glob(os.path.join(bdir, "*", ".system_generated", "logs", "transcript.jsonl")))'''

ACCORDBIBLE_UPDATER_PY = '''#!/usr/bin/env python3
"""
Update AccordBible agent skills, personas, commands, and preferences in the
current agentic workspace from accordbible/agents (accordbible-agentic-workspace.zip)
while preserving user content in studies/, notes/, images/, export/, and bibles/.
"""

import argparse
import os
import shutil
import sys
import tempfile
import urllib.request
import zipfile

DEFAULT_ARCHIVE_URL = "https://github.com/accordbible/agents/raw/main/accordbible-agentic-workspace.zip"
USER_DATA_DIRS = ("studies", "notes", "images", "export", "bibles")
PRESERVED_DIRS = ("studies", "notes", "images", "export", "bibles", "preferences")
LEGACY_PATHS = (
    os.path.join(".agents", "skills", "update-biblemate"),
    os.path.join(".claude", "skills", "update-biblemate"),
    os.path.join(".claude", "commands", "update-biblemate.md"),
    os.path.join(".codex", "skills", "update-biblemate"),
    os.path.join(".grok", "skills", "update-biblemate"),
    os.path.join(".grok", "commands", "update-biblemate.md"),
    os.path.join(".cursor", "skills", "update-biblemate"),
)


def is_source_repo(workspace_root: str) -> bool:
    norm = os.path.normpath(workspace_root)
    base = os.path.basename(norm)
    if base in ("agents", "antigravity-biblemate-workspace", "biblemate-agentic-workspace"):
        return True
    if os.path.isfile(os.path.join(norm, "scripts", "adapt_and_pack_workspace.py")):
        return True
    if base == "workspace" and os.path.isfile(os.path.join(os.path.dirname(norm), "scripts", "adapt_and_pack_workspace.py")):
        return True
    return False


def safe_extract(zip_path: str, workspace_root: str) -> int:
    root_abs = os.path.abspath(workspace_root)
    extracted = 0
    with zipfile.ZipFile(zip_path, "r") as zf:
        for info in zf.infolist():
            rel = info.filename.replace("\\\\", "/").lstrip("/")
            if not rel or rel.startswith("__MACOSX/") or os.path.basename(rel) == ".DS_Store":
                continue
            parts = [p for p in rel.split("/") if p and p != "."]
            if not parts or ".." in parts:
                continue
            top = parts[0]
            target = os.path.abspath(os.path.join(root_abs, *parts))
            if target != root_abs and not target.startswith(root_abs + os.sep):
                continue

            if info.is_dir() or rel.endswith("/"):
                os.makedirs(target, exist_ok=True)
                continue

            # Never overwrite user files in studies/, notes/, images/, export/, bibles/,
            # preferences/, or per-CLI <agent>/preferences/ if they already exist.
            is_user_pref = (top in PRESERVED_DIRS) or (len(parts) >= 2 and parts[1] == "preferences")
            if is_user_pref and os.path.exists(target):
                continue

            os.makedirs(os.path.dirname(target), exist_ok=True)
            with zf.open(info, "r") as src, open(target, "wb") as dst:
                shutil.copyfileobj(src, dst)
            extracted += 1
    return extracted


def cleanup_legacy_files(workspace_root: str) -> int:
    removed = 0
    for rel in LEGACY_PATHS:
        target = os.path.join(workspace_root, rel)
        if os.path.isdir(target):
            shutil.rmtree(target, ignore_errors=True)
            removed += 1
        elif os.path.isfile(target):
            try:
                os.remove(target)
                removed += 1
            except OSError:
                pass
    return removed


def update_workspace(zip_path: str, workspace_root: str) -> None:
    print(f"Extracting updated agent skills into {workspace_root} (preserving user files)...")
    count = safe_extract(zip_path, workspace_root)
    print(f"Extracted {count} files.")

    removed = cleanup_legacy_files(workspace_root)
    if removed:
        print(f"Cleaned up {removed} legacy update-biblemate item(s).")

    for folder in USER_DATA_DIRS:
        os.makedirs(os.path.join(workspace_root, folder), exist_ok=True)
    print("Verified workspace directories: " + ", ".join(USER_DATA_DIRS))


def target_workspaces(workspace_root: str, include_sibling_custom: bool = True):
    targets = [workspace_root]
    norm = os.path.normpath(workspace_root)
    if include_sibling_custom and os.path.basename(norm) == "agentic-workspace":
        sibling = os.path.join(os.path.dirname(norm), "agentic-workspace-custom")
        if os.path.isdir(sibling) and not is_source_repo(sibling):
            targets.append(os.path.abspath(sibling))
    return targets


def main() -> None:
    parser = argparse.ArgumentParser(description="Update AccordBible agent skills in the current workspace.")
    parser.add_argument("--url", default=os.environ.get("ACCORDBIBLE_WORKSPACE_URL", DEFAULT_ARCHIVE_URL))
    parser.add_argument("--zip", dest="local_zip", default=os.environ.get("ACCORDBIBLE_WORKSPACE_ZIP", ""))
    parser.add_argument(
        "--no-sibling",
        action="store_true",
        help="Only update the current workspace (skip sibling agentic-workspace-custom).",
    )
    args = parser.parse_args()

    script_dir = os.path.dirname(os.path.abspath(__file__))
    workspace_root = os.path.abspath(os.path.join(script_dir, "..", "..", ".."))

    if is_source_repo(workspace_root):
        print(
            f"Error: Refusing to overwrite source repository at '{workspace_root}'. "
            "Run /update-agents inside an AccordBible agentic workspace (e.g. ~/accordbible/agentic-workspace).",
            file=sys.stderr,
        )
        sys.exit(1)

    targets = target_workspaces(workspace_root, include_sibling_custom=not args.no_sibling)
    print("Updating AccordBible agents workspace(s): " + ", ".join(targets))

    tmp_zip = ""
    zip_path = args.local_zip.strip()
    try:
        if zip_path:
            if not os.path.isfile(zip_path):
                raise FileNotFoundError(f"Local archive not found: {zip_path}")
            print(f"Using local workspace archive: {zip_path}")
        else:
            fd, tmp_zip = tempfile.mkstemp(prefix="accordbible-agentic-workspace-", suffix=".zip", dir=workspace_root)
            os.close(fd)
            zip_path = tmp_zip
            print(f"Downloading workspace archive from {args.url}...")
            urllib.request.urlretrieve(args.url, zip_path)
            print("Download complete.")

        for ws_dir in targets:
            update_workspace(zip_path, ws_dir)

        print("AccordBible agents update completed successfully!")
    except Exception as exc:
        print(f"Error during update process: {exc}", file=sys.stderr)
        sys.exit(1)
    finally:
        if tmp_zip and os.path.exists(tmp_zip):
            try:
                os.remove(tmp_zip)
            except OSError:
                pass


if __name__ == "__main__":
    main()
'''


def _update_agents_skill_md(folder: str, display_name: str, extra_notes: str = "") -> str:
    notes_block = f"\n{extra_notes.strip()}\n" if extra_notes.strip() else ""
    return f"""---
name: update-agents
description: Download and extract the latest AccordBible agentic workspace bundle (accordbible-agentic-workspace.zip) to update all agent skills, personas, commands, and preferences while preserving user studies, notes, images, exports, and bibles. Use when the user runs /update-agents or asks to update the AccordBible agent skills.
---

# Update AccordBible Agents ({display_name})

## Persona
Adopt the **Verse Scripter** persona from `{folder}/agents.md`.

## Overview
This skill updates the AccordBible agentic workspace (`~/accordbible/agentic-workspace` or the active workspace directory) by downloading `accordbible-agentic-workspace.zip` from `https://github.com/accordbible/agents`, extracting updated skill/persona/command/preference files across `.agents/`, `.claude/`, `.codex/`, `.cursor/`, and `.grok/`, removing legacy `update-biblemate` leftovers, and ensuring `studies/`, `notes/`, `images/`, `export/`, and `bibles/` exist without overwriting user files. When run from `agentic-workspace`, it also updates a sibling `agentic-workspace-custom` folder if present; when run from `agentic-workspace-custom`, it only updates `agentic-workspace-custom`.

## Guidelines & Objectives
1. **Verify Workspace Folder**: The updater automatically refuses to run inside the `accordbible/agents` source repository to prevent overwriting source files.
2. **Execute Python Helper**: Run the cross-platform updater script located at `{folder}/skills/update-agents/updater.py`:
   ```bash
   python3 {folder}/skills/update-agents/updater.py
   ```
3. **Report Status**: Confirm whether the download and extraction succeeded, which workspace folder(s) were updated, how many files were updated, and that user folders (`studies/`, `notes/`, `images/`, `export/`, `bibles/`, and `preferences/`) were preserved.
{notes_block}"""


def _update_agents_command_md(folder: str) -> str:
    return f"""---
description: Download and extract the latest AccordBible agentic workspace bundle to update agent skills and initialize workspace directories.
---

Adopt the **Verse Scripter** persona from `{folder}/agents.md`.

Use the **update-agents** skill (`python3 {folder}/skills/update-agents/updater.py`) to update all AccordBible agent skill files while preserving user files in `studies/`, `notes/`, `images/`, `export/`, and `bibles/`.
"""


def sync_update_agents_skills() -> int:
    """Rename legacy update-biblemate skills/commands to update-agents across all
    agent folders and install the unified AccordBible updater.py & SKILL.md."""
    changed = 0
    targets = [
        (".agents", "Antigravity", "", False),
        (".claude", "Claude Code", "", True),
        (".codex", "Codex", "## Codex Runtime Notes\n- Use `exec_command` to run `python3 .codex/skills/update-agents/updater.py`.", False),
        (".grok", "Grok Build", "", True),
        (".cursor", "Cursor", "", False),
    ]
    for folder, display_name, extra_notes, has_command in targets:
        skills_root = WORKSPACE_DIR / folder / "skills"
        if not skills_root.is_dir():
            continue
        old_skill_dir = skills_root / "update-biblemate"
        new_skill_dir = skills_root / "update-agents"
        if old_skill_dir.is_dir():
            import shutil as _shutil
            _shutil.rmtree(old_skill_dir)
            changed += 1
        new_skill_dir.mkdir(parents=True, exist_ok=True)

        skill_md_path = new_skill_dir / "SKILL.md"
        desired_skill_md = _update_agents_skill_md(folder, display_name, extra_notes)
        if not skill_md_path.is_file() or skill_md_path.read_text(encoding="utf-8") != desired_skill_md:
            skill_md_path.write_text(desired_skill_md, encoding="utf-8")
            changed += 1

        updater_path = new_skill_dir / "updater.py"
        if not updater_path.is_file() or updater_path.read_text(encoding="utf-8") != ACCORDBIBLE_UPDATER_PY:
            updater_path.write_text(ACCORDBIBLE_UPDATER_PY, encoding="utf-8")
            changed += 1

        if has_command:
            cmd_dir = WORKSPACE_DIR / folder / "commands"
            if cmd_dir.is_dir():
                old_cmd = cmd_dir / "update-biblemate.md"
                if old_cmd.is_file():
                    old_cmd.unlink()
                    changed += 1
                new_cmd = cmd_dir / "update-agents.md"
                desired_cmd = _update_agents_command_md(folder)
                if not new_cmd.is_file() or new_cmd.read_text(encoding="utf-8") != desired_cmd:
                    new_cmd.write_text(desired_cmd, encoding="utf-8")
                    changed += 1
    return changed


def adapt_python(path: Path, text: str) -> str:
    # 1. Updater scripts
    if path.name == "updater.py":
        text = text.replace(
            "https://github.com/eliranwong/antigravity-biblemate-workspace/raw/main/manual_setup.zip",
            "https://github.com/accordbible/agents/raw/main/accordbible-agentic-workspace.zip",
        )
        text = text.replace(
            "https://github.com/eliranwong/biblemate-agentic-workspace/raw/main/manual_setup.zip",
            "https://github.com/accordbible/agents/raw/main/accordbible-agentic-workspace.zip",
        )
        text = re.sub(
            r"    # 1\. Condition 1: If device os is macOS or Linux\n"
            r"    current_os = sys\.platform\n"
            r"    if not \(current_os\.startswith\('linux'\) or current_os == 'darwin'\):\n"
            r"        print\(f\"Error: Operating system '\{current_os\}' is not supported\. This command only runs on macOS or Linux\.\"\)\n"
            r"        sys\.exit\(1\)\n",
            "    # 1. Cross-platform (macOS, Linux, Windows)\n",
            text,
        )
        text = text.replace(
            "if repo_name == 'antigravity-biblemate-workspace':",
            "if repo_name in ('agents', 'antigravity-biblemate-workspace', 'biblemate-agentic-workspace'):",
        )
        text = text.replace(
            "if repo_name in ('agents', 'antigravity-biblemate-workspace'):",
            "if repo_name in ('agents', 'antigravity-biblemate-workspace', 'biblemate-agentic-workspace'):",
        )
        text = text.replace("manual_setup.zip", "accordbible-agentic-workspace.zip")
        text = text.replace(
            "['biblemate', 'notes', 'images', 'export']",
            "['studies', 'notes', 'images', 'export', 'bibles']",
        )
        text = text.replace(
            "['studies', 'notes', 'images', 'export', 'biblemate']",
            "['studies', 'notes', 'images', 'export', 'bibles']",
        )

    # 1b. Portable pandoc & multi-dir Antigravity brain lookup in docx_converter.py / md_converter.py
    if path.name in ("docx_converter.py", "md_converter.py"):
        if '"/opt/homebrew/bin/pandoc"' in text:
            if "def find_pandoc():" not in text:
                text = text.replace(
                    "def slugify(text):",
                    PANDOC_HELPER + "\n\ndef slugify(text):",
                    1,
                )
            text = text.replace('"/opt/homebrew/bin/pandoc"', "find_pandoc()")
        old_brain = (
            '    brain_dir = os.path.expanduser("~/.gemini/antigravity-ide/brain")\n'
            '    transcript_pattern = os.path.join(brain_dir, "*", ".system_generated", "logs", "transcript.jsonl")\n'
            '    transcripts = glob.glob(transcript_pattern)'
        )
        if old_brain in text:
            text = text.replace(old_brain, BRAIN_TRANSCRIPT_SEARCH)

    # 1c. image_generator.py: also check ~/.gemini/agy/brain/<conv_id>
    if path.name == "image_generator.py":
        old_img_dirs = (
            "    possible_brain_dirs = [\n"
            "        os.path.join(home, '.gemini', 'antigravity', 'brain', conv_id),\n"
            "        os.path.join(home, '.gemini', 'antigravity-ide', 'brain', conv_id),\n"
            "    ]"
        )
        new_img_dirs = (
            "    possible_brain_dirs = [\n"
            "        os.path.join(home, '.gemini', 'antigravity', 'brain', conv_id),\n"
            "        os.path.join(home, '.gemini', 'antigravity-ide', 'brain', conv_id),\n"
            "        os.path.join(home, '.gemini', 'agy', 'brain', conv_id),\n"
            "    ]"
        )
        text = text.replace(old_img_dirs, new_img_dirs)

    # 1d. zip_creator.py: pack accordbible-agentic-workspace.zip without legacy web_app_*.py
    if path.name == "zip_creator.py":
        text = text.replace("manual_setup.zip", "accordbible-agentic-workspace.zip")
        text = re.sub(
            r"    files_to_zip = \[\n(?:        '[^']+',\n)+    \]",
            "    files_to_zip = [\n        'AGENTS.md',\n        'CLAUDE.md',\n    ]",
            text,
        )
        text = re.sub(
            r'        print\(\n            "This zip file includes[^)]+\)',
            '        print("This zip file includes the \'.agents/\', \'.claude/\', \'.codex/\', \'.cursor/\', \'.grok/\', and \'preferences/\' folders, plus \'AGENTS.md\' and \'CLAUDE.md\'.")',
            text,
        )
        text = re.sub(
            r'        print\("This zip file includes[^\n]+\)',
            '        print("This zip file includes the \'.agents/\', \'.claude/\', \'.codex/\', \'.cursor/\', \'.grok/\', and \'preferences/\' folders, plus \'AGENTS.md\' and \'CLAUDE.md\'.")',
            text,
        )

    # 1e. export_bible.py & tag_bible.py: use bibles/ cleanly while keeping legacy search fallback
    if path.name == "export_bible.py":
        old_search = (
            '        os.path.abspath("biblemate_tagged_bibles"),\n'
            '        os.path.abspath("biblemate_bibles"),'
        )
        new_search = (
            '        os.path.abspath(os.path.join("bibles", "tagged")),\n'
            '        os.path.abspath("bibles"),'
        )
        text = text.replace(old_search, new_search)
    if path.name == "tag_bible.py":
        text = text.replace(
            'default="biblemate_tagged_bibles", help="Output directory for tagged .bible (default: biblemate_tagged_bibles)"',
            'default=os.path.join("bibles", "tagged"), help="Output directory for tagged .bible (default: bibles/tagged)"',
        )

    # 2. Platform generator scripts (build_claude.py, build_grok.py, build_codex.py, build_cursor.py)
    if path.name.startswith("build_"):
        text = text.replace("os.environ.get('BIBLEMATE_DATA') or os.path.join(home, 'biblemate')", DATA_BASE_EXPR)
        text = text.replace(
            "os.environ.get('BIBLEMATE_DATA') or os.path.join(os.path.expanduser('~'), 'biblemate')",
            DATA_BASE_EXPR_EXPAND,
        )
        text = text.replace("~/biblemate/data_custom", "~/accordbible/data_custom")
        text = text.replace("~/biblemate/data", "~/accordbible/data")
        text = text.replace("~/biblemate", "~/accordbible")
        text = text.replace("`biblemate/`", "`studies/`")
        text = text.replace("under biblemate/", "under studies/")
        text = text.replace("update-biblemate", "update-agents")
        text = text.replace("manual_setup.zip", "accordbible-agentic-workspace.zip")
        return text

    # 3. Already-patched BIBLEMATE_DATA lines (from .claude/.grok/.codex copies)
    text = text.replace(
        "os.environ.get('BIBLEMATE_DATA') or os.path.join(home, 'biblemate')",
        DATA_BASE_EXPR,
    )
    text = text.replace(
        "os.environ.get('BIBLEMATE_DATA') or os.path.join(os.path.expanduser('~'), 'biblemate')",
        DATA_BASE_EXPR_EXPAND,
    )

    # 4. Direct os.path.join(home, 'biblemate', ...) / double-quoted variants
    text = text.replace(
        "os.path.join(home, 'biblemate',",
        f"os.path.join({DATA_BASE_EXPR},",
    )
    text = text.replace(
        'os.path.join(home, "biblemate",',
        f"os.path.join({DATA_BASE_EXPR},",
    )
    text = text.replace(
        "os.path.join(repo_root, 'biblemate',",
        "os.path.join(repo_root, 'accordbible',",
    )
    text = text.replace(
        'os.path.join(repo_root, "biblemate",',
        'os.path.join(repo_root, "accordbible",',
    )

    # 5. os.path.expanduser('~/biblemate/...') -> env-aware path
    def repl_expanduser(m: re.Match) -> str:
        rel = (m.group(2) or "").lstrip("/")
        parts = ", ".join(repr(p) for p in rel.split("/") if p)
        if parts:
            return f"os.path.join({DATA_BASE_EXPR_EXPAND}, {parts})"
        return DATA_BASE_EXPR_EXPAND

    text = re.sub(
        r"os\.path\.expanduser\((['\"])~/biblemate(/[^'\"]*)?\1\)",
        repl_expanduser,
        text,
    )

    # 6. Friendly string messages pointing to ~/biblemate/data...
    text = text.replace("~/biblemate/data_custom", "~/accordbible/data_custom")
    text = text.replace("~/biblemate/data", "~/accordbible/data")
    text = text.replace("defaults to ~/biblemate", "defaults to ~/accordbible")
    text = text.replace("$BIBLEMATE_DATA", "$ACCORDBIBLE_HOME")
    text = text.replace("BIBLEMATE_DATA defaults", "ACCORDBIBLE_HOME defaults")

    # 7. Study output directory: biblemate/ -> studies/
    text = text.replace("os.path.join(workspace_root, 'biblemate')", "os.path.join(workspace_root, 'studies')")
    text = text.replace('os.path.join(workspace_root, "biblemate")', 'os.path.join(workspace_root, "studies")')
    text = text.replace(
        'os.path.join(get_workspace_root(), "biblemate", "exports")',
        'os.path.join(get_workspace_root(), "studies", "exports")',
    )
    text = text.replace("Study output saved to: biblemate/", "Study output saved to: studies/")
    text = text.replace("in the biblemate/ directory", "in the studies/ directory")
    text = text.replace("The biblemate/ directory does not exist.", "The studies/ directory does not exist.")
    text = text.replace("# Save study output to biblemate/", "# Save study output to studies/")
    text = text.replace("# Save complete study output to biblemate/", "# Save complete study output to studies/")

    return text


def adapt_text_doc(path: Path, text: str) -> str:
    if path.name == "settings.json" and path.parent.name == ".claude":
        text = text.replace('"BIBLEMATE_DATA"', '"ACCORDBIBLE_HOME"')
        return text

    # Data paths
    text = text.replace("~/biblemate/data_custom", "~/accordbible/data_custom")
    text = text.replace("~/biblemate/data", "~/accordbible/data")
    text = text.replace("`~/biblemate`", "`~/accordbible`")
    text = text.replace("BIBLEMATE_DATA", "ACCORDBIBLE_HOME")

    # Study output directory (preserve /skills/biblemate/, /biblemate command, biblemate_orchestrator.py)
    text = text.replace("`biblemate/`", "`studies/`")
    text = text.replace("`biblemate/exports`", "`studies/exports`")
    text = text.replace("biblemate/YYYY", "studies/YYYY")
    text = text.replace("biblemate/2026-", "studies/2026-")
    text = text.replace("biblemate/<", "studies/<")
    text = text.replace("biblemate/{", "studies/{")
    text = re.sub(r"\b(under|to|in|into|inside|from)\s+biblemate/", r"\1 studies/", text)
    text = re.sub(r"\bthe\s+biblemate/\s+(directory|folder)", r"the studies/ \1", text)
    text = text.replace("`biblemate/YYYY-MM-DD", "`studies/YYYY-MM-DD")
    text = text.replace("`biblemate/my_request.txt`", "`studies/my_request.txt`")

    return text


def adapt_workspace() -> int:
    changed = sync_update_agents_skills()
    for root, dirs, files in os.walk(WORKSPACE_DIR):
        dirs[:] = [d for d in dirs if d != "__pycache__"]
        for fname in files:
            if fname == ".DS_Store" or fname.endswith(".pyc"):
                continue
            p = Path(root) / fname
            ext = p.suffix.lower()
            if ext not in (".py", ".md", ".toml", ".json", ".txt"):
                continue
            try:
                orig = p.read_text(encoding="utf-8")
            except UnicodeDecodeError:
                continue
            updated = adapt_python(p, orig) if ext == ".py" else adapt_text_doc(p, orig)
            if updated != orig:
                p.write_text(updated, encoding="utf-8")
                changed += 1

    # Ensure standard output directories exist in the workspace template
    for folder in ("studies", "images", "notes", "export", "bibles"):
        d = WORKSPACE_DIR / folder
        d.mkdir(parents=True, exist_ok=True)
        keep = d / ".gitkeep"
        if not keep.exists():
            keep.write_text("", encoding="utf-8")

    return changed


def verify_python_files() -> int:
    import tempfile
    count = 0
    with tempfile.TemporaryDirectory() as tmpdir:
        for p in sorted(WORKSPACE_DIR.rglob("*.py")):
            if "__pycache__" in p.parts:
                continue
            py_compile.compile(str(p), cfile=os.path.join(tmpdir, "check.pyc"), doraise=True)
            count += 1
    return count


def pack_zip() -> int:
    if ZIP_PATH.exists():
        ZIP_PATH.unlink()
    file_count = 0
    with zipfile.ZipFile(ZIP_PATH, "w", compression=zipfile.ZIP_DEFLATED) as zf:
        for root, dirs, files in os.walk(WORKSPACE_DIR):
            dirs[:] = sorted(d for d in dirs if d != "__pycache__")
            for fname in sorted(files):
                if fname == ".DS_Store" or fname.endswith(".pyc"):
                    continue
                full = Path(root) / fname
                rel = full.relative_to(WORKSPACE_DIR).as_posix()
                zf.write(full, arcname=rel)
                file_count += 1
    return file_count


def main() -> None:
    pack_only = "--pack-only" in sys.argv[1:]
    if not pack_only:
        changed = adapt_workspace()
        print(f"Adapted {changed} files in {WORKSPACE_DIR}")
    py_count = verify_python_files()
    print(f"Verified syntax of {py_count} Python files (py_compile OK)")
    packed = pack_zip()
    size_mb = ZIP_PATH.stat().st_size / (1024 * 1024)
    print(f"Packed {packed} files into {ZIP_PATH.name} ({size_mb:.2f} MB)")


if __name__ == "__main__":
    main()
