export type LogLevel = 'warn' | 'error';

export interface LogEntry {
  readonly level: LogLevel;
  readonly tag: string | undefined;
  readonly message: string;
  readonly details: readonly unknown[];
}

export interface Logger {
  warn(message: string, ...details: readonly unknown[]): void;
  error(message: string, ...details: readonly unknown[]): void;
}

type ConsoleSink = Pick<Console, 'warn' | 'error'>;

const TAG_PREFIX_PATTERN = /^\[([^\]]+)\]\s*(.*)$/s;

export function entryOf(level: LogLevel, message: string, details: readonly unknown[]): LogEntry {
  const match = TAG_PREFIX_PATTERN.exec(message);
  return { level, tag: match?.[1], message: match?.[2] ?? message, details };
}

function renderedMessage({ tag, message }: LogEntry): string {
  return tag === undefined ? message : `[${tag}] ${message}`;
}

export function consoleLogger(sink: ConsoleSink = console): Logger {
  return {
    warn: (message, ...details) => {
      const entry = entryOf('warn', message, details);
      sink.warn(renderedMessage(entry), ...entry.details);
    },
    error: (message, ...details) => {
      const entry = entryOf('error', message, details);
      sink.error(renderedMessage(entry), ...entry.details);
    },
  };
}

export function warn(message: string, ...details: readonly unknown[]): void {
  consoleLogger().warn(message, ...details);
}

export function error(message: string, ...details: readonly unknown[]): void {
  consoleLogger().error(message, ...details);
}
