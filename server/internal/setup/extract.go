package setup

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

func safeZipPath(name string) (string, error) {
	name = strings.ReplaceAll(name, "\\", "/")
	name = strings.TrimPrefix(name, "/")
	if name == "" {
		return "", nil
	}
	clean := path.Clean(name)
	if clean == "." {
		return "", nil
	}
	if clean == ".." || strings.HasPrefix(clean, "../") || strings.HasPrefix(clean, "/") {
		return "", fmt.Errorf("unsafe zip path %q", name)
	}
	return clean, nil
}

// unzip extracts zipPath into dest. Paths that leave dest are refused.
func unzip(zipPath, dest string) error {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer zr.Close()
	dest = filepath.Clean(dest)
	for _, file := range zr.File {
		rel, err := safeZipPath(file.Name)
		if err != nil {
			return err
		}
		if rel == "" {
			continue
		}
		target := filepath.Join(dest, filepath.FromSlash(rel))
		if !strings.HasPrefix(target, dest+string(os.PathSeparator)) && target != dest {
			return fmt.Errorf("unsafe zip path %q", file.Name)
		}
		if file.FileInfo().IsDir() || strings.HasSuffix(file.Name, "/") {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := writeZipFile(file, target); err != nil {
			return err
		}
	}
	return nil
}

func writeZipFile(file *zip.File, target string) error {
	rc, err := file.Open()
	if err != nil {
		return err
	}
	defer rc.Close()
	out, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(out, rc)
	closeErr := out.Close()
	if copyErr != nil {
		return copyErr
	}
	return closeErr
}

// installZip extracts an archive into parent, replacing each top-level
// entry only after the zip has been read successfully.
func installZip(zipPath, parent string) error {
	stage, err := os.MkdirTemp("", "biblemate-unzip-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	if err := unzip(zipPath, stage); err != nil {
		return err
	}
	entries, err := os.ReadDir(stage)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return err
	}
	for _, entry := range entries {
		if err := replacePath(filepath.Join(parent, entry.Name()), filepath.Join(stage, entry.Name())); err != nil {
			return err
		}
	}
	return nil
}

func replacePath(dest, src string) error {
	info, err := os.Stat(src)
	if err != nil {
		return err
	}
	if info.IsDir() {
		bak := dest + ".replacing"
		_ = os.RemoveAll(bak)
		moved := false
		if _, err := os.Stat(dest); err == nil {
			if err := os.Rename(dest, bak); err != nil {
				return err
			}
			moved = true
		}
		if err := os.Rename(src, dest); err != nil {
			if copyErr := copyDir(src, dest); copyErr != nil {
				if moved {
					_ = os.Rename(bak, dest)
				}
				return err
			}
		}
		return os.RemoveAll(bak)
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	tmp := dest + ".new"
	if err := copyFile(src, tmp); err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, dest)
}

func copyDir(src, dest string) error {
	return filepath.Walk(src, func(current string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, current)
		if err != nil {
			return err
		}
		target := filepath.Join(dest, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		return copyFile(current, target)
	})
}

func copyFile(src, dest string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dest, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// keepWorkspaceFile refuses to replace user studies, preferences, notes,
// settings, and data libraries. A file that is not there yet may still be added.
func keepWorkspaceFile(rel string, destExists bool) bool {
	rel = path.Clean(strings.ReplaceAll(rel, "\\", "/"))
	base := strings.ToLower(path.Base(rel))
	if base == "accordbible.json" || base == "biblematedesktop.json" || base == ".drive-token.json" {
		return !destExists
	}
	parts := strings.Split(rel, "/")
	root := parts[0]
	if len(parts) >= 2 && parts[1] == "preferences" {
		return !destExists
	}
	switch root {
	case "studies", "preferences", "bibles", "images", "notes", "export", "biblemate", "data", "data_custom":
		return !destExists
	default:
		return true
	}
}
