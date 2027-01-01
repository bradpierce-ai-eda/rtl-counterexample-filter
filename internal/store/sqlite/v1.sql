-- Initial local operational leaf: fixture-scoped rows; no saved validation confers eligibility.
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
