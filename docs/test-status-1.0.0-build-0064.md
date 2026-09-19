# Build 0064 Test Status

## Contract coverage

- positive, sequential one-build upgrade validation;
- release build parsing;
- rollback allowed before activation and source retirement;
- rollback rejection after activation or source retirement.

## Environment-dependent gates

Live upgrade, CRD conversion, controller restart, in-flight migration continuity, provider rollback, VM/VMI recovery, and source restoration need dedicated environments and remain unverified.
