//go:build illumos || solaris

package daemon

import (
	"encoding/binary"
	"os"
	"strconv"
	"syscall"
)

// groupMember returns a live process of the group pg: the leader's pid
// when it is alive, else any member's. A pipeline's leader going first
// does not end the group, and a leader that ended but is not yet reaped
// is a zombie, not what runs: the member that goes on is. The group's
// existence is asked cheaply first (kill -pg, 0), and /proc is scanned
// only when the leader is gone, to find a member.
func groupMember(pg int) (int, bool) {
	if pg <= 0 {
		return 0, false
	}
	if err := syscall.Kill(-pg, 0); err != nil {
		return 0, false
	}
	if procLive(pg) {
		return pg, true
	}
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return 0, false
	}
	for _, e := range entries {
		pid, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		b, ok := readPsinfo(pid)
		if !ok || len(b) < 20 {
			continue
		}
		// pr_pgid is pid_t (int32) at offset 16 in LP64 psinfo_t.
		if int(int32(binary.LittleEndian.Uint32(b[16:20]))) == pg && procLive(pid) {
			return pid, true
		}
	}
	return 0, false
}
