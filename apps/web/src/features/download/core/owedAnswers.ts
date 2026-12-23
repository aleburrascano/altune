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

export interface OwedAnswers {
  readonly isDown: boolean;
  readonly askings: ReadonlyMap<string, Asking>;
}

type TrackMove = 'asked' | 'answered' | 'errored';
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

export const EMPTY_OWED: OwedAnswers = { isDown: false, askings: new Map<string, Asking>() };

const NEXT: Readonly<Record<Asking, Readonly<Partial<Record<Move, Asking | 'nothing'>>>>> = {
  due: { ended: 'nothing', asked: 'sent' },
  sent: {
    gap: 'sentBeforeGap',
    ended: 'sentOwingNothing',
    answered: 'nothing',
    errored: 'waitsForRound',
  },
  sentBeforeGap: { ended: 'sentOwingNothing', answered: 'due', errored: 'waitsForRound' },
  waitsForRound: { gap: 'due', round: 'due', ended: 'nothing' },
  dueWhileDown: { gap: 'due', live: 'nothing', ended: 'nothing', asked: 'sentOwingNothing' },
  sentOwingNothing: { gap: 'sentBeforeGap', answered: 'nothing', errored: 'nothing' },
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

export function nextOwed(
  before: OwedAnswers,
  event: OwedEvent,
  tracks: LifecycleState,
): OwedAnswers {
  const owed = moved(before, 'ended', (trackId) => !isUnendedIn(tracks, trackId));
  switch (event.type) {
    case 'eventsLost': {
      const unended = idsOf(tracks, isUnended);
      return withNew(
        moved(owed, 'gap', (trackId) => isUnendedIn(tracks, trackId)),
        'due',
        unended,
      );
    }
    case 'streamDown':
      return { ...owed, isDown: true };
    case 'streamLive':
      return { ...moved(owed, 'live'), isDown: false };
    case 'roundDue': {
      const again = moved(owed, 'round');
      return owed.isDown ? withNew(again, 'dueWhileDown', idsOf(tracks, isRunningRow)) : again;
    }
    case 'asked':
    case 'answered':
    case 'errored':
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

export function needsRound({ isDown, askings }: OwedAnswers): boolean {
  return isDown || [...askings.values()].includes('waitsForRound');
}

export function isStillAbout({ trackId, row }: AskedRow, tracks: LifecycleState): boolean {
  return rowOf(tracks, trackId) === row;
}
