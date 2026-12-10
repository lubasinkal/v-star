# Code Review Rules

- Focus strictly on logic bugs, race conditions, unhandled edge cases, SQL/query performance, and breaking contract changes.
- Verify that every modified function signature still matches its callers across the codebase.
- Flag any hardcoded secrets, missing input validation, or silent error swallowing.
- Do NOT leave generic praise, doc comments, or trivial formatting nitpicks.
- New non-trivial logic must come with a table-driven test in the same package (per AGENTS.md).
- Exported symbols need doc comments; formulas should be documented in comments.
