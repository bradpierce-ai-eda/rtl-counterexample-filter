package sourceadmit

import (
	"crypto/sha256"
	"fmt"

	api "github.com/bradpierce-ai-eda/rtl-counterexample-filter/adapterapi"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/runner"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/wire"
)

const observerName = "__rtlf_observer.sv"

// Approval must be selected by trusted composition before reading an incoming
// request. Hashes copied from the incoming request are not an approval. The
// observer is reviewed separately (not supplied by either original).
type Approval struct {
	Request              wire.RequestBinding
	Reference, Candidate ObserverApproval
}
type ObserverApproval struct {
	ContextHash, ReviewHash string
	SHA256                  string
	Bytes                   []byte
}

// Bound retains an independently approved, structurally checked request and
// detached observer bytes. Not a certificate of HDL legality or replay proof.
type Bound struct {
	ref, cand                 api.Context
	refObserver, candObserver ObserverApproval
}

func Bind(request wire.Record, a Approval) (*Bound, error) {
	checked, err := wire.CheckCurrentRequest(request, a.Request)
	if err != nil {
		return nil, err
	}
	id := a.Request.Identity
	for _, s := range []struct {
		o               ObserverApproval
		context, review string
	}{
		{a.Reference, id.ReferenceHash, id.ReferenceReviewHash},
		{a.Candidate, id.CandidateHash, id.CandidateReviewHash},
	} {
		if s.o.ContextHash != s.context || s.o.ReviewHash != s.review || len(s.o.Bytes) == 0 || len(s.o.Bytes) > runner.MaxCaptureBytes || fmt.Sprintf("%x", sha256.Sum256(s.o.Bytes)) != s.o.SHA256 {
			return nil, fmt.Errorf("source: missing or stale independently approved observer")
		}
	}
	r := checked.OwnedRequest()
	a.Reference.Bytes = append([]byte(nil), a.Reference.Bytes...)
	a.Candidate.Bytes = append([]byte(nil), a.Candidate.Bytes...)
	for _, c := range []api.Context{r.Comparison.Reference, r.Comparison.Candidate} {
		for _, f := range c.Files {
			if f.Path == observerName {
				return nil, fmt.Errorf("source: observer path collision")
			}
		}
		for _, d := range c.IncludeDirs {
			if d == observerName {
				return nil, fmt.Errorf("source: observer path collision")
			}
		}
	}
	return &Bound{r.Comparison.Reference, r.Comparison.Candidate, a.Reference, a.Candidate}, nil
}
