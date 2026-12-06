export interface Deadline {
  signal: AbortSignal;
  release: () => void;
}

function relayAbort(controller: AbortController, external: AbortSignal | undefined): () => void {
  function relay(): void {
    controller.abort();
  }
  if (external?.aborted === true) relay();
  else external?.addEventListener('abort', relay);
  return relay;
}

export function startDeadline(external: AbortSignal | undefined, ms: number): Deadline {
  const controller = new AbortController();
  const timer = setTimeout(() => {
    controller.abort();
  }, ms);
  const relay = relayAbort(controller, external);
  return {
    signal: controller.signal,
    release: () => {
      clearTimeout(timer);
      external?.removeEventListener('abort', relay);
    },
  };
}
