# Review rules

Report only defects you verified in the code. Prefer few, correct findings over many.

- Logic bugs: off-by-one, wrong formula or sign, integer division, empty or nil input.
- Errors: ignored or swallowed errors, panics on bad input, resource leaks (files, goroutines).
- Concurrency: shared state without synchronisation, unsynchronised map writes.
- Floats: equality without the 1e-9 tolerance the tests use.
- Compatibility: a changed exported signature or behaviour that breaks a caller (grep the callers).
- Dependencies: v-star is stdlib only, so flag any new third-party import.
- Tests: new non-trivial logic needs a table-driven test in the same package.
- Docs: exported symbols need doc comments, and formulas need a comment.

Do not comment on style or formatting, and do not praise.
