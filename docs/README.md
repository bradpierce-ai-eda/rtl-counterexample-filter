# Project documents

Start with [the woven plan](plan.md), which owns current project state, scope and next action.

Its [documentation ownership and synchronization gate](plan.md#documentation-ownership-and-synchronization-gate) defines what each document owns and how documents, code and tests stay aligned. D0 binds the actual [product specification](spec.md), [architecture](architecture.md), [v1 schema](schema-v1.json), [example catalog](examples-v1.json) and [evidence](d0-evidence.md) before implementation. A future `docs/usage.md` will grow with the implemented CLI and tested examples. Existing documents below do not substitute for the complete spec/architecture review.

- [Comparison and witness contract](contract.md)
- [Testing and benchmark design](testing.md)
- [Hosted CI and native qualification](testing.md#hosted-ci-and-native-qualification)
- [Native 8 GB Mac setup and resource plan](macos.md)
- [Tool choices and source evidence](toolchain.md)
- [Architectural principles](design-principles.md)
- [Persistent operational records: D0 design brief](storage.md)
- [Bring your own tools: privately maintained adapter design and qualification](interfaces.md#independently-maintained-private-adapters)

- [Thin interfaces and capability contracts: D0 design brief](interfaces.md)
- [Retargetability and initial platform scope](interfaces.md#retargetability-and-initial-platform-scope)
- [Primary-platform continuation](s1-platform-continuation.md)
- [P1 reviewed lifecycle/resource-governance proposal and receiving checks](s1-lifecycle-p1.md)
- [Go package selection and qualification: D0 design brief](go-packages.md)
- [Make entry point and Task-owned recipes](go-packages.md#make-entry-point-and-task-recipes)
- [Reviewed product specification (D0)](spec.md)
- [Reviewed architecture (D0)](architecture.md)
- [Bundled versioned JSON Schema](schema-v1.json) and [non-executable examples](examples-v1.json)
- [D0 evidence and test design baseline](d0-evidence.md)
- [Prepared-reference reuse: D0 design brief](reference-cache.md)
- [JSON formats, RTL values and compatibility: D0 design brief](json-formats.md)
- [Deadline and reporting qualification](testing.md#deadline-and-reporting-qualification-designs)
- [Witness-bank evaluation controls](testing.md#witness-bank-evaluation-controls)
- [Plan review and repairs](review.md)
- [Adversarial code style review policy](../CONTRIBUTING.md#adversarial-code-style-review)
- [Our code, read-only dependencies and regeneration policy](../CONTRIBUTING.md#owned-code-dependencies-and-generated-output)

These documents specify work to build and test. They do not claim that the prototype or native Mac measurements already exist.

[Testing](testing.md#four-required-testing-levels) owns the four required levels, [D0 compatibility baseline](testing.md#compatibility-baseline-required-in-d0), unchanged shared-contract/caller expectations for same-contract replacements, and [component readiness before integration](testing.md#component-qualification-before-application-integration). Boundary changes discovered during integration follow its review/requalification loop; the plan records current authority and acceptance.

The prepared-reference brief owns D0's checkpoint, identity, both-worker reuse, invalidation/recovery and budget obligations; [RC-01–RC-12](testing.md#prepared-reference-cache-qualification-designs-required-in-d0) assigns qualification. The reviewed spec/architecture define resulting behavior and mechanisms; cache eligibility never replaces current-source replay.

The JSON brief requires actual initial versioned schema/example files to be authored and reviewed in D0 with exact value/mapping, strict validation, compatibility and canonical-identity rules. [IO-01–IO-12](testing.md#json-and-rtl-encoding-qualification-designs-required-in-d0) assigns later executable qualification before affected application use. Reviewed [v1 schema](schema-v1.json) and [examples](examples-v1.json) are authored and structurally checked; D0 design acceptance is recorded in review.md, not a Go/native qualification claim.

The current plan also binds [independent replay context and trust](contract.md#independent-original-rtl-replay-and-input-trust), [terminal recovery](storage.md#publication-and-recovery-walkthroughs-required-in-d0), [arrival and admission](testing.md#arrival-and-admission-evaluation-controls) and [verification-workflow evaluation](testing.md#verification-workflow-comparison). These are required design/test inputs to D0 and later slices, not implemented capabilities. [Caller failure and decision authority](contract.md#caller-failure-and-decision-boundary), RP-05 two-state eligibility and FP-04 early economic feasibility use existing boundaries and slice exits; no additional production machinery is implied. RP-06 deterministic eligibility, DL-07 launch/registration cleanup, and EV-05/06 matched short-budget comparator and pre-screen population/cost checks reuse those same contracts and driver. RP-07 causal eligibility, EV-07 reverse ordering, EV-08 witness-first search effort, RC-13 optional replay compilation and the [early prevention tests](testing.md#early-installation-and-user-facing-qualification) are additional planning obligations, not measured results.
