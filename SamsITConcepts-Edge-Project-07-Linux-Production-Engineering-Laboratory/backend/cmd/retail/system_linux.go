//go:build linux

package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

func read(path string) string {
	b, e := os.ReadFile(path)
	if e != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}
func scalar(path string) any {
	s := read(path)
	if s == "max" {
		return "max"
	}
	n, e := strconv.ParseUint(s, 10, 64)
	if e != nil {
		return nil
	}
	return n
}
func kv(text string) map[string]uint64 {
	m := map[string]uint64{}
	for _, line := range strings.Split(text, "\n") {
		f := strings.Fields(line)
		if len(f) < 2 {
			continue
		}
		n, e := strconv.ParseUint(f[1], 10, 64)
		if e == nil {
			m[strings.TrimSuffix(f[0], ":")] = n
		}
	}
	return m
}
func system() map[string]any {
	// Only fixed kernel paths; no user-controlled reads or host mount.
	m := map[string]any{"scope": "Linux kernel views for this process/container; proc load/memory may reflect VM/host; cgroup v2 values are separate", "loadavg": read("/proc/loadavg"), "memory_kib": kv(read("/proc/meminfo")), "status_kib": kv(read("/proc/self/status")), "cgroup_memory_current_bytes": scalar("/sys/fs/cgroup/memory.current"), "cgroup_memory_max_bytes": scalar("/sys/fs/cgroup/memory.max"), "cgroup_cpu_stat": kv(read("/sys/fs/cgroup/cpu.stat")), "cgroup_cpu_max": read("/sys/fs/cgroup/cpu.max")}
	f, e := os.ReadDir("/proc/self/fd")
	if e == nil {
		m["fd_count"] = len(f)
	}
	var st syscall.Statfs_t
	if syscall.Statfs(os.TempDir(), &st) == nil {
		m["temp_filesystem"] = map[string]uint64{"total_bytes": st.Blocks * uint64(st.Bsize), "available_bytes": st.Bavail * uint64(st.Bsize), "free_inodes": st.Ffree}
	}
	net := map[string]map[string]uint64{}
	for _, line := range strings.Split(read("/proc/net/dev"), "\n") {
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		v := strings.Fields(parts[1])
		if len(v) < 16 {
			continue
		}
		rx, e1 := strconv.ParseUint(v[0], 10, 64)
		tx, e2 := strconv.ParseUint(v[8], 10, 64)
		if e1 == nil && e2 == nil {
			net[strings.TrimSpace(parts[0])] = map[string]uint64{"rx_bytes": rx, "tx_bytes": tx}
		}
	}
	m["network_interfaces"] = net
	// /proc/self/cgroup identifies namespace mapping (no paths from callers).
	m["cgroup_membership"] = read("/proc/self/cgroup")
	m["temp_dir"] = filepath.Clean(os.TempDir())
	return m
}
