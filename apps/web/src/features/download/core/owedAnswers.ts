import type { LifecycleState, Row } from '@features/download/core/lifecycle';
import { isRunningRow, isUnended, rowOf, rowsOf } from '@features/download/core/lifecycle';

export interface AskedRow {
  readonly trackId: string;
  readonly row: Row;
}

type Asking =
  | 'due'
  | 'sent'
  | 'sentBeforeGap'
  | 'waitsForRound'
  | 'dueWhileDown'
  | 'sentOwingNothing';

type Gap = 'none' | 'taken' | 'waitsForRound';

export interface OwedAnswers {
  readonly isDown: boolean;
  readonly gap: Gap;
  readonly askings: ReadonlyMap<string, Asking>;
}

type TrackMove = 'asked' | 'answered' | 'unsettled';
type Move = TrackMove | 'gap' | 'live' | 'round' | 'ended';

export type OwedEvent =
  | { readonly type: TrackMove; readonly trackId: string }
  | {
      readonly type:
        | 'eventsLost'
        | 'streamDown'
        | 'streamLive'
        | 'roundDue'
        | 'rowsChanged'
        | 'signedOut';
    };

export const EMPTY_OWED: OwedAnswers = {
  isDown: false,
  gap: 'none',
  askings: new Map<string, Asking>(),
};

const NEXT: Readonly<Record<Asking, Readonly<Partial<Record<Move, Asking | 'nothing'>>>>> = {
  due: { ended: 'nothing', asked: 'sent' },
  sent: {
    gap: 'sentBeforeGap',
    ended: 'sentOwingNothing',
    answered: 'nothing',
    unsettled: 'waitsForRound',
  },
  sentBeforeGap: { ended: 'sentOwingNothing', answered: 'due', unsettled: 'waitsForRound' },
  waitsForRound: { gap: 'due', round: 'due', ended: 'nothing' },
  dueWhileDown: { gap: 'due', live: 'nothing', ended: 'nothing', asked: 'sentOwingNothing' },
  sentOwingNothing: { gap: 'sentBeforeGap', answered: 'nothing', unsettled: 'nothing' },
};

function waitsForTurn(asking: Asking): boolean {
  return asking === 'due' || asking === 'dueWhileDown';
}

function moved(
  owed: OwedAnswers,
  move: Move,
  isMoved: (trackId: string) => boolean = () => true,
): OwedAnswers {
  const kept: [string, Asking][] = [];
  const dueAgain: [string, Asking][] = [];
  owed.askings.forEach((asking, trackId) => {
    const next = isMoved(trackId) ? (NEXT[asking][move] ?? asking) : asking;
    if (next === 'nothing') return;
    const list = waitsForTurn(next) && !waitsForTurn(asking) ? dueAgain : kept;
    list.push([trackId, next]);
  });
  return { ...owed, askings: new Map([...kept, ...dueAgain]) };
}

function withNew(owed: OwedAnswers, asking: Asking, trackIds: readonly string[]): OwedAnswers {
  const added = trackIds
    .filter((trackId) => !owed.askings.has(trackId))
    .map((trackId) => [trackId, asking] as const);
  return { ...owed, askings: new Map([...owed.askings, ...added]) };
}

function idsOf(tracks: LifecycleState, isWanted: (row: Row) => boolean): readonly string[] {
  return rowsOf(tracks)
    .filter(([, row]) => isWanted(row))
    .map(([trackId]) => trackId);
}

function isUnendedIn(tracks: LifecycleState, trackId: string): boolean {
  const row = rowOf(tracks, trackId);
  return row !== undefined && isUnended(row);
}

function withGapTaken(owed: OwedAnswers, tracks: LifecycleState): OwedAnswers {
  const again = moved(owed, 'gap', (trackId) => isUnendedIn(tracks, trackId));
  return { ...withNew(again, 'due', idsOf(tracks, isUnended)), gap: 'taken' };
}

function withRoundTaken(owed: OwedAnswers, tracks: LifecycleState): OwedAnswers {
  const again = moved(owed, 'round');
  return owed.gap === 'waitsForRound' ? withGapTaken(again, tracks) : { ...again, gap: 'none' };
}

export function nextOwed(
  before: OwedAnswers,
  event: OwedEvent,
  tracks: LifecycleState,
): OwedAnswers {
  const owed = moved(before, 'ended', (trackId) => !isUnendedIn(tracks, trackId));
  switch (event.type) {
    case 'eventsLost':
      return owed.gap === 'none' ? withGapTaken(owed, tracks) : { ...owed, gap: 'waitsForRound' };
    case 'streamDown':
      return { ...owed, isDown: true };
    case 'streamLive':
      return { ...moved(owed, 'live'), isDown: false };
    case 'roundDue': {
      const again = withRoundTaken(owed, tracks);
      return owed.isDown ? withNew(again, 'dueWhileDown', idsOf(tracks, isRunningRow)) : again;
    }
    case 'asked':
    case 'answered':
    case 'unsettled':
      return moved(owed, event.type, (trackId) => trackId === event.trackId);
    case 'rowsChanged':
      return owed;
    case 'signedOut':
      return EMPTY_OWED;
  }
}

export function nextQuestion(owed: OwedAnswers, tracks: LifecycleState): AskedRow | null {
  for (const [trackId, asking] of owed.askings) {
    const row = rowOf(tracks, trackId);
    if (waitsForTurn(asking) && row !== undefined && isRunningRow(row)) return { trackId, row };
  }
  return null;
}

export function needsRound({ isDown, gap, askings }: OwedAnswers): boolean {
  return isDown || gap !== 'none' || [...askings.values()].includes('waitsForRound');
}

export function isGapTaken(before: OwedAnswers, after: OwedAnswers): boolean {
  return before.gap !== 'taken' && after.gap === 'taken';
}

export function isStillAbout({ trackId, row }: AskedRow, tracks: LifecycleState): boolean {
  return rowOf(tracks, trackId) === row;
}
