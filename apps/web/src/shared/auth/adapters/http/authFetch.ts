import type { AuthFetch } from '@shared/auth/ports/authFetch';
import { startDeadline } from '@shared/timing';
import type { Deadline } from '@shared/timing';

const AUTH_FETCH_TIMEOUT_MS = 10_000;

function releaseWhenBodyDrains(response: Response, release: () => void): void {
  if (response.body === null) {
    release();
    return;
  }
  response.clone().arrayBuffer().then(release, release);
}

function releaseOnSettle(deadline: Deadline, response: Promise<Response>): Promise<Response> {
  function failed(error: unknown): never {
    deadline.release();
    throw error;
  }
  return response.then((answered) => {
    releaseWhenBodyDrains(answered, deadline.release);
    return answered;
  }, failed);
}

export function fetchWithinAuthDeadline(send: AuthFetch): AuthFetch {
  return (input, init) => {
    const deadline = startDeadline(init?.signal ?? undefined, AUTH_FETCH_TIMEOUT_MS);
    return releaseOnSettle(deadline, send(input, { ...init, signal: deadline.signal }));
  };
}
