package hyperdrive

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// StageResult summarizes the result of staging or mirroring a directory into a Hyperdrive.
type StageResult struct {
	FilesStaged   int      `json:"files_staged"`
	BytesWritten  uint64   `json:"bytes_written"`
	MetadataRoots int      `json:"metadata_roots"`
	ContentRoots  int      `json:"content_roots"`
	DriveKey      [32]byte `json:"drive_key"`
}

// StageDirectory recursively scans srcDir and writes all files into the Hyperdrive.
func StageDirectory(srcDir string, drive *Drive) (*StageResult, error) {
	return Mirror(srcDir, "", drive)
}

// Mirror synchronizes a local directory tree into the Hyperdrive under destPrefix.
func Mirror(srcDir string, destPrefix string, drive *Drive) (*StageResult, error) {
	cleanSrc, err := filepath.Abs(srcDir)
	if err != nil {
		return nil, fmt.Errorf("invalid src directory: %w", err)
	}

	info, err := os.Stat(cleanSrc)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("source path %s is not a directory", cleanSrc)
	}

	res := &StageResult{
		DriveKey: drive.Key(),
	}

	err = filepath.WalkDir(cleanSrc, func(currentPath string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Skip common non-source directories
		name := d.Name()
		if d.IsDir() {
			if name == ".git" || name == "node_modules" || name == ".gemini" || name == "bin" {
				return filepath.SkipDir
			}
			return nil
		}

		rel, err := filepath.Rel(cleanSrc, currentPath)
		if err != nil {
			return err
		}

		fileInfo, err := d.Info()
		if err != nil {
			return err
		}

		// Check for symlink
		if fileInfo.Mode()&os.ModeSymlink != 0 {
			target, err := os.Readlink(currentPath)
			if err != nil {
				return fmt.Errorf("failed to read symlink %s: %w", currentPath, err)
			}
			drivePath := NormalizePath(filepath.Join(destPrefix, filepath.ToSlash(rel)))
			if _, err := drive.Symlink(drivePath, target); err != nil {
				return fmt.Errorf("failed to stage symlink %s: %w", drivePath, err)
			}
			res.FilesStaged++
			return nil
		}

		data, err := os.ReadFile(currentPath)
		if err != nil {
			return fmt.Errorf("failed to read file %s: %w", currentPath, err)
		}

		isExec := fileInfo.Mode()&0111 != 0
		drivePath := NormalizePath(filepath.Join(destPrefix, filepath.ToSlash(rel)))

		entry, err := drive.PutWithOpts(drivePath, data, &FileOptions{
			Executable: isExec,
			Mtime:      fileInfo.ModTime().Unix(),
			Ctime:      fileInfo.ModTime().Unix(),
		})
		if err != nil {
			return fmt.Errorf("failed to put %s into drive: %w", drivePath, err)
		}

		res.FilesStaged++
		res.BytesWritten += entry.Size
		return nil
	})

	if err != nil {
		return nil, err
	}

	res.MetadataRoots = len(drive.MetadataRoots())
	res.ContentRoots = len(drive.ContentRoots())
	return res, nil
}

// ExtractDrive unpacks all entries from a Hyperdrive onto local disk at destDir.
func ExtractDrive(drive *Drive, destDir string) error {
	entries, err := drive.List("")
	if err != nil {
		return err
	}

	cleanDest, err := filepath.Abs(destDir)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		relPath := strings.TrimPrefix(entry.Path, "/")
		targetPath := filepath.Clean(filepath.Join(cleanDest, filepath.FromSlash(relPath)))

		rel, err := filepath.Rel(cleanDest, targetPath)
		if err != nil || strings.HasPrefix(rel, "..") || rel == ".." {
			return fmt.Errorf("security error: path %q escapes destination directory", entry.Path)
		}

		if entry.LinkName != "" {
			// Validate symlink target stays within cleanDest
			var resolvedLink string
			if filepath.IsAbs(entry.LinkName) {
				resolvedLink = filepath.Clean(entry.LinkName)
			} else {
				resolvedLink = filepath.Clean(filepath.Join(filepath.Dir(targetPath), entry.LinkName))
			}
			linkRel, err := filepath.Rel(cleanDest, resolvedLink)
			if err != nil || strings.HasPrefix(linkRel, "..") || linkRel == ".." {
				return fmt.Errorf("security error: symlink target %q escapes destination directory", entry.LinkName)
			}
			if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
				return fmt.Errorf("failed to create parent dir for %s: %w", targetPath, err)
			}
			_ = os.Remove(targetPath)
			if err := os.Symlink(entry.LinkName, targetPath); err != nil {
				return fmt.Errorf("failed to extract symlink %s: %w", targetPath, err)
			}
			continue
		}

		data, _, err := drive.Get(entry.Path)
		if err != nil {
			return fmt.Errorf("failed to get entry %s: %w", entry.Path, err)
		}

		if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
			return fmt.Errorf("failed to create parent dir for %s: %w", targetPath, err)
		}

		var perm os.FileMode = 0644
		if entry.Executable {
			perm = 0755
		}

		if err := os.WriteFile(targetPath, data, perm); err != nil {
			return fmt.Errorf("failed to write extracted file %s: %w", targetPath, err)
		}
	}

	return nil
}
