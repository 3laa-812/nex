-- name: PurgeSimulationRuns :exec
DELETE FROM sim.simulation_runs WHERE user_id = sqlc.arg('user_id');

-- name: PurgeCareerFitReports :exec
DELETE FROM sim.career_fit_reports WHERE student_id = sqlc.arg('user_id');
