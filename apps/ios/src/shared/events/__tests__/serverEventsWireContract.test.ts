import { SERVER_EVENT_TYPES, isServerEvent, isServerEventType, parseChunk } from '@shared/events';

describe('server events against the stream schema in the generated wire types', () => {
  it('knows the resync frame and every event type, each once', () => {
    expect(SERVER_EVENT_TYPES).toContain('resync');
    expect(new Set(SERVER_EVENT_TYPES).size).toBe(SERVER_EVENT_TYPES.length);
  });

  it.each(SERVER_EVENT_TYPES)('%s: the real SSE parser reads a frame of that type', (type) => {
    const data = { sample: type };
    const frame = `id: 7\nevent: ${type}\ndata: ${JSON.stringify(data)}\n\n`;

    const { blocks } = parseChunk('', frame, '');

    expect(blocks).toHaveLength(1);
    const block = blocks[0];
    if (block === undefined || !isServerEvent(block))
      throw new Error(`${type} did not parse as a server event`);
    expect(block.type).toBe(type);
    expect(isServerEventType(block.type)).toBe(true);
    expect(block.data).toEqual(data);
  });
});
