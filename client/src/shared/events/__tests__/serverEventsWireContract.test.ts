import type { WireComponents } from '@shared/apiClient';
import { SERVER_EVENT_TYPES, isServerEvent, isServerEventType, parseChunk } from '@shared/events';

type Frame = WireComponents['schemas']['StreamFrame'];
const PUBLISHED: Record<Frame['event'], true> = {
  resync: true,
  track_added_to_library: true,
  track_deleted: true,
  track_acquisition_started: true,
  track_acquisition_progress: true,
  track_acquisition_completed: true,
  track_acquisition_failed: true,
  track_replace_failed: true,
  track_added_to_playlist: true,
  tracks_added_to_playlist: true,
  track_removed_from_playlist: true,
  tracks_removed_from_playlist: true,
  playlist_created: true,
  playlist_deleted: true,
  playlist_renamed: true,
  playlist_reordered: true,
};

const DELETED: WireComponents['schemas']['TrackDeletedFrame'] = {
  id: '7',
  event: 'track_deleted',
  data: { track_id: '11111111-1111-4111-8111-111111111111' },
};

describe('server events against the stream schema in the generated wire types', () => {
  it('knows exactly the event types go-api publishes', () => {
    expect([...SERVER_EVENT_TYPES].sort()).toEqual(Object.keys(PUBLISHED).sort());
  });

  it('the real SSE parser reads a frame shaped as the schema says', () => {
    const frame = `id: ${DELETED.id}\nevent: ${DELETED.event}\ndata: ${JSON.stringify(DELETED.data)}\n\n`;

    const { blocks } = parseChunk('', frame, '');

    expect(blocks).toHaveLength(1);
    const block = blocks[0];
    if (block === undefined || !isServerEvent(block))
      throw new Error('track_deleted did not parse as a server event');
    expect(block.type).toBe(DELETED.event);
    expect(isServerEventType(block.type)).toBe(true);
    expect(block.data).toEqual(DELETED.data);
  });
});
