import { getTranslations } from "next-intl/server";
import { Skeleton } from "@/shared/ui";

export default async function Loading() {
  const t = await getTranslations("shell");
  return (
    <div className="mx-auto w-full max-w-3xl space-y-6 px-4 py-8">
      <Skeleton label={t("loading")} lines={2} />
      <Skeleton label={t("loading")} lines={4} />
    </div>
  );
}
