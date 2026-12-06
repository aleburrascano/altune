import { asPlaylistId } from '@shared/catalog';
import { type QueueSource } from '@features/playback/core/queueTypes';

import {
  buildUpNextItems,
  queueMenuOptions,
  queueSourceLabel,
  type QueueMenuContext,
} from '@features/playback/core/upNextQueue';
import { libraryTrack } from '@features/playback/__tests__/fixtures';

const THIRD_INDEX = 2;
const MISSING_TRACK_INDEX = 9;
const CURRENT_INDEX = 2;
const QUEUE_LENGTH = 8;
const SHORT_QUEUE_LENGTH = 4;
const MIDDLE_ITEM = 5;
const FIRST_UP_NEXT_ITEM = 3;
const LAST_ITEM = 7;
const ONE_ABOVE_MIDDLE_ITEM = 4;
const ONE_BELOW_MIDDLE_ITEM = 6;
const MOVE_TO_TOP_CALL = 1;
const MOVE_UP_CALL = 2;
const MOVE_DOWN_CALL = 3;
const REMOVE_OPTION_INDEX = 3;

describe('queueSourceLabel', () => {
  it.each<[string, QueueSource | null, string]>([
    ['null', null, 'Queue'],
    ['library', { kind: 'library' }, 'Playing from Library'],
    ['search', { kind: 'search', query: 'q' }, 'Playing from search'],
    [
      'playlist',
      { kind: 'playlist', playlistId: asPlaylistId('pl-1'), name: 'Road' },
      'Playing from Road',
    ],
  ])('labels %s source', (_name, source, label) => {
    expect(queueSourceLabel(source)).toBe(label);
  });
});

describe('buildUpNextItems', () => {
  const tracks = [
    libraryTrack({ title: 'A', durationSeconds: 60 }),
    libraryTrack({ title: 'B' }),
    libraryTrack({ title: 'C' }),
  ];

  it('returns nothing for an empty queue', () => {
    expect(buildUpNextItems([], [], -1)).toEqual([]);
  });

  it('returns nothing when the current track is last', () => {
    expect(buildUpNextItems(tracks, [0, 1, THIRD_INDEX], THIRD_INDEX)).toEqual([]);
  });

  it('follows the shuffled play order after the current index', () => {
    const items = buildUpNextItems(tracks, [THIRD_INDEX, 0, 1], 0);
    expect(items.map((i) => [i.title, i.trackIndex, i.queueIndex])).toEqual([
      ['A', 0, 1],
      ['B', 1, THIRD_INDEX],
    ]);
  });

  it('carries duration and skips play-order entries with no track', () => {
    const items = buildUpNextItems(tracks, [1, 0, MISSING_TRACK_INDEX], 0);
    expect(items).toHaveLength(1);
    expect(items[0]).toMatchObject({ title: 'A', durationSeconds: 60, queueIndex: 1 });
  });
});

function makeCtx(over: Partial<QueueMenuContext> = {}): QueueMenuContext {
  return {
    currentIndex: CURRENT_INDEX,
    queueLength: QUEUE_LENGTH,
    moveQueueItem: jest.fn(),
    removeFromQueue: jest.fn(),
    ...over,
  };
}

function labels(queueIndex: number, ctx: QueueMenuContext): string[] {
  return queueMenuOptions(queueIndex, ctx).map((o) => o.label);
}

function press(queueIndex: number, ctx: QueueMenuContext, label: string): void {
  const opt = queueMenuOptions(queueIndex, ctx).find((o) => o.label === label);
  if (!opt) throw new Error(`missing option ${label}`);
  opt.onPress();
}

describe('queueMenuOptions', () => {
  it('offers every move for a middle item, remove last and danger-toned', () => {
    const ctx = makeCtx();
    const opts = queueMenuOptions(MIDDLE_ITEM, ctx);
    expect(opts.map((o) => o.label)).toEqual([
      'Move to Top',
      'Move Up',
      'Move Down',
      'Remove from Queue',
    ]);
    expect(opts[REMOVE_OPTION_INDEX]?.tone).toBe('danger');
  });

  it('hides Move to Top and Move Up for the first up-next item', () => {
    expect(labels(FIRST_UP_NEXT_ITEM, makeCtx())).toEqual(['Move Down', 'Remove from Queue']);
  });

  it('hides Move Down for the last item in the queue', () => {
    expect(labels(LAST_ITEM, makeCtx())).toEqual(['Move to Top', 'Move Up', 'Remove from Queue']);
  });

  it('offers only Remove when the item is both first and last', () => {
    expect(labels(FIRST_UP_NEXT_ITEM, makeCtx({ queueLength: SHORT_QUEUE_LENGTH }))).toEqual([
      'Remove from Queue',
    ]);
  });

  it('wires each option to the right queue command', () => {
    const ctx = makeCtx();
    press(MIDDLE_ITEM, ctx, 'Move to Top');
    press(MIDDLE_ITEM, ctx, 'Move Up');
    press(MIDDLE_ITEM, ctx, 'Move Down');
    press(MIDDLE_ITEM, ctx, 'Remove from Queue');
    expect(ctx.moveQueueItem).toHaveBeenNthCalledWith(
      MOVE_TO_TOP_CALL,
      MIDDLE_ITEM,
      FIRST_UP_NEXT_ITEM,
    );
    expect(ctx.moveQueueItem).toHaveBeenNthCalledWith(
      MOVE_UP_CALL,
      MIDDLE_ITEM,
      ONE_ABOVE_MIDDLE_ITEM,
    );
    expect(ctx.moveQueueItem).toHaveBeenNthCalledWith(
      MOVE_DOWN_CALL,
      MIDDLE_ITEM,
      ONE_BELOW_MIDDLE_ITEM,
    );
    expect(ctx.removeFromQueue).toHaveBeenCalledWith(MIDDLE_ITEM);
  });
});
