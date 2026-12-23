-- name: ListSimulations :many
SELECT id, slug, track_id, title, summary, status, version, situation, difficulty, duration_min, skill_ids, created_at, updated_at
FROM sim.simulations
WHERE status = 'published'
ORDER BY slug;

-- name: GetSimulation :one
SELECT id, slug, track_id, title, summary, status, version, situation, difficulty, duration_min, skill_ids, created_at, updated_at
FROM sim.simulations
WHERE id = $1;

-- name: ListSimulationSteps :many
SELECT id, simulation_id, position, prompt, options, skill_weights, terminal, next, created_at
FROM sim.simulation_steps
WHERE simulation_id = $1
ORDER BY position;

-- name: AbandonInProgressRunsByUserSimulation :exec
UPDATE sim.simulation_runs
SET status = 'abandoned', completed_at = now()
WHERE user_id = $1 AND simulation_id = $2 AND status = 'in_progress';

-- name: InsertSimulationRun :one
INSERT INTO sim.simulation_runs (id, user_id, simulation_id, status, sim_version)
VALUES ($1, $2, $3, 'in_progress', $4)
RETURNING id, user_id, simulation_id, status, score, sim_version, started_at, completed_at;

-- name: GetSimulationRun :one
SELECT id, user_id, simulation_id, status, score, sim_version, started_at, completed_at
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
SELECT id, user_id, simulation_id, status, score, sim_version, started_at, completed_at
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

-- name: UpsertSimulationReflection :exec
INSERT INTO sim.reflections (run_id, enjoyed, stress, repeat_it, note)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (run_id) DO UPDATE
SET enjoyed = EXCLUDED.enjoyed, stress = EXCLUDED.stress,
    repeat_it = EXCLUDED.repeat_it, note = EXCLUDED.note, created_at = now();

-- name: GetSimulationReflection :one
SELECT run_id, enjoyed, stress, repeat_it, note, created_at
FROM sim.reflections
WHERE run_id = $1;

-- name: ListReflectedCompletedRuns :many
SELECT r.id, r.user_id, r.simulation_id, r.status, r.score, r.sim_version,
       r.started_at, r.completed_at,
       refl.enjoyed, refl.stress, refl.repeat_it, refl.note, refl.created_at AS reflected_at,
       s.track_id, s.situation
FROM sim.simulation_runs r
JOIN sim.reflections refl ON refl.run_id = r.id
JOIN sim.simulations s ON s.id = r.simulation_id
WHERE r.user_id = $1 AND r.status = 'completed'
ORDER BY r.completed_at DESC;

-- name: SaveCareerFitReport :exec
INSERT INTO sim.career_fit_reports (student_id, based_on_runs, result, computed_at)
VALUES ($1, $2, $3, now())
ON CONFLICT (student_id) DO UPDATE
SET based_on_runs = EXCLUDED.based_on_runs, result = EXCLUDED.result, computed_at = now();

-- name: GetCareerFitReport :one
SELECT student_id, based_on_runs, result, computed_at
FROM sim.career_fit_reports
WHERE student_id = $1;
