import { act, fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { Button } from "./button";
import { ChoiceGroup, MultiChoiceGroup } from "./choice-group";
import { initials } from "./avatar";
import { Checkbox, Switch } from "./checkbox";
import { SkillCard } from "./skill-card";
import { ConfidenceStars } from "./stars";
import { ToastProvider, useToast } from "./toast";
import { Input, PasswordInput, Select, Textarea } from "./field";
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

describe("form controls", () => {
  it("reveals a password on request", () => {
    render(<PasswordInput label="Password" showLabel="Show" hideLabel="Hide" />);
    const input = screen.getByLabelText("Password") as HTMLInputElement;
    expect(input.type).toBe("password");
    fireEvent.click(screen.getByRole("button", { name: "Show" }));
    expect(input.type).toBe("text");
  });

  it("disables unchecked pills once the maximum is picked", () => {
    const options = ["a", "b", "c"].map((v) => ({ value: v, label: v }));
    render(<MultiChoiceGroup legend="Pick" max={2} options={options} defaultValue={["a"]} />);
    fireEvent.click(screen.getByRole("checkbox", { name: "b" }));
    expect((screen.getByRole("checkbox", { name: "c" }) as HTMLInputElement).disabled).toBe(true);
    fireEvent.click(screen.getByRole("checkbox", { name: "a" }));
    expect((screen.getByRole("checkbox", { name: "c" }) as HTMLInputElement).disabled).toBe(false);
  });

  it("names checkboxes and switches by their label", () => {
    render(
      <>
        <Checkbox label="Analytics" />
        <Switch label="Motion" />
      </>,
    );
    expect(screen.getByRole("checkbox", { name: "Analytics" })).toBeTruthy();
    expect(screen.getByRole("switch", { name: "Motion" })).toBeTruthy();
  });
});

describe("NEX pieces", () => {
  it("takes initials from the first two words, in either script", () => {
    expect(initials("mariam adel hassan")).toBe("MA");
    expect(initials("مريم عادل")).toBe("مع");
  });

  it("offers confidence as a radio group only when it can change", () => {
    const onChange = vi.fn();
    render(<ConfidenceStars level={2} label="Medium" onChange={onChange} />);
    fireEvent.click(screen.getByRole("radio", { name: "3" }));
    expect(onChange).toHaveBeenCalledWith(3);
  });

  it("makes the hidden face of a skill card inert", () => {
    const { container } = render(
      <SkillCard title="React" level={3} levelLabel="High" summary="s" evidenceTitle="Trail" evidence={[]} showLabel="Show" backLabel="Back" />,
    );
    const faces = () => [...container.querySelectorAll(".nex-card")].map((c) => c.hasAttribute("inert"));
    expect(faces()).toEqual([false, true]);
    fireEvent.click(screen.getByRole("button", { name: "Show" }));
    expect(faces()).toEqual([true, false]);
  });
});

describe("Toast", () => {
  function Push({ tone, action }: { tone: "info" | "danger"; action?: boolean }) {
    const toast = useToast();
    return (
      <button onClick={() => toast({ tone, message: tone, action: action ? { label: "Retry", run: () => {} } : undefined })}>
        push {tone}
      </button>
    );
  }

  it("dismisses itself, but keeps an error that offers an action", () => {
    vi.useFakeTimers();
    render(
      <ToastProvider closeLabel="Close">
        <Push tone="info" />
        <Push tone="danger" action />
      </ToastProvider>,
    );
    fireEvent.click(screen.getByText("push info"));
    fireEvent.click(screen.getByText("push danger"));
    act(() => vi.advanceTimersByTime(6000));
    expect(screen.queryByRole("status")).toBeNull();
    expect(screen.getByRole("alert").textContent).toContain("danger");
    vi.useRealTimers();
  });
});
