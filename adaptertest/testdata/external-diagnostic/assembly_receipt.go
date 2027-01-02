package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/app/diagnosticrun"
)

// This independent test-invocation checker is not a runtime role, a
// production verifier or recovery authority. It verifies the actual selected
// private search callback marker on each distinct normal worker and binds
// them to the current same-binary qualification receipt.
func checkPrivateAssemblyReceipt(path, mode, binary string) error {
	f, e := os.Open(path)
	if e != nil {
		return errors.New("private assembly receipt unavailable")
	}
	defer f.Close()
	data, e := io.ReadAll(io.LimitReader(f, 4<<20+1))
	if e != nil || len(data) > 4<<20 {
		return errors.New("private assembly receipt bounds")
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var q diagnosticrun.Qualification
	var extra any
	if dec.Decode(&q) != nil || !errors.Is(dec.Decode(&extra), io.EOF) ||
		q.Scenario != "normal" || q.Mode != mode || q.ExecutableSHA256 != binary ||
		!q.CoordinatorReportObserved || !q.Coordinator.SearchOverlap || !q.Coordinator.ReplayOverlap ||
		q.Coordinator.DurableComplete != 2 || len(q.Coordinator.Workers) != 2 || len(q.Outcome.Callers) != 2 {
		return errors.New("private assembly normal receipt disagrees with recorded binary/run")
	}
	w := q.Coordinator.Workers
	if w[0].PID < 2 || w[1].PID < 2 || w[0].PID == w[1].PID {
		return errors.New("private assembly worker identity missing")
	}
	prefix := string(q.Outcome.Report.Stderr.Prefix)
	if strings.Count(prefix, "private diagnostic search completed pid=") != 2 {
		return errors.New("private assembly selected callback markers missing or duplicated")
	}
	for i, id := range []string{"T2_request", "T4_request"} {
		marker := fmt.Sprintf("private diagnostic search completed pid=%d fixture=%s\n", w[i].PID, id)
		if strings.Count(prefix, marker) != 1 || q.Outcome.Callers[i].RequestID != id || q.Outcome.Callers[i].Observation != "accepted_authorized" || !q.Outcome.Callers[i].AcceptedBeforeCleanup {
			return errors.New("private assembly selected callback/current caller identity changed")
		}
	}
	if q.Mode == "managed-fixture" && (q.Outcome.ResourcesEstablished || q.Outcome.FallbackSafe) {
		return errors.New("managed fixture cannot establish physical qualification")
	}
	return nil
}
