import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { Button } from "./button";
import { ChoiceGroup } from "./choice-group";
import { Input, Select, Textarea } from "./field";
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
    render(<Input label="Email" ltrData error="Bad email" help="Work email" />);
    const input = screen.getByLabelText("Email");
    expect(input).toHaveAttribute("dir", "ltr");
    expect(input).toHaveAttribute("aria-invalid", "true");
    expect(input.getAttribute("aria-describedby")?.split(" ")).toHaveLength(2);
  });

  it("free-text fields default to dir=auto", () => {
    render(<Input label="Name" />);
    expect(screen.getByLabelText("Name")).toHaveAttribute("dir", "auto");
  });

  it("loading button keeps an accessible label and is busy", () => {
    render(<Button loading>Save</Button>);
    const btn = screen.getByRole("button", { name: "Save" });
    expect(btn).toHaveAttribute("aria-busy", "true");
    expect(btn).toBeDisabled();
  });
});

describe("Select and Textarea", () => {
  it("labels the control and renders the placeholder before the options", () => {
    render(<Select label="Goal" placeholder="Pick one" options={[{ value: "job", label: "A job" }]} />);
    const options = [...(screen.getByLabelText("Goal") as HTMLSelectElement).options];
    expect(options.map((o) => [o.value, o.textContent])).toEqual([
      ["", "Pick one"],
      ["job", "A job"],
    ]);
  });

  it("describes a textarea with its help text", () => {
    render(<Textarea label="Bio" help="Two lines" />);
    expect(screen.getByLabelText("Bio").getAttribute("aria-describedby")).toMatch(/-help$/);
  });
});

describe("ChoiceGroup", () => {
  it("is a named radio group that reports the picked value", () => {
    const onChange = vi.fn();
    render(
      <ChoiceGroup
        legend="Year"
        value="1"
        onChange={onChange}
        options={[
          { value: "1", label: "First" },
          { value: "2", label: "Second" },
        ]}
      />,
    );
    expect(screen.getByRole("group", { name: "Year" })).toBeTruthy();
    expect((screen.getByRole("radio", { name: "First" }) as HTMLInputElement).checked).toBe(true);
    fireEvent.click(screen.getByRole("radio", { name: "Second" }));
    expect(onChange).toHaveBeenCalledWith("2");
  });
});
