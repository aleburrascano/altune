`timing` owns how deadlines and retry backoff are measured, and the one place that reads the wall clock (`wallNow`, `nowIso`).
