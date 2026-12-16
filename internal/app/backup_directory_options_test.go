package app

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestBackupDirectoryOptionsOnlyOffersSafeExistingFolders(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"other_volume", "primary", ".iosbackup-history", "device"} {
		if err := os.Mkdir(filepath.Join(root, name), 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "device", "Manifest.plist"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(t.TempDir(), filepath.Join(root, "outside")); err != nil {
		t.Fatal(err)
	}
	nested := filepath.Join(root, "primary", "old_location")
	got := backupDirectoryOptions(root, map[string]*backupConfig{
		"PHONE": {BackupDirectory: nested},
	})
	want := []string{root, filepath.Join(root, "other_volume"), filepath.Join(root, "primary"), nested}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("options = %q, want %q", got, want)
	}
}
