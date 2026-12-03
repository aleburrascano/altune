import type { Telemetry } from '@shared/telemetry/shell/telemetry';

let installed: Telemetry | undefined;

function current(): Telemetry {
  if (installed === undefined) {
    throw new Error('telemetry has no instance: the app installs one at startup');
  }
  return installed;
}

export function installTelemetry(next: Telemetry): void {
  installed?.dispose();
  installed = next;
}

export async function stopTelemetry(): Promise<void> {
  await installed?.stop();
}

export function recordEvent(...args: Parameters<Telemetry['recordEvent']>) {
  return current().recordEvent(...args);
}

export function getSessionId(): string {
  return current().getSessionId();
}

export function enqueueCritical(...args: Parameters<Telemetry['enqueueCritical']>) {
  return current().enqueueCritical(...args);
}

export function flushOutbox(): Promise<void> {
  return current().flushOutbox();
}

export function reportClientError(...args: Parameters<Telemetry['reportClientError']>): void {
  current().reportClientError(...args);
}

export function installGlobalErrorReporting(
  ...args: Parameters<Telemetry['installGlobalErrorReporting']>
): void {
  current().installGlobalErrorReporting(...args);
}

export function recordUserAction(...args: Parameters<Telemetry['recordUserAction']>): void {
  current().recordUserAction(...args);
}

export function recordFailureShown(...args: Parameters<Telemetry['recordFailureShown']>): void {
  current().recordFailureShown(...args);
}

export function followSignedInUser(): () => void {
  return current().followSignedInUser();
}
