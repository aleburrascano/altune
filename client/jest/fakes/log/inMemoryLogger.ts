export type LoggedLine = [message: string, ...details: unknown[]];

export interface RecordedLogs {
  readonly warnings: LoggedLine[];
  readonly errors: LoggedLine[];
  text(): string;
}

function revealError(_key: string, value: unknown): unknown {
  return value instanceof Error ? `${value.name}: ${value.message} ${value.stack ?? ''}` : value;
}

const realConsole = { warn: console.warn, error: console.error };

export function restoreConsole(): void {
  console.warn = realConsole.warn;
  console.error = realConsole.error;
}

export function recordLogs(): RecordedLogs {
  const warnings: LoggedLine[] = [];
  const errors: LoggedLine[] = [];
  console.warn = (message: string, ...details: unknown[]) => {
    warnings.push([message, ...details]);
  };
  console.error = (message: string, ...details: unknown[]) => {
    errors.push([message, ...details]);
  };
  return { warnings, errors, text: () => JSON.stringify([...warnings, ...errors], revealError) };
}

export function captureWarnings(): jest.Mock {
  const warn = jest.fn();
  console.warn = warn;
  console.error = jest.fn();
  return warn;
}
