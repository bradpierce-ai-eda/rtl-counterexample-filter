-- Unaccepted draft local operational leaf; no saved validation confers eligibility.
CREATE TABLE schema_history (
  version INTEGER PRIMARY KEY CHECK(version = 1),
  digest TEXT NOT NULL CHECK(length(digest)=64 AND digest NOT GLOB '*[^0-9a-f]*')
) STRICT;
CREATE TABLE runs (
  run_id TEXT PRIMARY KEY CHECK(length(run_id) BETWEEN 1 AND 128 AND run_id NOT GLOB '*[^A-Za-z0-9_-]*'),
  manifest_digest TEXT NOT NULL CHECK(length(manifest_digest)=64 AND manifest_digest NOT GLOB '*[^0-9a-f]*'),
  profile TEXT NOT NULL CHECK(length(profile) BETWEEN 1 AND 128),
  budget_us INTEGER NOT NULL CHECK(budget_us>0 AND budget_us<=9007199254740991)
) STRICT;
CREATE TABLE offered (
  run_id TEXT NOT NULL REFERENCES runs(run_id),
  request_id TEXT NOT NULL CHECK(length(request_id) BETWEEN 1 AND 128 AND request_id NOT GLOB '*[^A-Za-z0-9_-]*'),
  candidate_id TEXT NOT NULL CHECK(length(candidate_id) BETWEEN 1 AND 128 AND candidate_id NOT GLOB '*[^A-Za-z0-9_-]*'),
  release_us INTEGER NOT NULL CHECK(release_us>=0 AND release_us<=9007199254740991),
  PRIMARY KEY(run_id,request_id),
  UNIQUE(run_id,candidate_id),
  UNIQUE(run_id,request_id,candidate_id)
) STRICT;
CREATE TABLE attempts (
  attempt_id TEXT PRIMARY KEY CHECK(length(attempt_id)=64 AND attempt_id NOT GLOB '*[^0-9a-f]*'),
  run_id TEXT NOT NULL,
  request_id TEXT NOT NULL,
  candidate_id TEXT NOT NULL,
  no INTEGER NOT NULL CHECK(no=1),
  comparison_hash TEXT NOT NULL CHECK(length(comparison_hash)=64 AND comparison_hash NOT GLOB '*[^0-9a-f]*'),
  FOREIGN KEY(run_id,request_id,candidate_id) REFERENCES offered(run_id,request_id,candidate_id),
  UNIQUE(run_id,request_id),
  UNIQUE(attempt_id,comparison_hash)
) STRICT;
CREATE TABLE current_attempt (
  attempt_id TEXT PRIMARY KEY,
  comparison_hash TEXT NOT NULL,
  reference_hash TEXT NOT NULL CHECK(length(reference_hash)=64 AND reference_hash NOT GLOB '*[^0-9a-f]*'),
  candidate_hash TEXT NOT NULL CHECK(length(candidate_hash)=64 AND candidate_hash NOT GLOB '*[^0-9a-f]*'),
  reference_review TEXT NOT NULL CHECK(length(reference_review)=64 AND reference_review NOT GLOB '*[^0-9a-f]*'),
  candidate_review TEXT NOT NULL CHECK(length(candidate_review)=64 AND candidate_review NOT GLOB '*[^0-9a-f]*'),
  authority TEXT NOT NULL CHECK(authority IN ('exact_reference','reference_only')),
  contract TEXT NOT NULL CHECK(contract='rtlfilter.compare/1'),
  job_budget_us INTEGER NOT NULL CHECK(job_budget_us BETWEEN 1 AND 30000000),
  cutoff_us INTEGER NOT NULL CHECK(cutoff_us BETWEEN 1 AND job_budget_us),
  depth INTEGER NOT NULL CHECK(depth BETWEEN 1 AND 256),
  seed INTEGER NOT NULL CHECK(seed BETWEEN 0 AND 4294967295),
  FOREIGN KEY(attempt_id,comparison_hash) REFERENCES attempts(attempt_id,comparison_hash)
) STRICT;
CREATE TABLE artifacts (
  digest TEXT PRIMARY KEY CHECK(length(digest)=64 AND digest NOT GLOB '*[^0-9a-f]*'),
  bytes INTEGER NOT NULL CHECK(bytes BETWEEN 0 AND 16777216)
) STRICT;
CREATE TABLE evidence (
  evidence_id TEXT PRIMARY KEY CHECK(length(evidence_id)=64 AND evidence_id NOT GLOB '*[^0-9a-f]*'),
  attempt_id TEXT NOT NULL UNIQUE,
  comparison_hash TEXT NOT NULL,
  capability_hash TEXT NOT NULL CHECK(length(capability_hash)=64 AND capability_hash NOT GLOB '*[^0-9a-f]*'),
  witness_digest TEXT NOT NULL REFERENCES artifacts(digest),
  replay_digest TEXT NOT NULL REFERENCES artifacts(digest),
  validated_us INTEGER NOT NULL CHECK(validated_us>=0 AND validated_us<=9007199254740991),
  FOREIGN KEY(attempt_id,comparison_hash) REFERENCES attempts(attempt_id,comparison_hash),
  UNIQUE(evidence_id,attempt_id)
) STRICT;
CREATE TABLE current_evidence (
  evidence_id TEXT PRIMARY KEY,
  attempt_id TEXT NOT NULL UNIQUE REFERENCES current_attempt(attempt_id),
  prefix_hash TEXT NOT NULL CHECK(length(prefix_hash)=64 AND prefix_hash NOT GLOB '*[^0-9a-f]*'),
  search_build TEXT NOT NULL CHECK(length(search_build)=64 AND search_build NOT GLOB '*[^0-9a-f]*'),
  tool_run_id TEXT NOT NULL CHECK(length(tool_run_id) BETWEEN 1 AND 128 AND tool_run_id NOT GLOB '*[^A-Za-z0-9_-]*'),
  search_worker TEXT NOT NULL CHECK(length(search_worker) BETWEEN 1 AND 128 AND search_worker NOT GLOB '*[^A-Za-z0-9_-]*'),
  search_job TEXT NOT NULL CHECK(length(search_job) BETWEEN 1 AND 128 AND search_job NOT GLOB '*[^A-Za-z0-9_-]*'),
  ref_observer TEXT NOT NULL CHECK(length(ref_observer)=64 AND ref_observer NOT GLOB '*[^0-9a-f]*'),
  ref_invocation TEXT NOT NULL CHECK(length(ref_invocation) BETWEEN 1 AND 128 AND ref_invocation NOT GLOB '*[^A-Za-z0-9_-]*'),
  ref_build TEXT NOT NULL CHECK(length(ref_build)=64 AND ref_build NOT GLOB '*[^0-9a-f]*'),
  cand_observer TEXT NOT NULL CHECK(length(cand_observer)=64 AND cand_observer NOT GLOB '*[^0-9a-f]*'),
  cand_invocation TEXT NOT NULL CHECK(length(cand_invocation) BETWEEN 1 AND 128 AND cand_invocation NOT GLOB '*[^A-Za-z0-9_-]*'),
  cand_build TEXT NOT NULL CHECK(length(cand_build)=64 AND cand_build NOT GLOB '*[^0-9a-f]*'),
  FOREIGN KEY(evidence_id,attempt_id) REFERENCES evidence(evidence_id,attempt_id),
  CHECK(ref_invocation!=cand_invocation)
) STRICT;
CREATE TABLE terminal_intent (
  attempt_id TEXT PRIMARY KEY REFERENCES attempts(attempt_id),
  decision_id TEXT NOT NULL UNIQUE CHECK(length(decision_id)=64 AND decision_id NOT GLOB '*[^0-9a-f]*'),
  body TEXT NOT NULL CHECK(length(CAST(body AS BLOB)) BETWEEN 1 AND 1048576),
  status TEXT NOT NULL CHECK(status IN ('MISMATCH_CONFIRMED','NO_CONCLUSION')),
  reason TEXT,
  evidence_id TEXT,
  cutoff_us INTEGER NOT NULL CHECK(cutoff_us>0 AND cutoff_us<=9007199254740991),
  abandoned INTEGER NOT NULL DEFAULT 0 CHECK(abandoned IN (0,1)),
  FOREIGN KEY(evidence_id,attempt_id) REFERENCES evidence(evidence_id,attempt_id),
  CHECK((status='MISMATCH_CONFIRMED' AND reason IS NULL AND evidence_id IS NOT NULL)
     OR (status='NO_CONCLUSION' AND reason IS NOT NULL AND length(reason)>0 AND evidence_id IS NULL))
) STRICT;
CREATE TABLE delivery (
  attempt_id TEXT PRIMARY KEY REFERENCES terminal_intent(attempt_id),
  observation TEXT NOT NULL CHECK(observation IN ('complete','failed','unknown')),
  frame_digest TEXT CHECK(frame_digest IS NULL OR (length(frame_digest)=64 AND frame_digest NOT GLOB '*[^0-9a-f]*')),
  CHECK(observation!='complete' OR frame_digest IS NOT NULL)
) STRICT;
CREATE TABLE generation (
  singleton INTEGER PRIMARY KEY CHECK(singleton=1),
  last INTEGER NOT NULL CHECK(last>=0)
) STRICT;
INSERT INTO generation VALUES(1,0);
CREATE TABLE prepared (
  prep_key TEXT PRIMARY KEY CHECK(length(prep_key)=64 AND prep_key NOT GLOB '*[^0-9a-f]*'),
  descriptor TEXT NOT NULL CHECK(length(CAST(descriptor AS BLOB)) BETWEEN 1 AND 1048576),
  generation INTEGER NOT NULL UNIQUE CHECK(generation>0),
  state TEXT NOT NULL CHECK(state IN ('building','ready','invalid')),
  model_digest TEXT REFERENCES artifacts(digest),
  mapping_digest TEXT REFERENCES artifacts(digest),
  CHECK(state!='ready' OR (model_digest IS NOT NULL AND mapping_digest IS NOT NULL))
) STRICT;
CREATE INDEX prepared_state ON prepared(state,prep_key);
-- S1e additive draft operational population, caller and phase records.
CREATE TABLE evaluated_run (
  run_id TEXT PRIMARY KEY REFERENCES runs(run_id),
  arm TEXT NOT NULL CHECK(arm IN ('testbench_only','filter_first','testbench_first','direct_simulation','bounded_lec','witness_profile')),
  replicate INTEGER NOT NULL CHECK(replicate BETWEEN 0 AND 1000),
  sampling_rule TEXT NOT NULL CHECK(length(sampling_rule) BETWEEN 1 AND 128 AND sampling_rule NOT GLOB '*[^A-Za-z0-9_-]*'),
  sample_hash TEXT NOT NULL CHECK(length(sample_hash)=64 AND sample_hash NOT GLOB '*[^0-9a-f]*'),
  offers_hash TEXT CHECK(length(offers_hash)=64 AND offers_hash NOT GLOB '*[^0-9a-f]*'),
  seed INTEGER NOT NULL CHECK(seed BETWEEN 0 AND 4294967295),
  case_cap_us INTEGER NOT NULL CHECK(case_cap_us BETWEEN 1 AND 30000000),
  testbench_hash TEXT NOT NULL CHECK(length(testbench_hash)=64 AND testbench_hash NOT GLOB '*[^0-9a-f]*'),
  bank_hash TEXT NOT NULL CHECK(length(bank_hash)=64 AND bank_hash NOT GLOB '*[^0-9a-f]*'),
  bank_mode TEXT NOT NULL CHECK(bank_mode IN ('disabled','frozen')),
  cache_mode TEXT NOT NULL CHECK(cache_mode IN ('cold','warm','bypass')),
  comparator TEXT NOT NULL CHECK(comparator IN ('available','unavailable','not_applicable')),
  batch_wall_us INTEGER CHECK(batch_wall_us BETWEEN 0 AND 9007199254740991)
) STRICT;
CREATE TABLE bank_member (
  run_id TEXT NOT NULL REFERENCES evaluated_run(run_id),
  sequence_hash TEXT NOT NULL CHECK(length(sequence_hash)=64 AND sequence_hash NOT GLOB '*[^0-9a-f]*'),
  input_signature TEXT NOT NULL CHECK(length(input_signature)=64 AND input_signature NOT GLOB '*[^0-9a-f]*'),
  provenance TEXT NOT NULL CHECK(length(provenance) BETWEEN 1 AND 128 AND provenance NOT GLOB '*[^A-Za-z0-9_-]*'),
  partition TEXT NOT NULL CHECK(partition IN ('tuning','prior')),
  PRIMARY KEY(run_id,sequence_hash)
) STRICT;
CREATE TABLE sample_case (
  run_id TEXT NOT NULL REFERENCES evaluated_run(run_id),
  ordinal INTEGER NOT NULL CHECK(ordinal BETWEEN 0 AND 127),
  candidate_id TEXT NOT NULL CHECK(length(candidate_id) BETWEEN 1 AND 128 AND candidate_id NOT GLOB '*[^A-Za-z0-9_-]*'),
  family TEXT NOT NULL CHECK(length(family) BETWEEN 1 AND 128 AND family NOT GLOB '*[^A-Za-z0-9_-]*'),
  provenance TEXT NOT NULL CHECK(provenance IN ('original','inspected_generated','other_authorized','unavailable')),
  independent_label TEXT NOT NULL CHECK(independent_label IN ('incorrect','valid','unknown')),
  source_record TEXT NOT NULL CHECK(length(source_record)=64 AND source_record NOT GLOB '*[^0-9a-f]*'),
  screen TEXT CHECK(screen IN ('eligible','unsupported','unknown','rights_missing','unreviewed')),
  screen_reason TEXT CHECK(length(screen_reason)<=512),
  inspection_us INTEGER CHECK(inspection_us BETWEEN 0 AND 9007199254740991),
  PRIMARY KEY(run_id,candidate_id),
  UNIQUE(run_id,ordinal),
  CHECK((screen IS NULL AND screen_reason IS NULL AND inspection_us IS NULL) OR
        (screen IS NOT NULL AND screen_reason IS NOT NULL AND inspection_us IS NOT NULL))
) STRICT;
CREATE TABLE evaluation_offer (
  run_id TEXT NOT NULL,
  request_id TEXT NOT NULL,
  candidate_id TEXT NOT NULL,
  comparison_hash TEXT NOT NULL CHECK(length(comparison_hash)=64 AND comparison_hash NOT GLOB '*[^0-9a-f]*'),
  authority TEXT NOT NULL CHECK(authority IN ('exact_reference','reference_only')),
  job_budget_us INTEGER NOT NULL CHECK(job_budget_us BETWEEN 1 AND 30000000),
  caller_cutoff_us INTEGER NOT NULL CHECK(caller_cutoff_us BETWEEN 1 AND 3600000000),
  PRIMARY KEY(run_id,request_id),
  FOREIGN KEY(run_id,request_id,candidate_id) REFERENCES offered(run_id,request_id,candidate_id),
  FOREIGN KEY(run_id,candidate_id) REFERENCES sample_case(run_id,candidate_id)
) STRICT;
CREATE TABLE offer_observation (
  run_id TEXT NOT NULL,
  request_id TEXT NOT NULL,
  disposition TEXT NOT NULL CHECK(disposition IN ('unreleased','ingress_invalid','not_admitted','not_started','terminal','unresolved')),
  admitted_us INTEGER CHECK(admitted_us BETWEEN 0 AND 9007199254740991),
  started_us INTEGER CHECK(started_us BETWEEN 0 AND 9007199254740991),
  job_deadline_us INTEGER CHECK(job_deadline_us BETWEEN 1 AND 30000000),
  ready_us INTEGER CHECK(ready_us BETWEEN 0 AND 30000000),
  producer_status TEXT NOT NULL CHECK(producer_status IN ('MISMATCH_CONFIRMED','NO_CONCLUSION','none','unknown')),
  handoff TEXT NOT NULL CHECK(handoff IN ('complete','failed','none','unknown')),
  PRIMARY KEY(run_id,request_id),
  FOREIGN KEY(run_id,request_id) REFERENCES evaluation_offer(run_id,request_id),
  CHECK(started_us IS NULL OR (admitted_us IS NOT NULL AND started_us>=admitted_us)),
  CHECK((producer_status='MISMATCH_CONFIRMED' AND ready_us IS NOT NULL AND job_deadline_us IS NOT NULL AND ready_us<job_deadline_us)
       OR (producer_status!='MISMATCH_CONFIRMED' AND ready_us IS NULL))
) STRICT;
CREATE TABLE caller_binding (
  attempt_id TEXT PRIMARY KEY REFERENCES current_attempt(attempt_id),
  cutoff_us INTEGER NOT NULL CHECK(cutoff_us BETWEEN 1 AND 3600000000)
) STRICT;
CREATE TABLE caller_observation (
  attempt_id TEXT PRIMARY KEY REFERENCES caller_binding(attempt_id),
  observation TEXT NOT NULL CHECK(observation IN ('accepted_authorized','accepted_reference_only','no_conclusion','invalid','late','unknown')),
  result_id TEXT REFERENCES terminal_intent(decision_id),
  producer_ready_us INTEGER CHECK(producer_ready_us BETWEEN 0 AND 30000000),
  caller_elapsed_us INTEGER CHECK(caller_elapsed_us BETWEEN 0 AND 9007199254740991),
  cleanup TEXT NOT NULL CHECK(cleanup IN ('complete','unresolved','not_applicable')),
  fallback TEXT NOT NULL CHECK(fallback IN ('ran','not_run','unsafe','censored','not_applicable')),
  CHECK((observation IN ('accepted_authorized','accepted_reference_only') AND result_id IS NOT NULL AND producer_ready_us IS NOT NULL AND caller_elapsed_us IS NOT NULL)
    OR (observation='no_conclusion' AND result_id IS NOT NULL AND producer_ready_us IS NULL AND caller_elapsed_us IS NOT NULL)
    OR (observation IN ('invalid','late','unknown') AND result_id IS NULL AND producer_ready_us IS NULL))
) STRICT;
CREATE TABLE phase_observation (
  run_id TEXT NOT NULL,
  candidate_id TEXT NOT NULL,
  sequence INTEGER NOT NULL CHECK(sequence BETWEEN 0 AND 127),
  stage TEXT NOT NULL CHECK(stage IN ('screen','ingress','queue','boot','prepare','cache_load','cache_wait','search','export_trace','replay_compile','replay','artifact_publish','evidence_commit','intent_commit','handoff','testbench','direct_simulation','bounded_lec','cleanup','bank_lookup','bank_update','workflow')),
  profile TEXT NOT NULL CHECK(length(profile) BETWEEN 1 AND 128 AND profile NOT GLOB '*[^A-Za-z0-9_-]*'),
  clock TEXT NOT NULL CHECK(clock IN ('producer_job','caller_run','inspection')),
  start_us INTEGER CHECK(start_us BETWEEN 0 AND 9007199254740991),
  end_us INTEGER CHECK(end_us BETWEEN 0 AND 9007199254740991),
  outcome TEXT NOT NULL CHECK(outcome IN ('completed','raw_witness','confirmed','no_conclusion','accepted','failed','censored','unsupported','skipped','unavailable','unknown')),
  peak_bytes INTEGER CHECK(peak_bytes BETWEEN 0 AND 9007199254740991),
  shared_build_id TEXT CHECK(length(shared_build_id) BETWEEN 1 AND 128 AND shared_build_id NOT GLOB '*[^A-Za-z0-9_-]*'),
  charged_physical INTEGER CHECK(charged_physical IN (0,1)),
  PRIMARY KEY(run_id,candidate_id,sequence),
  FOREIGN KEY(run_id,candidate_id) REFERENCES sample_case(run_id,candidate_id),
  CHECK(start_us IS NULL OR end_us IS NULL OR end_us>=start_us),
  CHECK((shared_build_id IS NULL)=(charged_physical IS NULL))
) STRICT;
CREATE UNIQUE INDEX physical_shared_build_once ON phase_observation(run_id,shared_build_id) WHERE charged_physical=1;
