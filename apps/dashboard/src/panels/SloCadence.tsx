import { Metric, Notice, Section, StatGrid, formatAge, formatSpan } from "../ui";

export interface SloCadenceFacts {
  lastLive: string | null;
  lastRollup: string | null;
  lowered: boolean;
  intervalSeconds: number;
  slowestQuery: string;
  slowestQueryMs: number;
}

function instantAge(iso: string | null, now: number): string {
  const at = iso === null ? Number.NaN : Date.parse(iso);
  return Number.isNaN(at) ? "never" : formatAge(at, now);
}

export function SloCadence({
  cadence,
  liveStale,
  now = Date.now(),
}: {
  cadence: SloCadenceFacts;
  liveStale: boolean;
  now?: number;
}) {
  const interval = formatSpan(cadence.intervalSeconds * 1000);
  const liveAge = instantAge(cadence.lastLive, now);
  return (
    <Section title="SLO evaluation">
      {cadence.lowered && (
        <Notice kind="stale">
          go-api lowered the live SLO cadence to every {interval} — statuses refresh less often.
        </Notice>
      )}
      {liveStale && (
        <Notice kind="stale">
          live SLO evaluation last ran {liveAge} — it is overdue (expected every {interval}).
        </Notice>
      )}
      <StatGrid>
        <Metric label="last live eval" value={liveAge} tone={liveStale ? "warn" : undefined} />
        <Metric label="last rollup" value={instantAge(cadence.lastRollup, now)} />
        <Metric
          label="live interval"
          value={interval}
          tone={cadence.lowered ? "warn" : undefined}
          detail={cadence.lowered ? "lowered" : undefined}
        />
        <Metric
          label="slowest live query"
          value={cadence.slowestQuery ? formatSpan(cadence.slowestQueryMs) : "—"}
          detail={cadence.slowestQuery || undefined}
        />
      </StatGrid>
    </Section>
  );
}
