import {
  skipToken,
  useQuery,
  useQueryClient,
  type NotifyOnChangeProps,
  type Query,
  type QueryClient,
  type QueryKey,
  type QueryFunctionContext,
} from '@tanstack/react-query';

import {
  type DiscoveryResult,
  type DiscoverySource,
  isReady,
  sourceIdList,
  type UnreleasedTrack,
} from '@shared/catalog';
import { detailKeys, STALE } from '@shared/query';

import {
  ownedFromTrackInfo,
  toPlaybackQueue,
  type OwnedTrack,
} from '@features/search/core/ownedTrack';
import type { SaveState } from '@features/search/core/saveTrack';
import type { UnreleasedTracksResponse } from '@features/search/core/unreleasedTracks';
import { trackExtras } from '@features/search/core/trackExtras';
import { isAcquirable, unreleasedAsResult } from '@features/search/core/unreleasedTrack';
import type { DetailPort } from '@features/search/ports/detailPorts';
import { useDetailPort, useDetailQueuePlayback } from '@features/search/view/DetailProvider';
import { useResolvedOwnedTrack } from '@features/search/view/useOwnedTrack';
import { useTrackSave } from '@features/search/view/useSaveTrack';

const NO_TRACKS: UnreleasedTrack[] = [];
const REFRESH_ON_EVERY_POLL: NotifyOnChangeProps = ['data', 'dataUpdatedAt', 'isLoading', 'error'];
const PENDING_POLL_MS = 10_000;
const PENDING_POLL_BUDGET_MS = 180_000;
const MAX_PENDING_POLLS = PENDING_POLL_BUDGET_MS / PENDING_POLL_MS;

function isStillComputing(response: UnreleasedTracksResponse | undefined, updateCount: number) {
  return response?.pending === true && updateCount <= MAX_PENDING_POLLS;
}

function pendingPollInterval(query: Query<UnreleasedTracksResponse>): number | false {
  const isComputing = isStillComputing(query.state.data, query.state.dataUpdateCount);
  return isComputing ? PENDING_POLL_MS : false;
}

function fetchUnreleased(
  port: DetailPort,
  artist: DiscoveryResult,
  seed: DiscoverySource,
  query: string,
  signal: AbortSignal,
) {
  const request = { name: artist.title, knownIds: artist.sources, query };
  return port.getUnreleasedTracks(seed.provider, seed.external_id, request, signal);
}

const UNRELEASED_POLLING = {
  staleTime: STALE.halfHour,
  retry: false,
  refetchInterval: pendingPollInterval,
  notifyOnChangeProps: REFRESH_ON_EVERY_POLL,
};

function unreleasedQueryOptions(artist: DiscoveryResult, port: DetailPort, query: string) {
  const [seed] = artist.sources;
  return {
    queryKey: detailKeys.unreleasedTracks(sourceIdList(artist.sources), query),
    queryFn:
      seed === undefined
        ? skipToken
        : ({ signal }: QueryFunctionContext) => fetchUnreleased(port, artist, seed, query, signal),
    ...UNRELEASED_POLLING,
  } as const;
}

type UnreleasedOptions = ReturnType<typeof unreleasedQueryOptions>;

export interface UnreleasedTracksState {
  tracks: readonly UnreleasedTrack[];
  isLoading: boolean;
  isPending: boolean;
  isFailed: boolean;
  retry: () => void;
}

function queryStateAsOf(queryClient: QueryClient, queryKey: QueryKey, dataUpdatedAt: number) {
  const state = queryClient.getQueryState<UnreleasedTracksResponse>(queryKey);
  return state?.dataUpdatedAt === dataUpdatedAt ? state : undefined;
}

type FailureState = Pick<UnreleasedTracksState, 'isFailed' | 'retry'>;

function isBudgetSpent(state: ReturnType<typeof queryStateAsOf>): boolean {
  return state?.data?.pending === true && !isStillComputing(state.data, state.dataUpdateCount);
}

function useRetry({ queryKey }: UnreleasedOptions): () => void {
  const queryClient = useQueryClient();
  return function retry() {
    void queryClient.resetQueries({ queryKey });
  };
}

function useFailure(
  options: UnreleasedOptions,
  isError: boolean,
  state: ReturnType<typeof queryStateAsOf>,
): FailureState {
  return { isFailed: isError || isBudgetSpent(state), retry: useRetry(options) };
}

export function useUnreleasedTracks(artist: DiscoveryResult, query = ''): UnreleasedTracksState {
  const port = useDetailPort();
  const options = unreleasedQueryOptions(artist, port, query);
  const { data: unreleased, isLoading, isError, dataUpdatedAt } = useQuery(options);
  const queryClient = useQueryClient();
  const state = queryStateAsOf(queryClient, options.queryKey, dataUpdatedAt);
  const isComputing = isStillComputing(unreleased, state?.dataUpdateCount ?? 0);
  const failure = useFailure(options, isError, state);
  return {
    tracks: unreleased?.items ?? NO_TRACKS,
    isLoading: isLoading || isComputing,
    isPending: isComputing,
    ...failure,
  };
}

export type UnreleasedCardState = SaveState | 'genius' | 'play' | 'open';

export interface UnreleasedCard {
  state: UnreleasedCardState;
  onPress: () => void;
}

export interface CardTarget {
  track: UnreleasedTrack;
  artist: DiscoveryResult;
  openGenius: () => void;
  openLink: () => void;
}

const LIBRARY_QUEUE = { kind: 'library' } as const;

function useOwnedUnreleased(asTrack: DiscoveryResult): OwnedTrack | null {
  const stamped = ownedFromTrackInfo(trackExtras(asTrack.extras));
  return useResolvedOwnedTrack(stamped, asTrack.identity_key);
}

function usePlayOwned(asTrack: DiscoveryResult, owned: OwnedTrack | null): () => void {
  const queue = useDetailQueuePlayback();
  return () => {
    if (owned === null) return;
    const playable = toPlaybackQueue([{ owned, discovery: asTrack }], asTrack.subtitle, null);
    queue.playFromList(playable, 0, LIBRARY_QUEUE);
  };
}

function fallbackState(track: UnreleasedTrack): UnreleasedCardState {
  if (track.open_url !== null) return 'open';
  return track.genius_url === null ? 'disabled' : 'genius';
}

function cardState(
  track: UnreleasedTrack,
  owned: OwnedTrack | null,
  save: SaveState,
): UnreleasedCardState {
  if (isReady(owned?.acquisitionStatus)) return 'play';
  return isAcquirable(track) ? save : fallbackState(track);
}

interface CardActions {
  genius: () => void;
  open: () => void;
  play: () => void;
  save: () => void;
}

function noAction(): void {}

function cardAction(state: UnreleasedCardState, actions: CardActions): () => void {
  const byState: Record<UnreleasedCardState, () => void> = {
    genius: actions.genius,
    open: actions.open,
    play: actions.play,
    add: actions.save,
    saving: actions.save,
    ready: actions.save,
    failed: actions.save,
    rejected: actions.save,
    disabled: noAction,
  };
  return byState[state];
}

export function useUnreleasedCard(target: CardTarget): UnreleasedCard {
  const { track, artist } = target;
  const asTrack = unreleasedAsResult(track, artist);
  const owned = useOwnedUnreleased(asTrack);
  const save = useTrackSave(asTrack, owned);
  const play = usePlayOwned(asTrack, owned);
  const state = cardState(track, owned, save.state);
  const actions = { genius: target.openGenius, open: target.openLink, play, save: save.onSave };
  return { state, onPress: cardAction(state, actions) };
}
