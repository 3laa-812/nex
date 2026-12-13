-- name: ListSimulations :many
SELECT id, slug, track_id, title, summary, status, version, created_at, updated_at
FROM sim.simulations
WHERE status = 'published'
ORDER BY slug;

-- name: GetSimulation :one
SELECT id, slug, track_id, title, summary, status, version, created_at, updated_at
FROM sim.simulations
WHERE id = $1;

-- name: ListSimulationSteps :many
SELECT id, simulation_id, position, prompt, options, skill_weights, created_at
FROM sim.simulation_steps
WHERE simulation_id = $1
ORDER BY position;

-- name: InsertSimulationRun :one
INSERT INTO sim.simulation_runs (id, user_id, simulation_id, status)
VALUES ($1, $2, $3, 'in_progress')
RETURNING id, user_id, simulation_id, status, score, started_at, completed_at;

-- name: GetSimulationRun :one
SELECT id, user_id, simulation_id, status, score, started_at, completed_at
FROM sim.simulation_runs
WHERE id = $1;

-- name: InsertSimulationRunStep :one
INSERT INTO sim.simulation_run_steps (id, run_id, step_id, client_step_id, choice, result)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (run_id, client_step_id) DO NOTHING
RETURNING id, run_id, step_id, client_step_id, choice, result, created_at;

-- name: GetSimulationRunStepByClient :one
SELECT id, run_id, step_id, client_step_id, choice, result, created_at
FROM sim.simulation_run_steps
WHERE run_id = $1 AND client_step_id = $2;

-- name: ListSimulationRunSteps :many
SELECT id, run_id, step_id, client_step_id, choice, result, created_at
FROM sim.simulation_run_steps
WHERE run_id = $1
ORDER BY created_at;

-- name: ListCompletedRunsByUser :many
SELECT id, user_id, simulation_id, status, score, started_at, completed_at
FROM sim.simulation_runs
WHERE user_id = $1;

-- name: CompleteSimulationRun :exec
UPDATE sim.simulation_runs
SET status = 'completed', completed_at = now(), score = $2
WHERE id = $1;

-- name: AbandonStaleRuns :execrows
UPDATE sim.simulation_runs
SET status = 'abandoned', completed_at = now()
WHERE status = 'in_progress' AND started_at < $1;

