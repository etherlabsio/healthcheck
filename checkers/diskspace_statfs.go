//go:build !windows
// +build !windows

package checkers

import "syscall"

func diskSpace(dir string) (total, free uint64, err error) {
	var fs syscall.Statfs_t
	if err := syscall.Statfs(dir, &fs); err != nil {
		return 0, 0, err
	}
	// The usage ratio is independent of the block size.
	return uint64(fs.Blocks), uint64(fs.Bfree), nil
}
