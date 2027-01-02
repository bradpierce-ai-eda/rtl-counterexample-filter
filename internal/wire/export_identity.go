package wire

// ExportProjection is a reconciliation of the frozen offered population, not
// a trusted measurement or a substitute for actual DB/outcome observations.
type ExportProjection struct {
	SampleHash, OffersHash, BankSnapshot                                    string
	Sampled, Eligible, Noneligible                                          int
	Unsupported, Unknown, RightsMissing, Unreviewed                         int
	AcceptedAuthorized, ProducerConfirmed, ProducerNoConclusion, NotStarted int
	InspectionTotalUS, BatchWallUS                                          uint64
}

// InspectExport preserves sample and release order independently of cache or
// consumer outcome. Do not silently collapse duplicate or screened-out rows.
func InspectExport(record Record) (ExportProjection, error) {
	var out ExportProjection
	root, err := object(record, "export")
	if err != nil {
		return out, err
	}
	rows, ok := root["rows"].([]any)
	if !ok {
		return out, ErrIdentity
	}
	sample := make([]any, 0, len(rows))
	offers := make([]any, 0, len(rows))
	candidates := make(map[string]bool, len(rows))
	requests := make(map[string]bool, len(rows))
	var lastRelease uint64
	for _, entry := range rows {
		row := entry.(map[string]any)
		candidate := row["candidate_id"].(string)
		request := row["request_id"].(string)
		if candidates[candidate] || requests[request] {
			return ExportProjection{}, ErrIdentity
		}
		candidates[candidate] = true
		requests[request] = true
		s, err := project(row, "candidate_id", "family", "provenance", "independent_label", "source_record")
		if err != nil {
			return ExportProjection{}, err
		}
		sample = append(sample, s)
		out.Sampled++
		inspection := row["inspection_us"].(uint64)
		if inspection > ^uint64(0)-out.InspectionTotalUS {
			return ExportProjection{}, ErrIdentity
		}
		out.InspectionTotalUS += inspection
		switch row["screen"] {
		case "eligible":
			offer, err := project(row, "candidate_id", "request_id", "release_us")
			if err != nil {
				return ExportProjection{}, err
			}
			release, ok := row["release_us"].(uint64)
			if !ok || release < lastRelease {
				return ExportProjection{}, ErrIdentity
			}
			lastRelease = release
			offers = append(offers, offer)
			out.Eligible++
		case "unsupported":
			out.Unsupported++
		case "unknown":
			out.Unknown++
		case "rights_missing":
			out.RightsMissing++
		case "unreviewed":
			out.Unreviewed++
		default:
			return ExportProjection{}, ErrIdentity
		}
		if row["accepted_authorized"] == true {
			out.AcceptedAuthorized++
		}
		switch row["producer_status"] {
		case "MISMATCH_CONFIRMED":
			out.ProducerConfirmed++
		case "NO_CONCLUSION":
			out.ProducerNoConclusion++
		}
		if row["offered"] == "not_started" {
			out.NotStarted++
		}
		// These pairs are in their respective producer-job and caller-run
		// clock domains. Never compare readiness directly with acceptance.
		if row["caller"] == "accepted_authorized" || row["caller"] == "accepted_reference_only" {
			ready, ok1 := row["ready_us"].(uint64)
			deadline, ok2 := row["deadline_us"].(uint64)
			accepted, ok3 := row["caller_accepted_us"].(uint64)
			cutoff, ok4 := row["caller_cutoff_us"].(uint64)
			if !ok1 || !ok2 || !ok3 || !ok4 || ready >= deadline || accepted >= cutoff {
				return ExportProjection{}, ErrResultTiming
			}
		}
	}
	out.Noneligible = out.Sampled - out.Eligible
	out.BatchWallUS = root["batch_wall_us"].(uint64)
	out.SampleHash, err = hashObject("rtlfilter.sample/1", map[string]any{"sampling_rule": root["sampling_rule"], "rows": sample})
	if err != nil {
		return ExportProjection{}, err
	}
	out.OffersHash, err = hashObject("rtlfilter.offers/1", map[string]any{"sample_hash": out.SampleHash, "offers": offers, "run_cap_us": root["run_cap_us"]})
	if err != nil {
		return ExportProjection{}, err
	}
	bank, err := sortedObjects(root["bank_entries"], "sequence")
	if err != nil {
		return ExportProjection{}, err
	}
	out.BankSnapshot, err = hashObject("rtlfilter.bank/1", map[string]any{"mode": root["bank_mode"], "policy": root["bank_policy"], "epoch": root["bank_epoch"], "entries": bank})
	if err != nil {
		return ExportProjection{}, err
	}
	if root["sample_hash"] != out.SampleHash || root["offers_hash"] != out.OffersHash || root["bank_snapshot"] != out.BankSnapshot {
		return ExportProjection{}, ErrIdentity
	}
	return out, nil
}
