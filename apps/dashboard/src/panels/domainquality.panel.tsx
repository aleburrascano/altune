import type { PanelProps, Range } from "../types";
import { useSeries, type SeriesState } from "../hooks/useSeries";
import { MultiTimeSeries, type MultiSeries } from "../charts/MultiTimeSeries";
import { AcquisitionQueue, type AcquisitionQueueFacts } from "./AcquisitionQueue";
import { SloCadence, type SloCadenceFacts } from "./SloCadence";
import {
  DataTable,
  Metric,
  Notice,
  Panel,
  RelativeTime,
  Section,
  StatGrid,
  type CellValue,
  type Column,
} from "../ui";

export interface EvalQuery {
  query: string;
  expect: string;
  passed: boolean;
  position: number;
}

export interface EvalStatus {
  enabled: boolean;
  paused: boolean;
  state: string;
  score?: number | null;
  baseline?: number | null;
  last_run?: string | null;
  error?: string;
  errored?: number;
  queries?: EvalQuery[];
}

export interface AcquisitionStatus extends AcquisitionQueueFacts {
  in_flight: number;
  succeeded: number;
  failed: number;
  rejected: number;
}

export interface AcqWindow {
  rate: number;
  completed: number;
}

export interface SloStatus {
  name: string;
  feature: string;
  tier: string;
  target: number;
  windowDays: number;
  good: number;
  total: number;
  attainment: number | null;
  budgetRemaining: number | null;
  burn1h: number;
  burn24h: number;
  status: string;
  evaluatedAt: string | null;
}

export interface Data {
  eval: EvalStatus | null;
  evalStale: boolean;
  evalAgeStale: boolean;
  acquisition: AcquisitionStatus | null;
  acqStale: boolean;
  acqWindow: AcqWindow | null;
  slos: SloStatus[] | null;
  sloStale: boolean;
  sloEvaluated: boolean;
  sloCadence: SloCadenceFacts | null;
  sloLiveStale: boolean;
}

const TIER_ORDER = ["headline", "diagnostic", "aspirational"];

const STATUS_LABELS: Record<string, string> = {
  ok: "met",
  burning: "burning",
  "pending-events": "pending events",
  "not-evaluating": "not evaluating",
  stale: "stale",
};

interface SloRow {
  name: CellValue;
  feature: CellValue;
  tier: CellValue;
  attainment: CellValue;
  target: CellValue;
  budget: CellValue;
  burn1h: CellValue;
  status: CellValue;
  evaluated: CellValue;
}

const SLO_COLUMNS: Column<SloRow>[] = [
  { key: "name", label: "SLO" },
  { key: "feature", label: "Feature" },
  { key: "tier", label: "Tier" },
  {
    key: "attainment",
    label: "28d attainment",
    align: "right",
    sortable: true,
    render: (v) => pctPrecise(numberOrNull(v)),
  },
  {
    key: "target",
    label: "Target",
    align: "right",
    sortable: true,
    render: (v) => pctPrecise(numberOrNull(v)),
  },
  {
    key: "budget",
    label: "Budget left",
    align: "right",
    sortable: true,
    render: (v) => (typeof v === "number" ? pct(v) : "—"),
  },
  {
    key: "burn1h",
    label: "Burn 1h",
    align: "right",
    sortable: true,
    render: (v) => (typeof v === "number" ? v.toFixed(1) : "—"),
  },
  { key: "status", label: "Status", sortable: true },
  {
    key: "evaluated",
    label: "Evaluated",
    sortable: true,
    render: (v) => (typeof v === "string" ? <RelativeTime at={v} /> : "never"),
  },
];

function numberOrNull(value: CellValue): number | null {
  return typeof value === "number" ? value : null;
}

function tierRank(tier: string): number {
  const rank = TIER_ORDER.indexOf(tier);
  return rank === -1 ? TIER_ORDER.length : rank;
}

function pctPrecise(fraction: number | null): string {
  return fraction === null ? "—" : `${(fraction * 100).toFixed(2)}%`;
}

function sloRows(slos: SloStatus[]): SloRow[] {
  return [...slos]
    .sort((a, b) => tierRank(a.tier) - tierRank(b.tier) || a.name.localeCompare(b.name))
    .map((s) => ({
      name: s.name,
      feature: s.feature,
      tier: s.tier,
      attainment: s.attainment,
      target: s.target,
      budget: s.budgetRemaining,
      burn1h: s.burn1h,
      status: STATUS_LABELS[s.status] ?? s.status,
      evaluated: s.evaluatedAt,
    }));
}

function pct(fraction: number): string {
  return `${Math.round(fraction * 100)}%`;
}

function evalAge(iso: string | undefined | null, now: number = Date.now()): string {
  if (!iso) return "never run";
  const t = Date.parse(iso);
  if (Number.isNaN(t) || t <= 0) return "never run";
  const secs = Math.max(0, Math.round((now - t) / 1000));
  if (secs < 60) return `ran ${secs}s ago`;
  if (secs < 3600) return `ran ${Math.floor(secs / 60)}m ago`;
  if (secs < 86400) return `ran ${Math.floor(secs / 3600)}h ago`;
  return `ran ${Math.floor(secs / 86400)}d ago`;
}

function toneForAcqRate(rate: number): "ok" | "warn" | "critical" {
  if (rate >= 0.9) return "ok";
  if (rate >= 0.7) return "warn";
  return "critical";
}

function DomainQualityTrend({ state, range }: { state: SeriesState; range: Range }) {
  if (state.status === "idle") return null;
  if (state.status === "unavailable") {
    return (
      <Notice kind="lossy">trend history unavailable — chart returns once it can be read.</Notice>
    );
  }
  const series: MultiSeries[] = [
    { name: "Eval score", points: state.series.eval_score ?? [] },
    { name: "Acquisition rate", points: state.series.acquisition_rate ?? [] },
  ];
  return (
    <Section title="Trend">
      {state.refetchFailed && (
        <Notice kind="stale">trend refresh failed — showing the last-known chart.</Notice>
      )}
      <MultiTimeSeries series={series} range={range} kind="line" />
    </Section>
  );
}

export default function DomainQualityPanel({ snapshot, range }: PanelProps<Data>) {
  const data = snapshot.data;
  const evalMeter = data.eval;
  const acq = data.acquisition;
  const series = useSeries(snapshot.id, range);

  const scored = evalMeter != null && evalMeter.score != null;
  const baseline = evalMeter?.baseline ?? null;
  const scoreDelta = scored && baseline != null ? (evalMeter?.score ?? 0) - baseline : null;

  const acqWindow = data.acqWindow;
  const acqRate = acqWindow?.rate ?? null;

  const evalFreshness = `${evalAge(evalMeter?.last_run)}${
    baseline != null ? ` · baseline ${baseline.toFixed(2)}` : ""
  }${scoreDelta != null ? ` · ${scoreDelta >= 0 ? "+" : ""}${scoreDelta.toFixed(2)}` : ""}`;
  const evalHint = `${evalFreshness}${data.evalAgeStale ? " · aged" : ""}`;
  const acqHint =
    acq == null
      ? "no data"
      : acqWindow != null
        ? `${acqWindow.completed} recent · q ${acq.queue_depth}/${acq.queue_capacity}`
        : `no recent completions · q ${acq.queue_depth}/${acq.queue_capacity}`;

  const evalMeterLine = evalMeter?.state ? (
    <span className="block">
      meter {evalMeter.state}
      {evalMeter.paused && <span className="text-warn"> · paused</span>}
      {!evalMeter.enabled && <span className="text-fg-faint"> · disabled</span>}
      {evalMeter.error && <span className="text-critical"> · {evalMeter.error}</span>}
      {(evalMeter.errored ?? 0) > 0 && (
        <span className="text-warn"> · {evalMeter.errored} errored</span>
      )}
    </span>
  ) : null;

  const evalDetail = (
    <span className="flex min-w-0 flex-col gap-0.5">
      <span className={data.evalAgeStale ? "text-warn" : undefined}>
        {evalFreshness}
        {data.evalAgeStale ? " · stale" : ""}
      </span>
      {evalMeterLine}
    </span>
  );

  return (
    <Panel title={snapshot.title} snapshot={snapshot}>
      {snapshot.state === "source_down" && (
        <Notice kind="down">go-api unreachable — showing last-known domain quality.</Notice>
      )}
      {snapshot.state === "stale" && (
        <Notice kind="stale">a source read is stale — showing last-known values.</Notice>
      )}

      <StatGrid>
        <Metric
          label="eval score"
          value={scored ? (evalMeter?.score ?? 0).toFixed(2) : "—"}
          hint={evalHint}
          detail={evalDetail}
          tone={data.evalAgeStale ? "warn" : undefined}
        />
        <Metric
          label="acquisition"
          value={acqRate != null ? pct(acqRate) : "—"}
          tone={acqRate != null ? toneForAcqRate(acqRate) : undefined}
          hint={acqHint}
          detail={acqHint}
        />
      </StatGrid>

      {data.evalStale && (
        <Notice kind="stale">eval read is stale — showing last-known score.</Notice>
      )}
      {data.acqStale && (
        <Notice kind="stale">acquisition read is stale — showing last-known status.</Notice>
      )}

      <DomainQualityTrend state={series} range={range} />

      {acq != null && <AcquisitionQueue acquisition={acq} />}

      {data.sloCadence != null && (
        <SloCadence cadence={data.sloCadence} liveStale={data.sloLiveStale} />
      )}

      <Section title="SLOs · headline first">
        {data.sloStale && (
          <Notice kind="stale">SLO read is stale — showing the last-known statuses.</Notice>
        )}
        {!data.sloEvaluated && (data.slos ?? []).length > 0 && (
          <Notice kind="stale">go-api is not evaluating SLOs — the statuses below are not live.</Notice>
        )}
        <DataTable columns={SLO_COLUMNS} rows={sloRows(data.slos ?? [])} empty="no SLOs reported" />
      </Section>
    </Panel>
  );
}
