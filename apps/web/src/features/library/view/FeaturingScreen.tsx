import { featuredArtistOf, featuringTitle } from '@features/library/core/featuring';
import { featuringOptions } from '@features/library/core/queries';
import { LIBRARY_PATH } from '@features/library/core/routes';
import type { FeaturedArtist, LibraryTrack } from '@features/library/core/types';
import { BackLink as LibraryBackLink } from '@features/library/view/BackLink';
import { useLibraryPorts } from '@features/library/view/LibraryProvider';
import { RetryRefusals } from '@features/library/view/RetryRefusals';
import { TrackRows } from '@features/library/view/TrackRows';
import { useDeleteDanger, useTrackActions } from '@features/library/view/useTrackActions';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import { failureKindOf } from '@shared/failure';
import { Icon } from '@shared/icons';
import {
  ActionMessages,
  EmptyState,
  failureReason,
  Loading,
  Notice,
  RetryNotice,
} from '@shared/ui';
import { useQuery } from '@tanstack/react-query';
import type { ReactNode } from 'react';
import { useEffect } from 'react';
import { useLocation, useNavigate, useSearchParams } from 'react-router-dom';

type ExploreSlot = (name: string) => ReactNode;

interface FeaturingBodyProps {
  artist: FeaturedArtist;
  explore: ExploreSlot;
}

interface BackLinkProps {
  cameFromHere: boolean;
}

function BackLink({ cameFromHere }: BackLinkProps) {
  const navigate = useNavigate();
  if (cameFromHere) {
    return (
      <ActionButton
        action="featuring.back"
        className="back-link"
        onAct={() => {
          void navigate(-1);
        }}
      >
        <Icon name="chevronDown" size={18} />
        {strings.library.back.action}
      </ActionButton>
    );
  }
  return (
    <LibraryBackLink to={LIBRARY_PATH}>{strings.library.backToLibrary.action}</LibraryBackLink>
  );
}

interface FeaturingTracksProps {
  tracks: readonly LibraryTrack[];
  total: number;
}

function FeaturingTracks({ tracks, total }: FeaturingTracksProps) {
  const actions = useTrackActions(tracks, useDeleteDanger());
  return (
    <>
      <p className="muted num" aria-live="polite">
        {strings.library.tracks.count({ count: total })}
      </p>
      <TrackRows tracks={tracks} actions={actions.rows} />
      <RetryRefusals refusals={actions.refusals} />
      <ActionMessages failure={actions.failure} notice={actions.notice} />
      {actions.overlay}
    </>
  );
}

function FeaturingBody({ artist, explore }: FeaturingBodyProps) {
  const { library } = useLibraryPorts();
  const query = useQuery(featuringOptions(library, artist));
  const title = featuringTitle(artist);

  if (query.isPending) return <Loading label={strings.library.featuring.loading.status} />;
  if (query.isError) {
    return (
      <RetryNotice
        text={strings.library.featuring.failed({
          reason: failureReason(failureKindOf(query.error)),
        })}
        action="featuring.load.retry"
        error={query.error}
        onRetry={() => {
          void query.refetch();
        }}
      />
    );
  }
  if (query.data.items.length === 0) {
    return (
      <EmptyState action={artist.name !== null && explore(artist.name)}>
        {strings.library.featuring.empty({ name: title })}
      </EmptyState>
    );
  }
  return <FeaturingTracks tracks={query.data.items} total={query.data.total} />;
}

interface FeaturingScreenProps {
  explore: ExploreSlot;
}

export function FeaturingScreen({ explore }: FeaturingScreenProps) {
  const [search] = useSearchParams();
  const location = useLocation();
  const artist = featuredArtistOf(search);
  const title = artist === null ? null : featuringTitle(artist);

  useEffect(() => {
    document.title = strings.library.featuring.document.title({ title: title ?? '' });
  }, [title]);

  return (
    <section aria-labelledby="featuring-title" className="stack">
      <BackLink cameFromHere={location.key !== 'default'} />
      <header>
        <p className="eyebrow">{strings.library.featuring.title}</p>
        <h1 id="featuring-title">{title ?? strings.library.featuring.unknown.title}</h1>
      </header>
      {artist === null ? (
        <Notice kind="warn">{strings.library.featuring.incomplete.failed}</Notice>
      ) : (
        <FeaturingBody artist={artist} explore={explore} />
      )}
    </section>
  );
}
