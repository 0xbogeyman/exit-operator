# Exit Operator Build 0064 — Upgrade and Rollback Testing

Build 0064 adds a deterministic contract for sequential operator upgrades and safe rollback eligibility.

## Upgrade contract

An upgrade must move exactly one build forward and use a known checkpoint: `prepared`, `validated`, or `activated`. The release parser recognizes the `-build-NNNN` form used by Exit Operator release metadata.

## Rollback contract

Rollback is permitted before activation only while the source has not been retired. After activation, rollback requires an approved compensation plan. After source retirement it is blocked; restoring the source requires a separately governed recovery procedure.

## Evidence boundary

These are code-level contract tests. They do not perform an in-cluster upgrade, mutate a CRD, restart an operator, restore a source VM, or validate a provider-side recovery path.
