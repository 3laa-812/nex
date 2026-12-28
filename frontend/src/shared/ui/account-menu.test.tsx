import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { AccountPanel, AccountTrigger } from "./account-menu";

describe("account menu", () => {
  it("names the trigger with the action and the person, and points it at the panel", () => {
    render(<AccountTrigger panelId="p" label="Account" name="Mariam Adel" compact />);
    const trigger = screen.getByRole("button", { name: "Account: Mariam Adel" });
    expect(trigger.getAttribute("popovertarget")).toBe("p");
  });
  it("renders a labelled popover panel", () => {
    const { container } = render(
      <AccountPanel id="p" label="Account" name="Mariam" email="m@example.com">
        x
      </AccountPanel>,
    );
    const panel = container.querySelector("#p");
    expect(panel?.getAttribute("popover")).toBe("auto");
    expect(panel?.getAttribute("aria-label")).toBe("Account");
  });
});
