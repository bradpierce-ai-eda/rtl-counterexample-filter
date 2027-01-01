//go:build darwin && arm64 && cgo

package darwin

import (
	"os"
	"syscall"
	"testing"
)

// One real native group list and one PID/task observation of this benchmark
// process. This micro-measurement is not the future full descendant workload.
func BenchmarkNativeObservation(b *testing.B) {
	pid := os.Getpid()
	group, err := syscall.Getpgid(pid)
	if err != nil {
		b.Fatal(err)
	}
	var start, end syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &start); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		ids, err := groupIDs(group)
		if err != nil {
			b.Fatal(err)
		}
		found := false
		for _, current := range ids {
			found = found || current == pid
		}
		if !found {
			b.Fatal("own PID omitted")
		}
		if _, err := observeMember(pid, group); err != nil {
			b.Fatal(err)
		}
	}
	b.StopTimer()
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &end); err != nil {
		b.Fatal(err)
	}
	user := end.Utime.Nano() - start.Utime.Nano()
	system := end.Stime.Nano() - start.Stime.Nano()
	b.ReportMetric(float64(user+system)/float64(b.N), "proc-cpu-ns/op")
	b.ReportMetric(0, "helper-processes/op")
}
