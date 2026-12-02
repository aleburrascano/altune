export type ReportedFailures = WeakSet<Error>;

export function createReportedFailures(): ReportedFailures {
  return new WeakSet();
}
