export function createForwardClock(now: () => number): () => number {
  let latest = now();
  let setBackMs = 0;

  return () => {
    const read = now() + setBackMs;
    if (read < latest) setBackMs += latest - read;
    latest = Math.max(latest, read);
    return latest;
  };
}
