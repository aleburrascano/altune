import { describe, expect, it } from 'vitest';
import { parseChunk } from '@features/download/core/frames';
import { acquisitionStartedFrameFactory, resyncFrameFactory } from '@testing/factories';
import { sseText } from '@testing/downloadFakes';
import { fieldsOf, textOf } from '@shared/apiClient';
import { namedCases } from '@features/download/__tests__/sharedCases';

describe('parseChunk: the cases shared with the Swift app', () => {
  it.each(namedCases('frames.json'))('%s', (_name, test) => {
    const parsed = parseChunk(
      textOf(test['buffer'], 'buffer'),
      textOf(test['chunk'], 'chunk'),
      textOf(test['lastEventId'], 'lastEventId'),
    );

    expect(parsed).toEqual(fieldsOf(test['expect'], 'expect'));
  });
});

describe('parseChunk', () => {
  it('reads one frame with its id, event and data', () => {
    const frame = acquisitionStartedFrameFactory.build();

    const parsed = parseChunk('', sseText(frame), '');

    expect(parsed.blocks).toEqual([{ kind: 'frame', frame }]);
    expect(parsed.lastEventId).toBe(frame.id);
    expect(parsed.remainder).toBe('');
  });

  it('holds back a frame cut in the middle until the rest arrives', () => {
    const frame = acquisitionStartedFrameFactory.build();
    const text = sseText(frame);
    const cut = text.indexOf('data:');
    const first = parseChunk('', text.slice(0, cut), '');

    const second = parseChunk(first.remainder, text.slice(cut), first.lastEventId);

    expect(first.blocks).toEqual([]);
    expect(second.blocks).toEqual([{ kind: 'frame', frame }]);
  });

  it('reads several frames in one chunk and keeps the last id', () => {
    const one = acquisitionStartedFrameFactory.build({ id: 'a' });
    const two = acquisitionStartedFrameFactory.build({ id: 'b' });

    const parsed = parseChunk('', sseText(one) + sseText(two), '');

    expect(parsed.blocks.map((block) => block.kind)).toEqual(['frame', 'frame']);
    expect(parsed.lastEventId).toBe('b');
  });

  it('keeps the previous id for a frame that has none', () => {
    const parsed = parseChunk('', sseText(resyncFrameFactory.build()), 'old');

    expect(parsed.blocks).toHaveLength(1);
    expect(parsed.lastEventId).toBe('old');
  });

  it('accepts CRLF line ends and joins several data lines', () => {
    const parsed = parseChunk('', 'event: x\r\ndata: {"a":\r\ndata: 1}\r\n\r\n', '');

    expect(parsed.blocks).toEqual([
      { kind: 'frame', frame: { id: '', event: 'x', data: { a: 1 } } },
    ]);
  });

  it('skips comment and heartbeat blocks that carry no data', () => {
    const parsed = parseChunk('', ': heartbeat\n\nretry: 3000\n\n', '');

    expect(parsed.blocks).toEqual([]);
  });

  it.each(['not json', '[1,2]', '"text"', 'null'])(
    'marks the payload %s as malformed',
    (payload) => {
      const parsed = parseChunk('', `id: 7\nevent: x\ndata: ${payload}\n\n`, '');

      expect(parsed.blocks).toEqual([
        { kind: 'malformed', id: '7', event: 'x', length: payload.length },
      ]);
    },
  );

  it('goes on to the next frame after a malformed one', () => {
    const frame = acquisitionStartedFrameFactory.build();

    const parsed = parseChunk('', `data: {broken\n\n${sseText(frame)}`, '');

    expect(parsed.blocks.map((block) => block.kind)).toEqual(['malformed', 'frame']);
  });
});
