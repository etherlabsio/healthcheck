package checkers

import (
	"context"
	"fmt"
	"os"

	"github.com/etherlabsio/healthcheck/v2"
)

type diskspace struct {
	dir       string
	threshold uint64
	space     func(string) (total, free uint64, err error)
}

// Check reports whether disk usage exceeds the threshold.
func (ds *diskspace) Check(ctx context.Context) error {
	if _, err := os.Stat(ds.dir); err != nil {
		return fmt.Errorf("filesystem not found: %v", err)
	}

	total, free, err := ds.space(ds.dir)
	if err != nil {
		return fmt.Errorf("error looking for %s filesystem stats: %v", ds.dir, err)
	}

	if total == 0 {
		return fmt.Errorf("filesystem %s has zero capacity", ds.dir)
	}
	used := total - free
	usedPercentage := 100 * used / total
	if usedPercentage > ds.threshold {
		return fmt.Errorf("used: %d%% threshold: %d%% location: %s", usedPercentage, ds.threshold, ds.dir)
	}
	return nil
}

// DiskSpace returns a diskspace health checker, which checks if filesystem usage is above the threshold which is defined in percentage.
func DiskSpace(dir string, threshold uint64) healthcheck.Checker {
	return &diskspace{
		dir:       dir,
		threshold: threshold,
		space:     diskSpace,
	}
}
