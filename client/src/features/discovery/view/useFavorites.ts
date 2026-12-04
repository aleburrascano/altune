import { useQuery, useQueryClient, type QueryClient } from '@tanstack/react-query';

import { warn } from '@shared/log';

import type {
  Favorite,
  FavoritesResponse,
  FavoriteTarget,
} from '@features/discovery/core/favorites';
import type { FavoriteLane, FavoriteLanes } from '@features/discovery/core/favoriteLanes';
import { useFavoriteLanes, useFavoritesPort } from '@features/discovery/view/DiscoveryProvider';
import type { FavoritesPort } from '@features/discovery/ports/ports';
import { RETRY_TAIL } from '@shared/failure';
import { discoveryKeys, refetchWithoutEvent, useAppMutation, STALE } from '@shared/query';
import {
  guardedMutationOptions,
  useSessionLifecycle,
  type SessionLifecycle,
} from '@shared/session';
import { useShowFailure, type ShowFailureAlert } from '@shared/ui';

const ACTION = 'favorites.toggle';
const FAILURE_MESSAGE = `Could not update your favorites. ${RETRY_TAIL}`;

interface FavoritesApi {
  isFavorite: (target: FavoriteTarget) => boolean;
  toggle: (target: FavoriteTarget) => void;
}

interface SendRequest {
  target: FavoriteTarget;
  favorite: boolean;
}

interface LaneRun {
  session: SessionLifecycle;
  queryClient: QueryClient;
  lanes: FavoriteLanes;
  target: FavoriteTarget;
  lane: FavoriteLane;
  send: (request: SendRequest) => Promise<void>;
  showFailure: ShowFailureAlert;
}

function entryKey(kind: string, key: string): string {
  return `${kind}|${key}`;
}

function targetKey(target: FavoriteTarget): string {
  return entryKey(target.kind, target.favorite_key);
}

function isCached(current: FavoritesResponse | undefined, target: FavoriteTarget): boolean {
  return current?.items.some((f) => entryKey(f.kind, f.key) === targetKey(target)) ?? false;
}

export function useFavorites(): FavoritesApi {
  const queryClient = useQueryClient();
  const lanes = useFavoriteLanes();
  const port = useFavoritesPort();
  const session = useSessionLifecycle();
  const showFailure = useShowFailure();
  const { data } = useQuery({
    queryKey: discoveryKeys.favorites,
    queryFn: ({ signal }) => port.listFavorites(signal),
    staleTime: STALE.untilEvent,
  });

  const { mutateAsync } = useAppMutation({
    action: ACTION,
    ...guardedMutationOptions(session, {
      mutationFn: (request: SendRequest) => sendFavorite(port, request),
    }),
  });

  const saved = new Set((data?.items ?? []).map((f) => entryKey(f.kind, f.key)));

  function isFavorite(target: FavoriteTarget): boolean {
    return saved.has(targetKey(target));
  }

  function toggle(target: FavoriteTarget): void {
    const cached = queryClient.getQueryData<FavoritesResponse>(discoveryKeys.favorites);
    const favorite = !isCached(cached, target);
    showFavorite(queryClient, target, favorite ? 'add' : 'remove');
    const lane = joinLane(session, lanes, target, favorite);
    if (lane) {
      void drainLane({ session, queryClient, lanes, target, lane, send: mutateAsync, showFailure });
    }
  }

  return { isFavorite, toggle };
}

function joinLane(
  session: SessionLifecycle,
  lanes: FavoriteLanes,
  target: FavoriteTarget,
  favorite: boolean,
) {
  const epoch = session.currentSessionEpoch();
  const running = lanes.get(targetKey(target));
  if (running?.epoch === epoch) return retarget(running, favorite);
  const lane: FavoriteLane = { epoch, confirmed: !favorite, desired: favorite, taps: 1 };
  lanes.set(targetKey(target), lane);
  return lane;
}

function retarget(running: FavoriteLane, favorite: boolean): undefined {
  running.desired = favorite;
  running.taps += 1;
  return undefined;
}

async function drainLane(run: LaneRun): Promise<void> {
  const { lane } = run;
  if (lane.desired === lane.confirmed || !run.session.isSameSession(lane.epoch)) {
    settleLane(run);
    return;
  }
  await sendLatest(run);
  await drainLane(run);
}

async function sendLatest(run: LaneRun): Promise<void> {
  const { target, lane, send } = run;
  const sent = { ...lane };
  try {
    await send({ target, favorite: sent.desired });
    lane.confirmed = sent.desired;
  } catch (error) {
    warn('[favorites] write failed', error);
    afterFailure(run, sent);
  }
}

function afterFailure(run: LaneRun, sent: FavoriteLane): void {
  run.lane.confirmed = undefined;
  const lastKnown = sent.confirmed ?? !sent.desired;
  if (run.lane.taps === sent.taps) rollBack(run, lastKnown ? 'add' : 'remove');
}

function rollBack(
  { session, queryClient, target, lane, showFailure }: LaneRun,
  lastKnown: FavoriteChange,
): void {
  lane.confirmed = lastKnown === 'add';
  lane.desired = lastKnown === 'add';
  if (!session.isSameSession(lane.epoch)) return;
  showFavorite(queryClient, target, lastKnown);
  showFailure({ surface: ACTION, title: 'Update failed', message: FAILURE_MESSAGE });
}

function settleLane({ session, queryClient, lanes, target, lane }: LaneRun): void {
  if (lanes.get(targetKey(target)) === lane) lanes.delete(targetKey(target));
  if (lanes.size > 0 || !session.isSameSession(lane.epoch)) return;
  refetchWithoutEvent(queryClient, [discoveryKeys.favorites]);
}

async function sendFavorite(port: FavoritesPort, { target, favorite }: SendRequest): Promise<void> {
  const { kind, title, subtitle, image_url } = target;
  const send = favorite ? port.addFavorite : port.removeFavorite;
  await send({ kind, title, subtitle, image_url });
}

type FavoriteChange = 'add' | 'remove';

function showFavorite(
  queryClient: QueryClient,
  target: FavoriteTarget,
  change: FavoriteChange,
): void {
  queryClient.setQueryData<FavoritesResponse>(discoveryKeys.favorites, (current) =>
    withFavorite(current, target, change),
  );
}

function withFavorite(
  current: FavoritesResponse | undefined,
  target: FavoriteTarget,
  change: FavoriteChange,
): FavoritesResponse {
  const others = othersThan(current, target);
  const next = change === 'add' ? [entryFor(target), ...others] : others;
  return { items: next, total: next.length };
}

function othersThan(current: FavoritesResponse | undefined, target: FavoriteTarget): Favorite[] {
  if (current === undefined) return [];
  return current.items.filter((f) => entryKey(f.kind, f.key) !== targetKey(target));
}

function entryFor(target: FavoriteTarget): Favorite {
  return {
    kind: target.kind,
    key: target.favorite_key,
    title: target.title,
    subtitle: target.subtitle,
    image_url: target.image_url,
  };
}
