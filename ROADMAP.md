# Roadmap

**Current**: v0.9.0 — Server API & Profit Endpoint
(Exported `Server.Handler()` for embedding, `POST /profit` endpoint wrapping pkg/profit, response caching for idempotent endpoints, concurrency limiter per route)

## v0.8.0 — CLI & API Polish (Released 2026-05-27)
- [DONE] Reserve methods interface (gross/net premium, prospective, retrospective)
- [DONE] In-memory census source (CensusSource interface)
- [DONE] Profit testing / cashflow projection basics (pkg/profit)
- [DONE] Lock public API surface (no breaking changes after this)
- [PARTIAL] Comprehensive error handling + validation
- [MOVED] Deployment examples (Dockerfile for `serve`, Fly.io / Railway one-click) — moved to v0.9.0

## v0.9.0 — Server API & Profit Endpoint (2026-05-29)
- `POST /profit` endpoint for profit testing / cashflow projection
- Exported `Server.Handler()` for embedding and integration testing
- Response caching on all idempotent endpoints (annuity, reserve, profit)
- Per-route concurrency limiting with bounded wait queues
- Deployment examples: Dockerfile for `serve`, Fly.io / Railway one-click config

## v1.0.0 — Stable Core (Mid-June 2026)
The "show to employers / put on CV" version.

- 90%+ test coverage across all packages
- `POST /valuation` endpoint: batch multiple policies → reserves, PV, risk measures
- Flexible assumptions in profit testing (expense inflation, lapses, partial withdrawals)
- "Used by" section starter in README
- Tag v1.0.0 + announce on r/actuary, LinkedIn, Go subreddit

## Done on main (unreleased)
- Commutation functions, Gompertz/Makeham/de Moivre laws, joint-life, select-and-ultimate tables
- `claims` (chain-ladder, Bornhuetter–Ferguson), `credibility` (limited fluctuation, Bühlmann–Straub)
- CLI and Zig port removed; library-only

## v1.1.0 — Advanced Life Models (Late June / Early July 2026)
- Markov chain models (disability, multiple decrements, termination)
- Credibility theory (Bühlmann, Bühlmann-Straub)
- CIR interest rate model
- Percentiles / TVaR improvements

## v1.2.0 — Variance Reduction (July 2026)
- Antithetic variates
- Control variates
- Latin Hypercube sampling
- Target: 2–5x variance reduction on typical risk metrics

## v1.3.0 — Nested Stochastic / ALM (August 2026)
- Couple stochastic interest rates (Vasicek/CIR) with cashflow projections
- Reinvestment risk modelling
- Dynamic policyholder behaviour (surrender when rates move)
- Scenario-dependent asset returns driving liability cashflows

## v2.0.0 — IFRS 17 & Solvency II Module (Q3 2026)
- **Killer feature.** IFRS 17: cashflow grouping, risk adjustment (VaR/CTE → RA),
  CSM (Contractual Service Margin) schedules, coverage units
- Solvency II: SCR calculation, standard formula calibrations
- BEL (Best Estimate Liability) + RA + CSM report output
- P&L / OCI statement projection per cohort
- Distinction between onerous and profitable contracts

## v2.1.0 — Reach (Q4 2026)
- Mack standard errors and ODP bootstrap for `claims`
- Optional WASM build of the pure-Go packages for in-browser illustrations
- Public benchmark and worked-examples repo

---

**Guiding principles**
- v-star is a library: no CLI, no binary releases
- Zero external dependencies forever (Go std lib only)
- Simple, readable code that a Go beginner can follow
- Every formula documented in comments and tested against a textbook value or identity
- Focus on what actuaries actually run daily: valuations, reserves, stochastic risk
