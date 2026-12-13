import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { render, screen, within } from "@testing-library/react";
import { AcquisitionQueue } from "./AcquisitionQueue";
import type { Data } from "./domainquality.panel";
import recorded from "../test/fixtures/domainquality.json";
import { required } from "../test/required";

const NOW = Date.parse("2026-12-13T12:00:00Z");
const acquisition = (recorded as unknown as Data).acquisition;

function rowsOf(heading: string): string[][] {
  const section = required(screen.getByRole("heading", { name: heading }).closest("section"), heading);
  return within(section)
    .getAllByRole("row")
    .slice(1)
    .map((r) => within(r).getAllByRole("cell").map((c) => c.textContent ?? ""));
}

describe("AcquisitionQueue", () => {
  beforeEach(() => {
    vi.useFakeTimers();
    vi.setSystemTime(NOW);
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it("shows the queue depth and the oldest pending age as an age", () => {
    render(<AcquisitionQueue acquisition={required(acquisition, "recorded acquisition")} />);

    expect(screen.getByText("3/64")).toBeInTheDocument();
    expect(screen.getByText("4 min")).toBeInTheDocument();
    expect(screen.getByText("oldest pending")).toBeInTheDocument();
  });

  it("lists each job with track, album, source URL, provenance, scheduled age and elapsed time", () => {
    render(<AcquisitionQueue acquisition={required(acquisition, "recorded acquisition")} />);

    expect(rowsOf("Acquisition queue")).toEqual([
      [
        "Teardrop — Massive Attack",
        "Mezzanine",
        "https://www.youtube.com/watch?v=abc123",
        "user-request",
        "running · download",
        "2m ago",
        "1 min",
      ],
      ["Angel — Massive Attack", "Mezzanine", "—", "radio-seed", "pending", "4m ago", "0 ms"],
    ]);
  });

  it("lists the recent jobs with the failure reason", () => {
    render(<AcquisitionQueue acquisition={required(acquisition, "recorded acquisition")} />);

    expect(rowsOf("Recent acquisitions")).toEqual([
      [
        "Inertia Creeps — Massive Attack",
        "Mezzanine",
        "https://www.youtube.com/watch?v=zzz999",
        "user-request",
        "failed · verify · no match",
        "20m ago",
        "1 min",
      ],
    ]);
  });

  it("marks a missing tool as missing and the rest as present", () => {
    render(<AcquisitionQueue acquisition={required(acquisition, "recorded acquisition")} />);

    const fpcalc = required(screen.getByText("fpcalc").parentElement, "fpcalc metric");
    expect(within(fpcalc).getByText("missing")).toHaveClass("text-critical");
    const ytdlp = required(screen.getByText("yt-dlp").parentElement, "yt-dlp metric");
    expect(within(ytdlp).getByText("present")).toHaveClass("text-ok");
  });

  it("says the depth is unknown instead of showing a number when go-api could not read it", () => {
    const unknown = {
      ...required(acquisition, "recorded acquisition"),
      queue_depth_known: false,
      oldest_pending_age_ms: 0,
      jobs: null,
      recent: null,
    };

    render(<AcquisitionQueue acquisition={unknown} />);

    expect(screen.getByText("unknown")).toBeInTheDocument();
    expect(screen.getByText("none")).toBeInTheDocument();
    expect(screen.getByText("no acquisitions in flight or queued")).toBeInTheDocument();
    expect(screen.getByText("no recent acquisitions")).toBeInTheDocument();
  });

  it("renders a source URL as text, never as markup or a link", () => {
    const hostile = {
      ...required(acquisition, "recorded acquisition"),
      jobs: [
        {
          track_id: "t",
          source_url: "<a href=javascript:alert(1)>x</a>",
          state: "pending",
          scheduled_at: "2026-12-13T11:59:00Z",
          elapsed_ms: 0,
        },
      ],
    };

    const { container } = render(<AcquisitionQueue acquisition={hostile} />);

    expect(screen.getByText("<a href=javascript:alert(1)>x</a>")).toBeInTheDocument();
    expect(container.querySelector("a")).toBeNull();
  });
});
