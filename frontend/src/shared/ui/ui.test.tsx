import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { Button } from "./button";
import { Field } from "./field";
import { Icon } from "./icon";

describe("design system components", () => {
  it("only directional icons mirror in RTL", () => {
    const { container } = render(
      <>
        <Icon name="arrow" />
        <Icon name="check" />
        <Icon name="play" />
      </>,
    );
    const mirrors = [...container.querySelectorAll("svg")].map((s) => s.dataset.mirror);
    expect(mirrors).toEqual(["true", "false", "false"]);
  });

  it("field wires label, error and help for screen readers", () => {
    render(<Field label="Email" ltrData error="Bad email" help="Work email" />);
    const input = screen.getByLabelText("Email");
    expect(input).toHaveAttribute("dir", "ltr");
    expect(input).toHaveAttribute("aria-invalid", "true");
    expect(input.getAttribute("aria-describedby")?.split(" ")).toHaveLength(2);
  });

  it("free-text fields default to dir=auto", () => {
    render(<Field label="Name" />);
    expect(screen.getByLabelText("Name")).toHaveAttribute("dir", "auto");
  });

  it("loading button keeps an accessible label and is busy", () => {
    render(<Button loading>Save</Button>);
    const btn = screen.getByRole("button", { name: "Save" });
    expect(btn).toHaveAttribute("aria-busy", "true");
    expect(btn).toBeDisabled();
  });
});
