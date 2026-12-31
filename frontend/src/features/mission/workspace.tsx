"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import { useTranslations } from "next-intl";
import { createSubmission, type NewSubmission } from "@/shared/api/mission";
import { MAX_SUBMISSION_BYTES, UPLOAD_TYPES, uploadArtifact, type UploadFailure } from "@/shared/api/upload";
import { useRouter } from "@/shared/i18n/navigation";
import { useMutation } from "@/shared/lib/use-mutation";
import { Button, Card, Chip, FileInput, IconButton, Input, Textarea, WriteError } from "@/shared/ui";
import {
  isValid,
  toSubmission,
  validateDraft,
  type Attached,
  type Deliverable,
  type Draft,
} from "./submit-rules";
import { typeKeyOf } from "./model";

type Failed = { deliverableKey: string; name: string; reason: UploadFailure };

/**
 * Where the work is handed in: files upload as they are chosen, and nothing is
 * submitted until the student presses the button.
 */
export function SubmissionForm({
  missionId,
  deliverables,
}: {
  missionId: string;
  deliverables: readonly Deliverable[];
}) {
  const t = useTranslations("mission");
  const router = useRouter();
  const [draft, setDraft] = useState<Draft>({ summary: "", repoUrl: "", commitSha: "", files: [] });
  const [uploading, setUploading] = useState<Record<string, number>>({});
  const [failed, setFailed] = useState<readonly Failed[]>([]);
  const [attempted, setAttempted] = useState(false);
  const uploads = useRef(new Set<AbortController>());
  const submit = useMutation(
    useCallback((body: NewSubmission, key: string) => createSubmission(body, key), []),
  );

  useEffect(() => {
    const running = uploads.current;
    return () => running.forEach((controller) => controller.abort());
  }, []);

  const errors = validateDraft(deliverables, draft);
  const busy = Object.values(uploading).some((count) => count > 0);
  const set = (patch: Partial<Draft>) => setDraft((current) => ({ ...current, ...patch }));
  const bump = (key: string, by: number) =>
    setUploading((current) => ({ ...current, [key]: (current[key] ?? 0) + by }));

  const add = (deliverableKey: string, files: File[]) => {
    setFailed((current) => current.filter((item) => item.deliverableKey !== deliverableKey));
    for (const file of files) {
      const controller = new AbortController();
      uploads.current.add(controller);
      bump(deliverableKey, 1);
      void uploadArtifact(file, { signal: controller.signal }).then((outcome) => {
        uploads.current.delete(controller);
        bump(deliverableKey, -1);
        if (outcome.ok) {
          const attached: Attached = {
            uploadId: outcome.uploadId,
            deliverableKey,
            name: file.name,
            size: file.size,
          };
          setDraft((current) => ({ ...current, files: [...current.files, attached] }));
        } else {
          setFailed((current) => [...current, { deliverableKey, name: file.name, reason: outcome.reason }]);
        }
      });
    }
  };

  const hasRepo = deliverables.some((d) => d.type === "repo");

  return (
    <form
      noValidate
      className="grid gap-6"
      onSubmit={async (event) => {
        event.preventDefault();
        setAttempted(true);
        if (busy || !isValid(errors)) return;
        const result = await submit.run(toSubmission(missionId, draft));
        if (result?.ok) router.push(`/submissions/${result.value.id}`);
      }}
    >
      {hasRepo && (
        <Card className="grid gap-3">
          <h2 className="m-0 text-lg font-bold">{t("type_repo")}</h2>
          <Input
            label={t("repoUrlLabel")}
            help={t("repoUrlHelp")}
            type="url"
            ltrData
            value={draft.repoUrl}
            error={attempted && errors.repoUrl ? t(errors.repoUrl) : undefined}
            onChange={(e) => set({ repoUrl: e.target.value })}
          />
          <Input
            label={t("commitLabel")}
            help={t("commitHelp")}
            ltrData
            maxLength={40}
            value={draft.commitSha}
            error={attempted && errors.commitSha ? t(errors.commitSha) : undefined}
            onChange={(e) => set({ commitSha: e.target.value })}
          />
        </Card>
      )}

      {deliverables
        .filter((d) => d.type !== "repo")
        .map((deliverable) => {
          const files = draft.files.filter((file) => file.deliverableKey === deliverable.key);
          const problem = failed.find((item) => item.deliverableKey === deliverable.key);
          return (
            <Card key={deliverable.key} className="grid gap-3">
              <h2 className="m-0 flex flex-wrap items-center gap-2 text-lg font-bold">
                {t(typeKeyOf(deliverable.type))}
                <Chip>{deliverable.required ? t("required") : t("optional")}</Chip>
              </h2>
              <FileInput
                label={t("chooseFiles", {
                  // Name the type; fall back to the key when two share a type.
                  key: deliverables.filter((d) => d.type === deliverable.type).length > 1
                    ? deliverable.key
                    : t(typeKeyOf(deliverable.type)),
                })}
                help={t("fileHelp", { max: MAX_SUBMISSION_BYTES / 1024 / 1024 })}
                accept={[...UPLOAD_TYPES, ".zip"].join(",")}
                multiple
                onFiles={(chosen) => add(deliverable.key, chosen)}
                error={
                  problem
                    ? t(`upload_${problem.reason}`, { name: problem.name })
                    : attempted && errors.missing.includes(deliverable.key)
                      ? t("fileRequired")
                      : undefined
                }
              />
              {files.length > 0 && (
                <ul className="grid gap-2">
                  {files.map((file) => (
                    <li key={file.uploadId} className="flex items-center justify-between gap-2 text-sm">
                      <bdi className="min-w-0 truncate">{file.name}</bdi>
                      <IconButton
                        icon="trash"
                        label={t("removeFile", { name: file.name })}
                        onClick={() => set({ files: draft.files.filter((f) => f.uploadId !== file.uploadId) })}
                      />
                    </li>
                  ))}
                </ul>
              )}
              {(uploading[deliverable.key] ?? 0) > 0 && (
                <p className="nex-help" role="status">
                  {t("uploading")}
                </p>
              )}
            </Card>
          );
        })}

      <Textarea
        label={t("summaryLabel")}
        help={t("summaryHelp")}
        rows={4}
        maxLength={2000}
        value={draft.summary}
        onChange={(e) => set({ summary: e.target.value })}
      />

      {errors.files && (
        <p className="nex-error" role="alert">
          {t(errors.files)}
        </p>
      )}
      {attempted && !isValid(errors) && (
        <p className="nex-error" role="alert">
          {t("fixFirst")}
        </p>
      )}
      <Button type="submit" className="justify-self-start" loading={submit.pending || submit.done} disabled={busy}>
        {t("submitWork")}
      </Button>
      <WriteError failure={submit.failure} code={submit.code} />
    </form>
  );
}
