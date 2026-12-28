import type { Metadata } from "next";
import { getTranslations, setRequestLocale } from "next-intl/server";
import { Link } from "@/shared/i18n/navigation";
import { Gallery } from "./gallery";
import {
  Button,
  Card,
  ChoiceGroup,
  Heading,
  Icon,
  Input,
  Select,
  StatusChip,
  Swatch,
  Textarea,
  type Status,
} from "@/shared/ui";

export async function generateMetadata({ params }: PageProps<"/[locale]/design-system">): Promise<Metadata> {
  const { locale } = await params;
  const t = await getTranslations({ locale, namespace: "ds" });
  return { title: t("title"), robots: { index: false } };
}

const TONES = [
  ["surface", "toneSurface"],
  ["sun", "toneSun"],
  ["soft", "toneSoft"],
  ["ink", "toneInk"],
] as const;

/** Semantic token names, shown as --nex-color-<name>. */
const SWATCHES = [
  "bg",
  "surface",
  "surface-sunken",
  "surface-ink",
  "surface-sun",
  "surface-pink",
  "surface-pink-soft",
  "text",
  "text-muted",
  "text-accent",
  "line-soft",
  "success",
  "success-soft",
  "danger",
  "danger-soft",
] as const;

const STATUSES: Status[] = ["open", "in_progress", "in_review", "verified"];

// Living reference: every shared component in both directions and themes.
// Use the header switches to check LTR/RTL × light/dark before shipping UI.
export default async function DesignSystemPage({ params }: PageProps<"/[locale]/design-system">) {
  const { locale } = await params;
  setRequestLocale(locale);
  const t = await getTranslations({ locale, namespace: "ds" });
  const s = await getTranslations({ locale, namespace: "status" });

  return (
    <div className="mx-auto flex w-full max-w-(--container-page) flex-col gap-12 px-4 py-12">
      <Heading>{t("title")}</Heading>

      <section className="flex flex-col gap-4">
        <h2 className="m-0 text-xl font-black">{t("buttons")}</h2>
        <div className="flex flex-wrap items-center gap-6">
          <Button>{t("primary")}</Button>
          <Button variant="secondary">{t("secondary")}</Button>
          <Button variant="sun" size="sm">{t("sun")}</Button>
          <Button loading>{t("loading")}</Button>
          <Button disabled>{t("disabled")}</Button>
          <Button variant="text">{t("textButton")}</Button>
          <Link href="/design-system" className="nex-link">
            {t("link")} <Icon name="handArrow" />
          </Link>
        </div>
      </section>

      <section className="flex flex-col gap-4">
        <h2 className="m-0 text-xl font-black">{t("status")}</h2>
        <div className="flex flex-wrap gap-8">
          {STATUSES.map((st) => (
            <StatusChip key={st} status={st}>
              {s(st)}
            </StatusChip>
          ))}
        </div>
      </section>

      <section className="flex flex-col gap-6">
        <h2 className="m-0 text-xl font-black">{t("cards")}</h2>
        <div className="grid gap-8 pt-6 md:grid-cols-2">
          <Card tape tilt="start" lift note={t("processVerified")}>
            <h3 className="m-0 text-2xl font-black">{t("skillTitle")}</h3>
            <p className="m-0 text-sm">{t("skillBody")}</p>
            <span className="self-start rounded-xs bg-sun px-2 text-xs font-bold text-on-sun">
              {t("confidence")}
            </span>
          </Card>
          <Card tone="sun" tilt="end" lift>
            <h3 className="m-0 text-2xl font-black">{t("missionTitle")}</h3>
            <p className="m-0 text-sm">{t("missionMeta")}</p>
            <StatusChip status="in_review">{s("in_review")}</StatusChip>
          </Card>
        </div>
      </section>

      <section className="flex flex-col gap-4">
        <h2 className="m-0 text-xl font-black">{t("tones")}</h2>
        <div className="grid gap-6 md:grid-cols-2">
          {TONES.map(([tone, label]) => (
            <Card key={tone} tone={tone}>
              <h3 className="m-0 text-lg font-black">{t(label)}</h3>
              <p className="m-0 text-sm text-muted">{t("toneBody")}</p>
              <StatusChip status="open">{s("open")}</StatusChip>
              <Button variant="secondary" size="sm" className="self-start">{t("secondary")}</Button>
            </Card>
          ))}
        </div>
      </section>

      <section className="flex flex-col gap-4">
        <h2 className="m-0 text-xl font-black">{t("colors")}</h2>
        <ul className="m-0 grid list-none grid-cols-2 gap-3 p-0 sm:grid-cols-3 lg:grid-cols-5">
          {SWATCHES.map((name) => (
            <li key={name} className="flex flex-col gap-1">
              <Swatch name={name} />
              <code className="text-2xs">{name}</code>
            </li>
          ))}
        </ul>
      </section>

      <section className="flex max-w-xl flex-col gap-4">
        <h2 className="m-0 text-xl font-black">{t("fields")}</h2>
        <Input label={t("name")} help={t("nameHelp")} autoComplete="name" />
        <Input label={t("email")} type="email" ltrData autoComplete="email" error={t("emailError")} defaultValue="alaa@" />
        <Input label={t("bidi")} defaultValue="أنا أتعلم React.js و Next.js 14 (الإصدار 14) مع NEX!" />
        <Select
          label={t("select")}
          placeholder={t("selectPlaceholder")}
          options={TONES.map(([value, label]) => ({ value, label: t(label) }))}
        />
        <Textarea label={t("textarea")} help={t("textareaHelp")} />
        <ChoiceGroup
          legend={t("choices")}
          defaultValue="sun"
          options={TONES.map(([value, label]) => ({ value, label: t(label) }))}
        />
      </section>

      <Gallery />
    </div>
  );
}
