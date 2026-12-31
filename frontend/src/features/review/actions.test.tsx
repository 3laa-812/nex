import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";

const submitReview = vi.fn();
vi.mock("@/shared/api/review", () => ({ submitReview: (...args: unknown[]) => submitReview(...args) }));
vi.mock("next-intl", () => ({
  useTranslations: () => Object.assign((key: string) => key, { has: () => false }),
}));
vi.mock("@/shared/i18n/navigation", () => ({ useRouter: () => ({ refresh: vi.fn() }), Link: "a" }));

import { ReviewForm } from "./actions";

const criteria = [
  { key: "quality", label: "Quality", weight: 1, levels: [{ score: 0, label: "none" }, { score: 3, label: "great" }] },
];
const form = () => render(<ReviewForm submissionId="s" rubricId="r" criteria={criteria} />);
const click = (name: string | RegExp) => fireEvent.click(screen.getByRole("button", { name }));

afterEach(() => {
  cleanup();
  submitReview.mockReset();
});

describe("ReviewForm", () => {
  it("preselects nothing and refuses to send unscored", () => {
    form();
    expect(screen.queryByRole("radio", { checked: true })).toBeNull();
    click("submitReview");
    expect(screen.getByRole("alert")).toHaveTextContent("scoreAll");
    expect(submitReview).not.toHaveBeenCalled();
  });

  it("requires feedback when the scores mean revision", () => {
    form();
    fireEvent.click(screen.getByRole("radio", { name: /none/ }));
    click("submitReview");
    expect(screen.queryByRole("button", { name: "confirmSend" })).toBeNull();
    expect(submitReview).not.toHaveBeenCalled();
  });

  it("sends the computed verdict only after confirmation", async () => {
    submitReview.mockResolvedValue({ ok: true, value: {} });
    form();
    fireEvent.click(screen.getByRole("radio", { name: /great/ }));
    click("submitReview");
    expect(submitReview).not.toHaveBeenCalled();
    click("confirmSend");
    await waitFor(() => expect(submitReview).toHaveBeenCalledTimes(1));
    expect(submitReview.mock.calls[0][1]).toEqual({
      rubricId: "r",
      scores: [{ criterionKey: "quality", score: 3 }],
      verdict: "verified",
    });
  });
});
