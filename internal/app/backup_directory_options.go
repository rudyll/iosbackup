package app

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// backupDirectoryOptions lists the default backup root and its existing direct
// subdirectories. Operators can expose another volume by mounting it under the
// backup root; the browser never has to accept a container filesystem path.
func backupDirectoryOptions(root string, configs map[string]*backupConfig) []string {
	root = filepath.Clean(root)
	options := []string{root}
	seen := map[string]bool{root: true}
	entries, err := os.ReadDir(root)
	if err == nil {
		for _, entry := range entries {
			name := entry.Name()
			if strings.HasPrefix(name, ".") || !entry.IsDir() {
				continue
			}
			path := filepath.Join(root, name)
			if !safeBackupRoot(path) || !pathWithinRoots(path, []string{root}) || looksLikeDeviceBackup(path) {
				continue
			}
			options = append(options, path)
			seen[path] = true
		}
	}
	// Keep an existing nested setting visible so an upgrade does not silently
	// change its destination before the administrator chooses another option.
	for _, cfg := range configs {
		if cfg == nil {
			continue
		}
		path := filepath.Clean(cfg.BackupDirectory)
		if !seen[path] && safeBackupRoot(path) && pathWithinRoots(path, []string{root}) {
			options = append(options, path)
			seen[path] = true
		}
	}
	sort.Strings(options[1:])
	return options
}

func looksLikeDeviceBackup(path string) bool {
	for _, name := range []string{"Manifest.plist", "Info.plist", "Status.plist"} {
		if _, err := os.Lstat(filepath.Join(path, name)); err == nil {
			return true
		}
	}
	return false
}
