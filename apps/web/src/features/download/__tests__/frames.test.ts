import { namedCases, parseChunk } from '@features/download/__tests__/sharedCases';
import type { ParsedBlock } from '@features/download/core/frames';
import { latestId, NOTHING_HELD, readChunk } from '@features/download/core/frames';
import { fieldsOf, numberOf, textOf } from '@shared/apiClient';
import fc from 'fast-check';
import { describe, expect, it } from 'vitest';

describe('the text of the stream, read into frames: the cases shared with the Swift app', () => {
  const shapes = [['name', 'buffer', 'chunk', 'lastEventId', 'expect']];

  it.each(namedCases('frames.json', { shapes }))('%s', (_name, test) => {
    const parsed = parseChunk(
      textOf(test.buffer, 'buffer'),
      textOf(test.chunk, 'chunk'),
      textOf(test.lastEventId, 'lastEventId'),
    );

    expect(parsed).toEqual(fieldsOf(test.expect, 'expect'));
  });
});

describe('the longest frame that is read: the cases shared with the Swift app', () => {
  const shapes = [['name', 'characters', 'read']];

  it.each(namedCases('frame-length.json', { shapes }))('%s', (_name, test) => {
    const start = 'id: 9\nevent: x\ndata: {"title":"';
    const end = '"}';
    const fill = numberOf(test.characters, 'characters') - start.length - end.length;

    const { blocks } = readChunk(NOTHING_HELD, `${start}${'y'.repeat(fill)}${end}\n\n`);

    expect(blocks.map(({ kind }) => kind)).toEqual([test.read === true ? 'frame' : 'tooLong']);
  });
});

describe('a stream cut into chunks', () => {
  function readAll(chunks: readonly string[]) {
    const blocks: ParsedBlock[] = [];
    let held = NOTHING_HELD;
    for (const chunk of chunks) {
      const read = readChunk(held, chunk);
      blocks.push(...read.blocks);
      held = read.held;
    }
    return { blocks, lastEventId: latestId(blocks, '') };
  }

  function cutAt(text: string, cuts: readonly number[]): string[] {
    const places = cuts.map((cut) => cut % (text.length + 1)).sort((left, right) => left - right);
    return [0, ...places].map((from, index) => text.slice(from, places[index]));
  }

  const LINE_ENDS = ['\n', '\r\n', '\r'];
  const LINES = ['id: 5', 'id: 6', 'event: x', 'data: {"a":', 'data: 1}', 'data: {}', ': hi', ''];
  const streamText = fc
    .array(fc.tuple(fc.constantFrom(...LINES), fc.constantFrom(...LINE_ENDS)))
    .map((lines) => lines.flat().join(''));

  it('keeps the id and the event of a frame whose CRLF is cut in two', () => {
    const { blocks, lastEventId } = readAll(['id: 5\r', '\nevent: x\r\ndata: {}\r\n\r\n']);

    expect(blocks).toEqual([{ kind: 'frame', frame: { id: '5', event: 'x', data: {} } }]);
    expect(lastEventId).toBe('5');
  });

  it('gives the same frames wherever it is cut', () => {
    fc.assert(
      fc.property(streamText, fc.array(fc.nat()), (text, cuts) => {
        expect(readAll(cutAt(text, cuts))).toEqual(readAll([text]));
      }),
    );
  });

  it('never throws, whatever the text is', () => {
    fc.assert(
      fc.property(fc.array(fc.string()), (chunks) => {
        expect(() => readAll([...chunks, '\n\n'])).not.toThrow();
        expect(() => readAll(chunks.map((chunk) => `data: ${chunk}\n\n`))).not.toThrow();
      }),
    );
  });
});
