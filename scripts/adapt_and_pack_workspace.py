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
        text = text.replace(
            "if repo_name == 'antigravity-biblemate-workspace':",
            "if repo_name in ('agents', 'antigravity-biblemate-workspace'):",
        )
        text = text.replace(
            "['biblemate', 'notes', 'images', 'export']",
            "['studies', 'notes', 'images', 'export', 'biblemate']",
        )

    # 2. Platform generator scripts (build_claude.py, build_grok.py, build_codex.py)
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
    changed = 0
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
    for folder in ("studies", "images"):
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
