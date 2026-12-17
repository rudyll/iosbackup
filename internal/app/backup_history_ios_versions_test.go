package app

import (
	"context"
	"iosbackup/internal/backupstore"
	"os"
	"path/filepath"
	"testing"
)

func iosVersionPoint(t *testing.T, app *application, version string, days int) backupstore.Point {
	t.Helper()
	st, err := app.backupStorage.deviceState("CONTROL")
	if err != nil {
		t.Fatal(err)
	}
	s, err := app.backupStorage.store(st.StoreID)
	if err != nil {
		t.Fatal(err)
	}
	g, err := app.generationRegistry().historyGeneration("CONTROL", "")
	if err != nil {
		t.Fatal(err)
	}
	w, err := s.NewWork("ios-version-fixture")
	if err != nil {
		t.Fatal(err)
	}
	writeHistoryBackup(t, w.Directory, "finished", version)
	if version != "" {
		info := `<plist><dict><key>Product Version</key><string>` + version + `</string></dict></plist>`
		if err := os.WriteFile(filepath.Join(w.Directory, "Info.plist"), []byte(info), 0600); err != nil {
			t.Fatal(err)
		}
	}
	p := app.historyPoint(st, g, app.nowTime().AddDate(0, 0, -days), backupCheckResult{Kind: "quick", State: "passed", CompletedAt: app.nowTime()})
	p, err = s.Commit(context.Background(), w.ID, p)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestHistoryIOSVersionProtectionSelectsNewestTwoVersions(t *testing.T) {
	a := historyTestApp(t)
	historyCommand(t, a, "finished", "baseline", 0, nil)
	if err := a.PerformBackup("CONTROL"); err != nil {
		t.Fatal(err)
	}
	v272 := iosVersionPoint(t, a, "27.2", 8)
	v273Old := iosVersionPoint(t, a, "27.3", 7)
	v273 := iosVersionPoint(t, a, "27.3", 6)
	v274 := iosVersionPoint(t, a, "27.4", 5)
	unknown := iosVersionPoint(t, a, "", 9)
	stores, err := a.backupStorage.deviceStores("CONTROL")
	if err != nil {
		t.Fatal(err)
	}
	protected, versions, err := a.historyIOSVersionProtection(context.Background(), stores, true)
	if err != nil {
		t.Fatal(err)
	}
	if !protected[v273.ID] || !protected[v274.ID] || !protected[unknown.ID] || protected[v272.ID] || protected[v273Old.ID] {
		t.Fatalf("wrong version safeguards: %+v", protected)
	}
	if versions[v273.ID] != "27.3" || versions[v274.ID] != "27.4" {
		t.Fatalf("version labels missing: %+v", versions)
	}
}

func TestIOSVersionComparisonIsNumeric(t *testing.T) {
	if compareIOSVersion("27.10", "27.9") <= 0 || compareIOSVersion("27.2.1", "27.2") <= 0 || normalizedIOSVersion("27.2.0") != "27.2" {
		t.Fatal("iOS versions must be grouped and sorted numerically")
	}
}
