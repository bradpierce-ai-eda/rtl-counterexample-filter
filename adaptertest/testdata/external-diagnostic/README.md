# Controlled pre-release external module fixture

Only original synthetic configuration strings and diagnostic declarations (not
real credentials, licensed tools or runtime capabilities) are used. The fixture
is outside the normal module import/build graph and uses development-only
`adaptertest` checks when built in a temporary separate module. From the
repository root after reviewed Go setup:

    bash adaptertest/testdata/external-diagnostic/check.sh

The harness stages the relevant public source closure plus the package used
for a forbidden-internal-import negative. It logs the source hashes, makes the
snapshot read-only, creates an explicit test-only staged dependency, runs actual
separate-module ordinary and race tests/build, executes the binary for admission
and refusal, then verifies unchanged source. The shared development driver
consumes unchanged D0 T2/T4 examples and exercises actual typed callbacks and
consumer checks; the external scalar fixture is independently implemented.
The same unchanged shared test driver now exercises the complete private
fixture and both separate one-role compositions with an actual retained
in-tree diagnostic default. The built admission executable composes a private
search callback with the default replay callback after configuration
admission; the re-executed test child paths also exercise mixed compositions.
No operational RTL-search/RTL-replay factory is provided by this seam. The original
same-test-binary re-exec test retains synthetic frozen-result envelopes after
callback checks. A separate shared lower-consumer test now publishes *actual*
returned typed callback values through the real immutable artifact publisher,
SQLite current attempt/intent/ACK and deadline writer. It independently checks
the actual caller frame and reopened durable readback; cases include distinct
reference-only authority, durable negative outcome, stale search, real competing
SQLite writer, mismatched caller authority, independent earlier cutoff and
actual direct-child kill. Inputs and observations remain controlled synthetic
fixtures; all state is disposable. The caller owns its original clock, byte
framing, expected identity, and direct-child observation and reap. Neither the fixture declaration
nor executable hash establishes actual native tool capability.
Use the same version-bound checkout and admitted local checksum-verified Go
module cache when requalifying; no network or actual private module/license is
required. This is not a replacement for the full PA-01 through PA-06 cases,
complete retained L3/L4 caller suite, native operational default factories, connected
worker re-exec and physical runtime qualification.
