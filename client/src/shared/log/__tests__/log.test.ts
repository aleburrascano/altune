import { consoleLogger, entryOf, error, warn } from '@shared/log';
import { recordLogs } from '@testing/fakes/log/inMemoryLogger';
import type { LoggedLine } from '@testing/fakes/log/inMemoryLogger';

function sinkRecording(lines: LoggedLine[]): Pick<Console, 'warn' | 'error'> {
  return {
    error: (message: string, ...details: unknown[]) => {
      lines.push([message, ...details]);
    },
    warn: (message: string, ...details: unknown[]) => {
      lines.push([message, ...details]);
    },
  };
}

describe('warn', () => {
  it('hands the message and every detail, unchanged, to the logger the app set', () => {
    const logs = recordLogs();
    const cause = new Error('boom');

    warn('[area] something failed', { status: 503 }, cause);

    expect(logs.warnings).toEqual([['[area] something failed', { status: 503 }, cause]]);
  });

  it('passes no detail the caller did not give', () => {
    const logs = recordLogs();

    warn('[area] bare message');

    expect(logs.warnings).toEqual([['[area] bare message']]);
  });

  it('writes to the sink a console logger was given', () => {
    const lines: LoggedLine[] = [];

    consoleLogger(sinkRecording(lines)).warn('[area] to the sink');

    expect(lines).toEqual([['[area] to the sink']]);
  });
});

describe('recordLogs', () => {
  it('spells out an error in its text, so a test can prove a secret never reached the log', () => {
    const logs = recordLogs();

    warn('[area] request failed', { status: 500 }, new TypeError('token abc123 rejected'));

    expect(logs.text()).toContain('TypeError: token abc123 rejected');
    expect(logs.text()).toContain('"status":500');
  });

  it('records nothing before anything warns', () => {
    expect(recordLogs().text()).toBe('[]');
  });
});

describe('error', () => {
  it('reaches the logger as an error, apart from warnings', () => {
    const logs = recordLogs();

    error('[area] render failed', 'stack');

    expect(logs.errors).toEqual([['[area] render failed', 'stack']]);
    expect(logs.warnings).toEqual([]);
  });

  it('goes to the console error sink by default', () => {
    const logs = recordLogs();

    error('[area] render failed');

    expect(logs.errors).toEqual([['[area] render failed']]);
  });
});

describe('entryOf', () => {
  it('splits a leading [tag] from the message', () => {
    expect(entryOf('warn', '[api] request failed', [1])).toEqual({
      level: 'warn',
      tag: 'api',
      message: 'request failed',
      details: [1],
    });
  });

  it('leaves an untagged message whole', () => {
    expect(entryOf('error', 'plain', [])).toEqual({
      level: 'error',
      tag: undefined,
      message: 'plain',
      details: [],
    });
  });
});
