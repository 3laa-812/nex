# 07 — Simulation and career fit

## A. Simulation catalogue (`/[locale]/simulations`)

**Backend contract:** `GET /v1/simulations`. Seed code currently creates one simulation.

- Show available published simulations with track, title, summary, version and expected duration if present.
- Explain that a simulation is a practice signal, not a psychometric diagnosis or hiring decision.
- Distinguish not started, in progress and completed runs.
- Empty state points to track/role setup or future simulations.

## B. Simulation introduction (`/[locale]/simulations/[simulationId]`)

- Show objective, scenario context, number of steps and skills observed.
- Explain whether answers can be changed and whether a run can be resumed.
- Start a run with `POST /v1/simulation-runs`.
- Prevent duplicate accidental starts; use server run ID as canonical state.

## C. Interactive run (`/[locale]/simulations/[simulationId]/run`)

### Interaction
- Render one decision step at a time with progress and scenario context.
- Show options as accessible buttons/radio choices.
- Submit choice with `POST /v1/simulation-runs/{id}/steps`.
- Handle duplicate request/retry safely using client step ID/idempotency supported by backend.
- Persist server-confirmed progress; recover in-progress run after refresh.
- Show connection interruption and retry without losing previous answers.
- No countdown or pressure timer unless scenario explicitly requires it.

### Safety/fairness
- Explain scoring dimensions and limitations.
- Do not label a student “unfit” or infer personality/mental-health traits.
- Avoid presenting a single run as a definitive skill level.

## D. Result and reflection (`/[locale]/simulations/runs/[runId]/result`)

- Show completed run, score with explanation, observed skill signals and strengths/opportunities.
- Separate simulation-derived signal from verified mission evidence.
- Prompt a structured reflection: what decision was made, why, what would change next time.
- Save reflection through the backend contract; verify exact endpoint because OpenAPI inventory exposes run retrieval and step submission but reflection operation must be confirmed.
- CTA: open skill-gap report or recommended mission.

## E. Career fit (`/[locale]/career-fit`)

**Backend contract:** `/v1/me/career-fit`, `/v1/me/skill-state`, `/v1/me/gap-report`.

- Display target role and required skills.
- For each skill: required level, current estimate, gap, confidence/freshness and evidence sources where available.
- Show a clear “why this score?” explanation and data provenance.
- Offer next actions: roadmap topic, relevant mission, mentor session.
- Distinguish missing evidence from low skill; unknown is not zero.
- Recompute after verified review or relevant learning changes according to backend rules.

## F. Backend dependencies
- Verify simulation run/step state transitions and score calculation.
- Confirm whether reflection persistence is implemented and contract-exposed.
- Confirm career-fit projection freshness and whether unverified simulation signals are weighted separately from verified evidence.
- Ensure no opaque AI dependency is required for MVP.
