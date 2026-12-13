import { describe, expect, it } from "vitest";
import { render, screen, within } from "@testing-library/react";
import { SloCadence } from "./SloCadence";
import type { Data } from "./domainquality.panel";
import recorded from "../test/fixtures/domainquality.json";
import { required } from "../test/required";

const NOW = Date.parse("2026-12-13T12:00:00Z");
const cadence = required((recorded as unknown as Data).sloCadence, "recorded cadence");

function metric(label: string): HTMLElement {
  return required(screen.getByText(label).parentElement?.parentElement, label);
}

describe("SloCadence", () => {
  it("shows the live and rollup ages, the interval and the slowest live query with its time", () => {
    render(<SloCadence cadence={cadence} liveStale={false} now={NOW} />);

    expect(within(metric("last live eval")).getByText("5m ago")).toBeInTheDocument();
    expect(within(metric("last rollup")).getByText("never")).toBeInTheDocument();
    expect(within(metric("live interval")).getByText("1 min")).toBeInTheDocument();
    expect(within(metric("slowest live query")).getByText("4 s")).toBeInTheDocument();
    expect(within(metric("slowest live query")).getByText("q084")).toBeInTheDocument();
  });

  it("warns when go-api lowered the live cadence", () => {
    render(<SloCadence cadence={cadence} liveStale={false} now={NOW} />);

    expect(screen.getByRole("status")).toHaveTextContent(/lowered the live SLO cadence to every 1 min/);
    expect(within(metric("live interval")).getByText("1 min")).toHaveClass("text-warn");
  });

  it("warns when the live evaluation is overdue and tones its age", () => {
    render(<SloCadence cadence={{ ...cadence, lowered: false }} liveStale now={NOW} />);

    expect(screen.getByRole("status")).toHaveTextContent(
      "live SLO evaluation last ran 5m ago — it is overdue (expected every 1 min).",
    );
    expect(within(metric("last live eval")).getByText("5m ago")).toHaveClass("text-warn");
  });

  it("raises no warning for a fresh, unlowered cadence", () => {
    render(<SloCadence cadence={{ ...cadence, lowered: false }} liveStale={false} now={NOW} />);

    expect(screen.queryByRole("status")).toBeNull();
    expect(within(metric("last live eval")).getByText("5m ago")).not.toHaveClass("text-warn");
  });

  it("shows a dash when no live query has been timed yet", () => {
    render(
      <SloCadence cadence={{ ...cadence, slowestQuery: "", slowestQueryMs: 0 }} liveStale={false} now={NOW} />,
    );

    expect(within(metric("slowest live query")).getByText("—")).toBeInTheDocument();
  });
});
