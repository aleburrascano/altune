import { describe, it, expect, afterEach, beforeEach, vi } from "vitest";
import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import DomainQualityPanel, { type Data } from "./domainquality.panel";
import type { Snapshot, State } from "../types";
import { required } from "../test/required";
import recorded from "../test/fixtures/domainquality.json";
import { MemoryRouter, Route, Routes } from "react-router-dom";
import type uPlot from "uplot";
import { BucketDetail } from "../components/BucketDetail";
import { TokensContext, type TokenProvider } from "../api";

const plots = vi.hoisted(() => [] as { opts: uPlot.Options; data: uPlot.AlignedData }[]);

vi.mock("uplot", () => ({
  default: function FakePlot(this: unknown, opts: uPlot.Options, data: uPlot.AlignedData) {
    plots.push({ opts, data });
    return { setSize: () => {}, destroy: () => {} };
  },
}));

const noQueueFacts = {
  queue_depth_known: true,
  oldest_pending_age_ms: 0,
  jobs: [],
  recent: [],
  verification: { yt_dlp: true, ffmpeg: true, ffprobe: true, fpcalc: true },
};

function snap(state: State, data: Data): Snapshot<Data> {
  return {
    id: "domainquality",
    title: "Domain quality",
    state,
    severity: "ok",
    headline: "",
    updatedAt: new Date().toISOString(),
    data,
  };
}

const fullData: Data = {
  eval: {
    enabled: true,
    paused: false,
    state: "scored",
    score: 0.87,
    baseline: 0.8,
    last_run: new Date().toISOString(),
    queries: [],
  },
  evalStale: false,
  evalAgeStale: false,
  acquisition: {
    in_flight: 1,
    succeeded: 47,
    failed: 3,
    rejected: 0,
    queue_depth: 2,
    queue_capacity: 16,
    ...noQueueFacts,
  },
  acqStale: false,
  acqWindow: { rate: 0.9, completed: 10 },
  slos: [
    {
      name: "offline-save-eventually-ready",
      feature: "offline",
      tier: "headline",
      target: 0.99,
      windowDays: 28,
      good: 0,
      total: 0,
      attainment: null,
      budgetRemaining: null,
      burn1h: 0,
      burn24h: 0,
      status: "pending-events",
      evaluatedAt: null,
    },
    {
      name: "search-first-result",
      feature: "search",
      tier: "diagnostic",
      target: 0.9,
      windowDays: 28,
      good: 95,
      total: 100,
      attainment: 0.95,
      budgetRemaining: 0.5,
      burn1h: 0.5,
      burn24h: 0.4,
      status: "ok",
      evaluatedAt: null,
    },
    {
      name: "account-signin-1s",
      feature: "account",
      tier: "headline",
      target: 0.95,
      windowDays: 28,
      good: 90,
      total: 100,
      attainment: 0.9,
      budgetRemaining: -1,
      burn1h: 3,
      burn24h: 1.5,
      status: "burning",
      evaluatedAt: new Date(Date.now() - 90_000).toISOString(),
    },
  ],
  sloStale: false,
  sloEvaluated: true,
  sloCadence: null,
  sloLiveStale: false,
};

describe("DomainQualityPanel", () => {
  it.each<State>(["live", "stale", "source_down"])("renders the %s state cleanly", (state) => {
    const { container } = render(
      <DomainQualityPanel snapshot={snap(state, fullData)} range="1h" />,
    );
    const label = state === "source_down" ? "SOURCE DOWN" : state.toUpperCase();
    expect(screen.getByText(label)).toBeInTheDocument();
    expect(container.querySelector(".panel-json")).toBeNull();
    expect(screen.getByText("0.87")).toBeInTheDocument();
    expect(container.textContent).toContain("90%");
    expect(container.textContent).not.toContain("single-provider");
  });

  it("lists the SLOs headline first with attainment, budget, burn and a status word", () => {
    render(<DomainQualityPanel snapshot={snap("live", fullData)} range="1h" />);

    const table = required(screen.getByText("account-signin-1s").closest("table"), "SLO table");
    const rows = within(table).getAllByRole("row").slice(1);

    expect(rows.map((r) => within(r).getAllByRole("cell")[0].textContent)).toEqual([
      "account-signin-1s",
      "offline-save-eventually-ready",
      "search-first-result",
    ]);
    const burning = within(rows[0]).getAllByRole("cell").map((c) => c.textContent);
    expect(burning).toEqual([
      "account-signin-1s",
      "account",
      "headline",
      "90.00%",
      "95.00%",
      "-100%",
      "3.0",
      "burning",
      "1m ago",
    ]);
    const pending = within(rows[1]).getAllByRole("cell").map((c) => c.textContent);
    expect(pending.slice(3)).toEqual(["—", "99.00%", "—", "0.0", "pending events", "never"]);
  });

  it("sorts the budget column numerically with a negative budget first and a missing one last", async () => {
    render(<DomainQualityPanel snapshot={snap("live", fullData)} range="1h" />);
    const table = required(screen.getByText("account-signin-1s").closest("table"), "SLO table");

    await userEvent.click(within(table).getByRole("button", { name: /Budget left/ }));

    const names = within(table)
      .getAllByRole("row")
      .slice(1)
      .map((r) => within(r).getAllByRole("cell")[0].textContent);
    expect(names).toEqual(["account-signin-1s", "search-first-result", "offline-save-eventually-ready"]);
  });

  it("says so when go-api is not evaluating or the SLO read is stale", () => {
    const off: Data = { ...fullData, sloEvaluated: false, sloStale: true };
    render(<DomainQualityPanel snapshot={snap("live", off)} range="1h" />);

    expect(screen.getByText(/not evaluating SLOs/)).toBeInTheDocument();
    expect(screen.getByText(/SLO read is stale/)).toBeInTheDocument();
  });

  it("renders the recorded response: errored eval queries, queue, tools, cadence warnings and evaluated ages", () => {
    const { container } = render(
      <DomainQualityPanel snapshot={snap("live", recorded as unknown as Data)} range="1h" />,
    );

    expect(container.textContent).toContain("3 errored");
    expect(screen.getByRole("heading", { name: "Acquisition queue" })).toBeInTheDocument();
    expect(screen.getByRole("heading", { name: "Acquisition tools" })).toBeInTheDocument();
    expect(screen.getByRole("heading", { name: "SLO evaluation" })).toBeInTheDocument();
    expect(screen.getByText(/lowered the live SLO cadence/)).toBeInTheDocument();
    expect(screen.getByText(/live SLO evaluation last ran/)).toBeInTheDocument();
    expect(screen.getByText("Teardrop — Massive Attack")).toBeInTheDocument();
    const table = required(screen.getByText("account-signin-1s").closest("table"), "SLO table");
    expect(within(table).getByRole("columnheader", { name: "Evaluated" })).toBeInTheDocument();
  });

  it("shows no queue or cadence section when the sources are absent", () => {
    const none: Data = { ...fullData, acquisition: null, sloCadence: null };
    render(<DomainQualityPanel snapshot={snap("live", none)} range="1h" />);

    expect(screen.queryByRole("heading", { name: "Acquisition queue" })).toBeNull();
    expect(screen.queryByRole("heading", { name: "SLO evaluation" })).toBeNull();
  });

  it("shows an empty-state line when no SLOs are served", () => {
    const none: Data = { ...fullData, slos: null };
    render(<DomainQualityPanel snapshot={snap("live", none)} range="1h" />);

    expect(screen.getByText("no SLOs reported")).toBeInTheDocument();
    expect(screen.queryByText(/not evaluating SLOs/)).toBeNull();
  });

  it("renders the recent-window acquisition rate, not the lifetime ratio", async () => {
    const spiking: Data = {
      ...fullData,
      acquisition: {
        in_flight: 0,
        succeeded: 990,
        failed: 10,
        rejected: 0,
        queue_depth: 0,
        queue_capacity: 16,
        ...noQueueFacts,
      },
      acqWindow: { rate: 0.2, completed: 50 },
    };
    const { container } = render(
      <DomainQualityPanel snapshot={snap("live", spiking)} range="1h" />,
    );
    expect(screen.getByText("20%")).toBeInTheDocument();
    expect(container.textContent).not.toContain("99%");
    const hint = screen.getByRole("button", { name: "About acquisition" });
    hint.focus();
    await waitFor(() => expect(hint).toHaveAccessibleDescription(/50 recent/));
  });

  it("shows no recent acquisition data when the window is empty", async () => {
    const idle: Data = { ...fullData, acqWindow: null };
    render(<DomainQualityPanel snapshot={snap("live", idle)} range="1h" />);
    const hint = screen.getByRole("button", { name: "About acquisition" });
    hint.focus();
    await waitFor(() => expect(hint).toHaveAccessibleDescription(/no recent completions/));
  });

  it("flags the eval score stale by age with its last-run age, independent of read reachability", async () => {
    const sixDaysAgo = new Date(Date.now() - 6 * 24 * 3600 * 1000).toISOString();
    const aged: Data = {
      ...fullData,
      evalStale: false,
      evalAgeStale: true,
      eval: { ...required(fullData.eval, "eval"), last_run: sixDaysAgo },
    };
    render(<DomainQualityPanel snapshot={snap("live", aged)} range="1h" />);
    const hint = screen.getByRole("button", { name: "About eval score" });
    hint.focus();
    await waitFor(() => expect(hint).toHaveAccessibleDescription(/ran \d+d ago/));
    expect(hint).toHaveAccessibleDescription(/aged/);
  });

  it("keeps showing last-known values on source_down (never blank)", () => {
    render(<DomainQualityPanel snapshot={snap("source_down", fullData)} range="1h" />);
    expect(screen.getByText("SOURCE DOWN")).toBeInTheDocument();
    expect(screen.getByText(/go-api unreachable/)).toBeInTheDocument();
    expect(screen.getByText("0.87")).toBeInTheDocument();
  });

  it("shows explicit no-data markers when the anchor reads are absent", () => {
    const empty: Data = {
      eval: null,
      evalStale: true,
      evalAgeStale: false,
      acquisition: null,
      acqStale: true,
      acqWindow: null,
      slos: null,
      sloStale: true,
      sloEvaluated: false,
      sloCadence: null,
      sloLiveStale: false,
    };
    const { container } = render(
      <DomainQualityPanel snapshot={snap("source_down", empty)} range="1h" />,
    );
    expect(container.textContent).toContain("—");
    expect(screen.getByText("no SLOs reported")).toBeInTheDocument();
  });
});

describe("on the panel kit", () => {
  beforeEach(() => {
    plots.length = 0;
  });

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  const tokens: TokenProvider = {
    get: async () => "owner-token",
    refresh: async () => "owner-token",
  };

  const fullData: Data = {
    eval: {
      enabled: true,
      paused: false,
      state: "scored",
      score: 0.87,
      baseline: 0.8,
      last_run: new Date().toISOString(),
      queries: [],
    },
    evalStale: false,
    evalAgeStale: false,
    acquisition: {
      in_flight: 1,
      succeeded: 47,
      failed: 3,
      rejected: 0,
      queue_depth: 2,
      queue_capacity: 16,
      ...noQueueFacts,
    },
    acqStale: false,
    acqWindow: { rate: 0.9, completed: 10 },
    slos: [],
    sloStale: false,
    sloEvaluated: true,
    sloCadence: null,
    sloLiveStale: false,
  };

  function snap(state: State, data: Data): Snapshot<Data> {
    return {
      id: "domainquality",
      title: "Domain quality",
      state,
      severity: "ok",
      headline: "",
      updatedAt: new Date().toISOString(),
      data,
    };
  }

  function openDomainQuality(snapshot: Snapshot<Data>) {
    return render(
      <TokensContext.Provider value={tokens}>
        <MemoryRouter initialEntries={["/bucket/domainquality"]}>
          <Routes>
            <Route
              path="/bucket/:id"
              element={<BucketDetail snapshots={{ domainquality: snapshot }} />}
            />
          </Routes>
        </MemoryRouter>
      </TokensContext.Provider>,
    );
  }

  function stubSeries(res: Response) {
    const fetchMock = vi.fn<typeof fetch>().mockResolvedValue(res);
    vi.stubGlobal("fetch", fetchMock);
    return fetchMock;
  }

  describe("DomainQualityPanel kit rebuild", () => {
    it("renders the anchor metrics for normal data", async () => {
      stubSeries(
        new Response(JSON.stringify({ bucket: "domainquality", range: "1h", series: {} }), {
          status: 200,
        }),
      );

      openDomainQuality(snap("live", fullData));

      expect(screen.getByText("0.87")).toBeInTheDocument();
      expect(screen.getByText("90%")).toBeInTheDocument();
      await screen.findByText("no history for this range yet");
    });

    it("charts the eval score and acquisition series from the series endpoint", async () => {
      const fetchMock = stubSeries(
        new Response(
          JSON.stringify({
            bucket: "domainquality",
            range: "1h",
            series: {
              eval_score: [{ at: "2026-09-23T12:00:00Z", v: 0.87 }],
              acquisition_rate: [{ at: "2026-09-23T12:00:00Z", v: 0.9 }],
            },
          }),
          { status: 200 },
        ),
      );

      openDomainQuality(snap("live", fullData));

      const trend = await screen.findByRole("figure");
      expect(trend).not.toHaveTextContent("Disco success rate");
      expect(trend).toHaveTextContent("Eval score");
      expect(trend).toHaveTextContent("Acquisition rate");
      expect(String(fetchMock.mock.calls[0][0])).toMatch(
        /api\/buckets\/domainquality\/series\?range=1h$/,
      );
      await waitFor(() => expect(plots).toHaveLength(1));
      expect(plots[0].data[1]).toEqual([0.87]);
      expect(plots[0].data[2]).toEqual([0.9]);
      expect(plots[0].data).toHaveLength(3);
    });

    it("says the trend is unavailable when the series read fails, and keeps the panel", async () => {
      stubSeries(new Response("series read failed", { status: 503 }));

      openDomainQuality(snap("live", fullData));

      expect(await screen.findByText(/trend history unavailable/)).toBeInTheDocument();
      expect(screen.getByText("SLOs · headline first")).toBeInTheDocument();
    });

    it("shows explicit no-data markers and no crash when every source is empty", async () => {
      stubSeries(
        new Response(JSON.stringify({ bucket: "domainquality", range: "1h", series: {} }), {
          status: 200,
        }),
      );

      const empty: Data = {
        eval: null,
        evalStale: true,
        evalAgeStale: false,
        acquisition: null,
        acqStale: true,
        acqWindow: null,
        slos: null,
        sloStale: true,
        sloEvaluated: false,
        sloCadence: null,
        sloLiveStale: false,
      };
      openDomainQuality(snap("source_down", empty));

      expect(screen.getAllByText("—").length).toBeGreaterThan(0);
      expect(screen.getByText("no SLOs reported")).toBeInTheDocument();
      expect(screen.queryByText("no discography trend yet")).toBeNull();
    });

    it("shows a stale notice per independent source without blanking the panel", async () => {
      stubSeries(
        new Response(JSON.stringify({ bucket: "domainquality", range: "1h", series: {} }), {
          status: 200,
        }),
      );

      const partiallyStale: Data = {
        ...fullData,
        evalStale: true,
        acqStale: false,
      };
      openDomainQuality(snap("stale", partiallyStale));

      expect(
        screen.getByText("a source read is stale — showing last-known values."),
      ).toBeInTheDocument();
      expect(
        screen.getByText("eval read is stale — showing last-known score."),
      ).toBeInTheDocument();
      expect(
        screen.queryByText("acquisition read is stale — showing last-known status."),
      ).toBeNull();
    });

    it("keeps showing last-known values on source_down, never blank", async () => {
      stubSeries(
        new Response(JSON.stringify({ bucket: "domainquality", range: "1h", series: {} }), {
          status: 200,
        }),
      );

      openDomainQuality(snap("source_down", fullData));

      expect(
        screen.getByText("go-api unreachable — showing last-known domain quality."),
      ).toBeInTheDocument();
      expect(await screen.findByText("0.87")).toBeInTheDocument();
    });

    it("shows the eval and acquisition facts as always-visible text, not only in the tooltip", async () => {
      stubSeries(
        new Response(JSON.stringify({ bucket: "domainquality", range: "1h", series: {} }), {
          status: 200,
        }),
      );

      openDomainQuality(snap("live", fullData));

      expect(screen.getByText(/baseline 0\.80/)).toBeInTheDocument();
      expect(screen.getByText(/10 recent/)).toBeInTheDocument();
    });

    it("shows the eval score as visibly stale, with the word 'stale' and a warn tone, when aged", async () => {
      stubSeries(
        new Response(JSON.stringify({ bucket: "domainquality", range: "1h", series: {} }), {
          status: 200,
        }),
      );

      const aged: Data = { ...fullData, evalAgeStale: true };
      openDomainQuality(snap("live", aged));

      const stale = screen.getByText(/· stale/);
      expect(stale.className).toContain("text-warn");
    });

    it("shows the eval meter's paused, disabled, and error facts", async () => {
      stubSeries(
        new Response(JSON.stringify({ bucket: "domainquality", range: "1h", series: {} }), {
          status: 200,
        }),
      );

      const meterTrouble: Data = {
        ...fullData,
        eval: {
          ...required(fullData.eval, "eval"),
          state: "degraded",
          paused: true,
          enabled: false,
          error: "provider timeout",
        },
      };
      const { container } = openDomainQuality(snap("live", meterTrouble));
      await screen.findByText("no history for this range yet");

      expect(container.textContent).toContain("meter degraded");
      expect(container.textContent).toContain("paused");
      expect(container.textContent).toContain("disabled");
      expect(container.textContent).toContain("provider timeout");
    });

    it("shows a stale notice on the trend once a refetch fails after an earlier success", async () => {
      const fetchMock = vi
        .fn<typeof fetch>()
        .mockResolvedValueOnce(
          new Response(JSON.stringify({ bucket: "domainquality", range: "1h", series: {} }), {
            status: 200,
          }),
        )
        .mockResolvedValue(new Response("series read failed", { status: 503 }));
      vi.stubGlobal("fetch", fetchMock);
      vi.useFakeTimers({ shouldAdvanceTime: true });

      openDomainQuality(snap("live", fullData));
      await vi.waitFor(() => expect(fetchMock).toHaveBeenCalledTimes(1));

      await vi.advanceTimersByTimeAsync(30_000);
      await vi.waitFor(() => expect(fetchMock).toHaveBeenCalledTimes(2));
      await vi.waitFor(() => expect(screen.getByText(/trend refresh failed/)).toBeInTheDocument());

      vi.useRealTimers();
    });
  });
});
