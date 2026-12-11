import { consoleLogger, entryOf } from '@shared/log';
import { describe, expect, it } from 'vitest';

interface RecordedCall {
  level: 'warn' | 'error';
  args: readonly unknown[];
}

interface RecordingSink {
  calls: RecordedCall[];
  sink: Pick<Console, 'warn' | 'error'>;
}

function recordingSink(): RecordingSink {
  const calls: RecordedCall[] = [];
  return {
    calls,
    sink: {
      warn: (...args: unknown[]) => calls.push({ level: 'warn', args }),
      error: (...args: unknown[]) => calls.push({ level: 'error', args }),
    },
  };
}

describe('entryOf', () => {
  it('splits a leading [tag] from the message', () => {
    expect(entryOf('warn', '[auth] the renewal failed', [])).toEqual({
      level: 'warn',
      tag: 'auth',
      message: 'the renewal failed',
      details: [],
    });
  });

  it('keeps an untagged message whole', () => {
    expect(entryOf('error', 'plain', [1]).tag).toBeUndefined();
    expect(entryOf('error', 'plain', [1]).message).toBe('plain');
  });
});

describe('consoleLogger', () => {
  it('writes a warning to the sink with its tag and details', () => {
    const { calls, sink } = recordingSink();
    const cause = new Error('boom');

    consoleLogger(sink).warn('[auth] the renewal failed', cause);

    expect(calls).toEqual([{ level: 'warn', args: ['[auth] the renewal failed', cause] }]);
  });

  it('writes an error to the error channel', () => {
    const { calls, sink } = recordingSink();

    consoleLogger(sink).error('lost');

    expect(calls).toEqual([{ level: 'error', args: ['lost'] }]);
  });
});
