#!/usr/bin/env python3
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
            rel = info.filename.replace("\\", "/").lstrip("/")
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
