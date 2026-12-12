import { featuredArtistOf, featuringTitle } from '@features/library/core/featuring';
import { featuringOptions } from '@features/library/core/queries';
import { LIBRARY_PATH } from '@features/library/core/routes';
import type { FeaturedArtist, LibraryTrack } from '@features/library/core/types';
import { useLibraryPorts } from '@features/library/view/LibraryProvider';
import { TrackRows } from '@features/library/view/TrackRows';
import { useDeleteDanger, useTrackActions } from '@features/library/view/useTrackActions';
import { strings } from '@generated/strings';
import { usePerformAction } from '@shared/actions';
import { failureKindOf } from '@shared/failure';
import { ActionMessages, failureReason, Loading, RetryNotice } from '@shared/ui';
import { useQuery } from '@tanstack/react-query';
import type { ReactNode } from 'react';
import { useEffect } from 'react';
import { Link, useLocation, useNavigate, useSearchParams } from 'react-router-dom';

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
      <button
        type="button"
        className="button back-link"
        onClick={() => {
          void navigate(-1);
        }}
      >
        {strings.library.back.action}
      </button>
    );
  }
  return (
    <Link to={LIBRARY_PATH} className="back-link">
      {strings.library.backToLibrary.action}
    </Link>
  );
}

interface FeaturingTracksProps {
  tracks: readonly LibraryTrack[];
}

function FeaturingTracks({ tracks }: FeaturingTracksProps) {
  const actions = useTrackActions(tracks, useDeleteDanger());
  return (
    <>
      <p className="muted" aria-live="polite">
        {strings.library.tracks.count({ count: tracks.length })}
      </p>
      <TrackRows tracks={tracks} actions={actions.rows} />
      <ActionMessages failure={actions.failure} notice={actions.notice} />
      {actions.overlay}
    </>
  );
}

function FeaturingBody({ artist, explore }: FeaturingBodyProps) {
  const { library } = useLibraryPorts();
  const perform = usePerformAction();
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
        onRetry={() => {
          void query.refetch();
        }}
      />
    );
  }
  if (query.data.length === 0) {
    return (
      <div className="grid gap-3">
        <p className="muted">{strings.library.featuring.empty({ name: title })}</p>
        {artist.name !== null && (
          <div
            role="presentation"
            onClickCapture={() => {
              perform('featuring.explore');
            }}
          >
            {explore(artist.name)}
          </div>
        )}
      </div>
    );
  }
  return <FeaturingTracks tracks={query.data} />;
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
    <section aria-labelledby="featuring-title" className="grid gap-4">
      <BackLink cameFromHere={location.key !== 'default'} />
      <header className="grid gap-1">
        <p className="muted">{strings.library.featuring.title}</p>
        <h1 id="featuring-title">{title ?? strings.library.featuring.unknown.title}</h1>
      </header>
      {artist === null ? (
        <p className="muted">{strings.library.featuring.incomplete.failed}</p>
      ) : (
        <FeaturingBody artist={artist} explore={explore} />
      )}
    </section>
  );
}
