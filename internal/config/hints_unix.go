//go:build !windows

package config

import (
	"os"
	"os/user"
	"strconv"
	"syscall"
)

// readableByService reports whether the mode and owner let the portman user read p.
// It checks the owner bits, the group bits when the group is portman, and the other bits.
func readableByService(p string) bool {
	info, err := os.Stat(p)
	if err != nil {
		return false
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return true
	}
	svc, ok := serviceUID()
	if !ok {
		return true
	}
	perm := info.Mode().Perm()
	if int(st.Uid) == svc {
		return perm&0o400 != 0
	}
	if g, err := user.LookupGroup("portman"); err == nil {
		if gid, err := strconv.Atoi(g.Gid); err == nil && int(st.Gid) == gid {
			return perm&0o040 != 0
		}
	}
	return perm&0o004 != 0
}
