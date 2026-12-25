import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";

vi.mock("next-intl", () => ({
  useTranslations: () => (key: string) => key,
}));
vi.mock("@/shared/i18n/navigation", () => ({
  useRouter: () => ({ replace: vi.fn(), refresh: vi.fn() }),
}));

import { ResetPasswordForm } from "./reset-password-form";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("ResetPasswordForm", () => {
  it("shows an invalid link state when the token is missing", () => {
    render(<ResetPasswordForm token="" />);
    expect(screen.getByRole("alert")).toHaveTextContent("invalidLink");
    expect(screen.queryByLabelText("newPassword")).not.toBeInTheDocument();
  });

  it("rejects mismatched passwords without calling the API", async () => {
    const fetchMock = vi.fn();
    vi.stubGlobal("fetch", fetchMock);
    render(<ResetPasswordForm token="reset-token" />);

    fireEvent.change(screen.getByLabelText("newPassword"), { target: { value: "NewPassw0rd!" } });
    fireEvent.change(screen.getByLabelText("confirmPassword"), { target: { value: "Different1!" } });
    fireEvent.click(screen.getByRole("button", { name: "resetSubmit" }));

    expect(await screen.findByRole("alert")).toHaveTextContent("passwordMismatch");
    expect(fetchMock).not.toHaveBeenCalled();
  });

  it("posts the token and new password and confirms success", async () => {
    const fetchMock = vi.fn().mockResolvedValue(new Response(null, { status: 204 }));
    vi.stubGlobal("fetch", fetchMock);
    render(<ResetPasswordForm token="reset-token" />);

    fireEvent.change(screen.getByLabelText("newPassword"), { target: { value: "NewPassw0rd!" } });
    fireEvent.change(screen.getByLabelText("confirmPassword"), { target: { value: "NewPassw0rd!" } });
    fireEvent.click(screen.getByRole("button", { name: "resetSubmit" }));

    await waitFor(() => expect(screen.getByRole("status")).toHaveTextContent("resetDone"));
    expect(fetchMock).toHaveBeenCalledWith(
      "/api/v1/auth/password/reset",
      expect.objectContaining({
        method: "POST",
        body: JSON.stringify({ token: "reset-token", newPassword: "NewPassw0rd!" }),
      }),
    );
  });

  it("maps an expired token response to the invalid link message", async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      new Response(JSON.stringify({ code: "token_invalid" }), {
        status: 400,
        headers: { "content-type": "application/problem+json" },
      }),
    );
    vi.stubGlobal("fetch", fetchMock);
    render(<ResetPasswordForm token="expired-token" />);

    fireEvent.change(screen.getByLabelText("newPassword"), { target: { value: "NewPassw0rd!" } });
    fireEvent.change(screen.getByLabelText("confirmPassword"), { target: { value: "NewPassw0rd!" } });
    fireEvent.click(screen.getByRole("button", { name: "resetSubmit" }));

    expect(await screen.findByRole("alert")).toHaveTextContent("invalidLink");
  });
});
