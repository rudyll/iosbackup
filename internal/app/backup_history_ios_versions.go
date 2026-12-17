package app

import (
	"context"
	"sort"
	"strconv"
	"strings"

	"iosbackup/internal/backupstore"
)

// historyIOSVersionProtection reads the version stored in each immutable
// backup, including points created before this policy existed. An unreadable
// version is retained rather than risk deleting the only pre-upgrade backup.
func (app *application) historyIOSVersionProtection(ctx context.Context, stores []*backupstore.Store, enabled bool) (map[string]bool, map[string]string, error) {
	protected := make(map[string]bool)
	versions := make(map[string]string)
	if !enabled {
		return protected, versions, nil
	}
	latest := make(map[string]backupstore.Point)
	for _, store := range stores {
		catalog, err := store.Snapshot()
		if err != nil {
			return nil, nil, err
		}
		for _, point := range catalog.Points {
			if err := ctx.Err(); err != nil {
				return nil, nil, err
			}
			if point.State != "normal" || point.Manual {
				continue
			}
			lease, err := store.Acquire(point.ID)
			if err != nil {
				return nil, nil, err
			}
			plist, readErr := app.plistLimit().readPlist(ctx, lease.Root, "Info.plist", nil)
			closeErr := lease.Close()
			if closeErr != nil {
				return nil, nil, closeErr
			}
			if readErr != nil {
				if err := ctx.Err(); err != nil {
					return nil, nil, err
				}
				protected[point.ID] = true
				continue
			}
			version, ok := plist["Product Version"].(string)
			version = strings.TrimSpace(version)
			if !ok || !validIOSVersion(version) {
				protected[point.ID] = true
				continue
			}
			versions[point.ID] = version
			key := normalizedIOSVersion(version)
			if old, ok := latest[key]; !ok || newerHistoryPoint(point, old) {
				latest[key] = point
			}
		}
	}
	ordered := make([]string, 0, len(latest))
	for version := range latest {
		ordered = append(ordered, version)
	}
	sort.Slice(ordered, func(i, j int) bool { return compareIOSVersion(ordered[i], ordered[j]) > 0 })
	for i, version := range ordered {
		if i >= 2 {
			break
		}
		protected[latest[version].ID] = true
	}
	return protected, versions, nil
}

func validIOSVersion(version string) bool {
	parts := strings.Split(version, ".")
	if len(parts) < 2 || len(parts) > 4 {
		return false
	}
	for _, part := range parts {
		if part == "" || len(part) > 4 {
			return false
		}
		for _, c := range part {
			if c < '0' || c > '9' {
				return false
			}
		}
	}
	return true
}

func compareIOSVersion(a, b string) int {
	ap, bp := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < 4; i++ {
		ai, bi := 0, 0
		if i < len(ap) {
			ai, _ = strconv.Atoi(ap[i])
		}
		if i < len(bp) {
			bi, _ = strconv.Atoi(bp[i])
		}
		if ai > bi {
			return 1
		}
		if ai < bi {
			return -1
		}
	}
	return 0
}

func normalizedIOSVersion(version string) string {
	parts := strings.Split(version, ".")
	for len(parts) > 2 && parts[len(parts)-1] == "0" {
		parts = parts[:len(parts)-1]
	}
	return strings.Join(parts, ".")
}

func newerHistoryPoint(a, b backupstore.Point) bool {
	if !a.CompletedAt.Equal(b.CompletedAt) {
		return a.CompletedAt.After(b.CompletedAt)
	}
	if !a.CommittedAt.Equal(b.CommittedAt) {
		return a.CommittedAt.After(b.CommittedAt)
	}
	return a.ID > b.ID
}
