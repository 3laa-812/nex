import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import type { AuthErrorCode } from "@/shared/auth/errors";
import { GoogleSignIn, type SignInLabels } from "./google-sign-in";

const errors = {
  invalid_request: "Incomplete request.",
  provider_rejected: "Google did not confirm your identity.",
  account_suspended: "Account suspended.",
  rate_limited: "Too many attempts.",
  unavailable: "Service unavailable.",
  not_signed_in: "No open session.",
  origin_mismatch: "Untrusted origin.",
  network: "No connection.",
} satisfies Record<AuthErrorCode, string>;

const labels: SignInLabels = {
  button: "Continue with Google",
  working: "Setting up your account…",
  retry: "Try again",
  unconfiguredTitle: "Sign-in is not configured yet",
  unconfiguredBody: "Add a Google client ID first.",
  errors,
};

afterEach(() => {
  cleanup();
  document.getElementById("google-identity-services")?.remove();
});

describe("GoogleSignIn", () => {
  it("says it is not configured instead of showing a dead button", () => {
    render(<GoogleSignIn clientId="" locale="ar" returnTo={null} labels={labels} />);
    expect(screen.getByText(labels.unconfiguredTitle)).toBeInTheDocument();
    expect(screen.getByText(labels.unconfiguredBody)).toBeInTheDocument();
    expect(document.getElementById("google-identity-services")).toBeNull();
    expect(screen.queryByRole("alert")).toBeNull();
  });

  it("loads Google Identity only when a client id is present", () => {
    render(<GoogleSignIn clientId="test-client-id" locale="ar" returnTo="/ar/home" labels={labels} />);
    expect(document.getElementById("google-identity-services")).not.toBeNull();
    expect(screen.queryByText(labels.unconfiguredTitle)).toBeNull();
    expect(screen.queryByRole("alert")).toBeNull();
  });
});
