import { isServerEvent, parseChunk } from '@shared/events';
import { instanceOrFail, presentOrFail } from '@testing/typedDoubles';
import type { ParsedBlock } from '@shared/events';

describe('parseChunk', () => {
  it('returns nothing for empty input', () => {
    expect(parseChunk('', '', '')).toEqual({ blocks: [], remainder: '', lastEventId: '' });
  });

  it('parses one complete event and advances lastEventId', () => {
    const parsed = parseChunk('', 'id: 7\nevent: resync\ndata: {"a":1}\n\n', '');
    expect(parsed.blocks).toEqual([{ id: '7', type: 'resync', data: { a: 1 } }]);
    expect(parsed.remainder).toBe('');
    expect(parsed.lastEventId).toBe('7');
  });

  it('defaults the type to message', () => {
    const parsed = parseChunk('', 'data: {"a":1}\n\n', '');
    expect(parsed.blocks).toEqual([{ id: '', type: 'message', data: { a: 1 } }]);
  });

  it('yields no block for a comment line', () => {
    const parsed = parseChunk('', ': keepalive\n\n', '');
    expect(parsed.blocks).toEqual([]);
  });

  it('yields no block when id and event have no data', () => {
    const parsed = parseChunk('', 'id: 3\nevent: resync\n\n', '2');
    expect(parsed.blocks).toEqual([]);
    expect(parsed.lastEventId).toBe('2');
  });

  it('reports malformed JSON without advancing lastEventId', () => {
    const parsed = parseChunk('', 'id: 9\nevent: resync\ndata: {not json}\n\n', '4');
    expect(parsed.blocks).toHaveLength(1);
    const block: ParsedBlock = presentOrFail(parsed.blocks[0]);
    expect(block).toBeInstanceOf(Error);
    expect(block).toMatchObject({
      name: 'MalformedSSEEventError',
      eventId: '9',
      eventType: 'resync',
      payloadLength: '{not json}'.length,
    });
    expect(isServerEvent(block)).toBe(false);
    expect(parsed.lastEventId).toBe('4');
  });

  it.each([['null'], ['[1]'], ['42'], ['"x"']])(
    'reports a non-object payload %s without advancing lastEventId',
    (payload) => {
      const parsed = parseChunk('', `id: 9\nevent: resync\ndata: ${payload}\n\n`, '4');
      expect(parsed.blocks).toHaveLength(1);
      const block: ParsedBlock = presentOrFail(parsed.blocks[0]);
      expect(block).toMatchObject({
        name: 'MalformedSSEEventError',
        eventId: '9',
        eventType: 'resync',
        payloadLength: payload.length,
      });
      expect(isServerEvent(block)).toBe(false);
      expect(parsed.lastEventId).toBe('4');
    },
  );

  it('completes an event split across two calls', () => {
    const first = parseChunk('', 'data: {"a"', '');
    expect(first.blocks).toEqual([]);
    expect(first.remainder).toBe('data: {"a"');
    const second = parseChunk(first.remainder, ':1}\n\n', first.lastEventId);
    expect(second.blocks).toEqual([{ id: '', type: 'message', data: { a: 1 } }]);
    expect(second.remainder).toBe('');
  });

  it.each([
    ['CRLF', '\r\n\r\n'],
    ['bare CR', '\r\r'],
    ['LF', '\n\n'],
  ])('splits blocks on %s separators', (_name, sep) => {
    const parsed = parseChunk('', `data: {"a":1}${sep}data: {"a":2}${sep}`, '');
    expect(parsed.blocks).toEqual([
      { id: '', type: 'message', data: { a: 1 } },
      { id: '', type: 'message', data: { a: 2 } },
    ]);
  });

  it('joins multiple data lines with a newline before parsing', () => {
    const parsed = parseChunk('', 'data: {"a":\ndata: 1}\n\n', '');
    expect(parsed.blocks).toEqual([{ id: '', type: 'message', data: { a: 1 } }]);
  });

  it('names the malformed event by type, id and length', () => {
    const [block] = parseChunk('', 'id: 9\nevent: resync\ndata: nope\n\n', '').blocks;
    expect(instanceOrFail(block, Error).message).toBe(
      'malformed SSE event payload (type=resync, id=9, length=4)',
    );
  });

  it('names an id-less malformed event <none>, counting the newline between data lines', () => {
    const [block] = parseChunk('', 'data: no\ndata: pe\n\n', '').blocks;
    expect(instanceOrFail(block, Error).message).toBe(
      'malformed SSE event payload (type=message, id=<none>, length=5)',
    );
  });

  it('ignores a line with no colon', () => {
    const parsed = parseChunk('', 'data\nid: 2\ndata: {"a":1}\n\n', '');
    expect(parsed.blocks).toEqual([{ id: '2', type: 'message', data: { a: 1 } }]);
  });

  it('ignores a comment that looks like a field', () => {
    const parsed = parseChunk('', ':data: {"b":2}\ndata: {"a":1}\n\n', '');
    expect(parsed.blocks).toEqual([{ id: '', type: 'message', data: { a: 1 } }]);
  });

  it('keeps the earlier lastEventId when a later event has an empty id', () => {
    const parsed = parseChunk('', 'data: {"a":1}\n\n', '5');
    expect(parsed.lastEventId).toBe('5');
  });
});
