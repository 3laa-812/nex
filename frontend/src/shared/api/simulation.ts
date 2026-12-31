import { api } from "./client";
import { send } from "./result";
import type { components } from "./schema";

export type Reflection = components["schemas"]["ReflectionRequest"];

/** Starting again abandons an unfinished run of the same simulation. */
export const createRun = (simulationId: string) =>
  send(() => api.POST("/v1/simulation-runs", { body: { simulationId } }));

/** The step id is the step key, so the server replays a repeated answer. */
export const submitStep = (runId: string, stepId: string, optionId: string) =>
  send(() =>
    api.POST("/v1/simulation-runs/{id}/steps", {
      params: { path: { id: runId } },
      body: { stepKey: stepId, decision: { optionId } },
    }),
  );

export const submitReflection = (runId: string, body: Reflection) =>
  send(() =>
    api.POST("/v1/simulation-runs/{id}/reflection", { params: { path: { id: runId } }, body }),
  );
