import {
  DataTable,
  Metric,
  RelativeTime,
  Section,
  StatGrid,
  formatSpan,
  type CellValue,
  type Column,
} from "../ui";

export interface AcquisitionJob {
  track_id: string;
  title?: string;
  artist?: string;
  album?: string;
  source?: string;
  source_url?: string;
  provenance?: string;
  reason?: string;
  stage?: string;
  state: string;
  scheduled_at: string;
  elapsed_ms: number;
}

export interface AcquisitionTools {
  yt_dlp: boolean;
  ffmpeg: boolean;
  ffprobe: boolean;
  fpcalc: boolean;
}

export interface AcquisitionQueueFacts {
  queue_depth: number;
  queue_capacity: number;
  queue_depth_known: boolean;
  oldest_pending_age_ms: number;
  jobs: AcquisitionJob[] | null;
  recent: AcquisitionJob[] | null;
  verification: AcquisitionTools;
}

interface JobRow {
  track: CellValue;
  album: CellValue;
  source: CellValue;
  provenance: CellValue;
  state: CellValue;
  scheduled: CellValue;
  elapsed: CellValue;
}

const JOB_COLUMNS: Column<JobRow>[] = [
  { key: "track", label: "Track" },
  { key: "album", label: "Album" },
  {
    key: "source",
    label: "Source",
    render: (v) => <span className="block max-w-64 break-all">{v ?? "—"}</span>,
  },
  { key: "provenance", label: "Provenance" },
  { key: "state", label: "State" },
  {
    key: "scheduled",
    label: "Scheduled",
    sortable: true,
    render: (v) => (typeof v === "string" ? <RelativeTime at={v} /> : "—"),
  },
  {
    key: "elapsed",
    label: "Elapsed",
    align: "right",
    sortable: true,
    render: (v) => (typeof v === "number" ? formatSpan(v) : "—"),
  },
];

const TOOL_LABELS: [keyof AcquisitionTools, string][] = [
  ["yt_dlp", "yt-dlp"],
  ["ffmpeg", "ffmpeg"],
  ["ffprobe", "ffprobe"],
  ["fpcalc", "fpcalc"],
];

function trackLabel(job: AcquisitionJob): string {
  const name = job.title || job.track_id;
  return job.artist ? `${name} — ${job.artist}` : name;
}

function jobRows(jobs: AcquisitionJob[]): JobRow[] {
  return jobs.map((job) => ({
    track: trackLabel(job),
    album: job.album,
    source: job.source_url || job.source,
    provenance: job.provenance,
    state: [job.state, job.stage, job.reason].filter(Boolean).join(" · "),
    scheduled: job.scheduled_at,
    elapsed: job.elapsed_ms,
  }));
}

export function AcquisitionQueue({ acquisition }: { acquisition: AcquisitionQueueFacts }) {
  const known = acquisition.queue_depth_known;
  const oldest = acquisition.oldest_pending_age_ms;
  return (
    <>
      <Section title="Acquisition queue">
        <StatGrid>
          <Metric
            label="queue depth"
            value={known ? `${acquisition.queue_depth}/${acquisition.queue_capacity}` : "unknown"}
            tone={known ? undefined : "faint"}
            detail={known ? undefined : "go-api could not read the queue depth"}
          />
          <Metric
            label="oldest pending"
            value={oldest > 0 ? formatSpan(oldest) : "none"}
            tone={oldest > 0 ? undefined : "faint"}
          />
        </StatGrid>
        <DataTable
          columns={JOB_COLUMNS}
          rows={jobRows(acquisition.jobs ?? [])}
          empty="no acquisitions in flight or queued"
        />
      </Section>

      <Section title="Recent acquisitions">
        <DataTable
          columns={JOB_COLUMNS}
          rows={jobRows(acquisition.recent ?? [])}
          empty="no recent acquisitions"
        />
      </Section>

      <Section title="Acquisition tools">
        <StatGrid>
          {TOOL_LABELS.map(([key, label]) => (
            <Metric
              key={key}
              label={label}
              value={acquisition.verification[key] ? "present" : "missing"}
              tone={acquisition.verification[key] ? "ok" : "critical"}
            />
          ))}
        </StatGrid>
      </Section>
    </>
  );
}
