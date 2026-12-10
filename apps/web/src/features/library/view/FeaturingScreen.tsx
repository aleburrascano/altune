import { useEffect } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Link, useSearchParams } from 'react-router-dom';
import { failureKindOf } from '@shared/failure';
import { ActionMessages, Loading, RetryNotice, countLabel, failureText } from '@shared/ui';
import { featuredArtistOf, featuringTitle } from '@features/library/core/featuring';
import { featuringOptions } from '@features/library/core/queries';
import { LIBRARY_PATH, searchPath } from '@features/library/core/routes';
import type { FeaturedArtist, LibraryTrack } from '@features/library/core/types';
import { useLibraryPorts } from '@features/library/view/LibraryProvider';
import { TrackRows } from '@features/library/view/TrackRows';
import { useDeleteDanger, useTrackActions } from '@features/library/view/useTrackActions';

interface FeaturingBodyProps {
  artist: FeaturedArtist;
}

interface FeaturingTracksProps {
  tracks: readonly LibraryTrack[];
}

function FeaturingTracks({ tracks }: FeaturingTracksProps) {
  const actions = useTrackActions(tracks, useDeleteDanger());
  return (
    <>
      <p className="muted" aria-live="polite">
        {countLabel(tracks.length, 'track')}
      </p>
      <TrackRows tracks={tracks} actions={actions.rows} />
      <ActionMessages failure={actions.failure} notice={actions.notice} />
      {actions.overlay}
    </>
  );
}

function FeaturingBody({ artist }: FeaturingBodyProps) {
  const { library } = useLibraryPorts();
  const query = useQuery(featuringOptions(library, artist));
  const title = featuringTitle(artist);

  if (query.isPending) return <Loading label="Loading tracks…" />;
  if (query.isError) {
    return (
      <RetryNotice
        text={failureText('load tracks', failureKindOf(query.error))}
        onRetry={() => {
          void query.refetch();
        }}
      />
    );
  }
  if (query.data.length === 0) {
    return (
      <div className="grid gap-3">
        <p className="muted">Nothing in your library featuring {title} yet.</p>
        {artist.name !== null && (
          <Link to={searchPath(artist.name)} className="button">
            Search for {artist.name}
          </Link>
        )}
      </div>
    );
  }
  return <FeaturingTracks tracks={query.data} />;
}

export function FeaturingScreen() {
  const [search] = useSearchParams();
  const artist = featuredArtistOf(search);
  const title = artist === null ? null : featuringTitle(artist);

  useEffect(() => {
    document.title = `Featuring ${title ?? ''} · Altune`;
  }, [title]);

  return (
    <section aria-labelledby="featuring-title" className="grid gap-4">
      <Link to={LIBRARY_PATH} className="back-link">
        Back to library
      </Link>
      <header className="grid gap-1">
        <p className="muted">Featuring</p>
        <h1 id="featuring-title">{title ?? 'Unknown artist'}</h1>
      </header>
      {artist === null ? (
        <p className="muted">This link is incomplete, so there is no artist to show.</p>
      ) : (
        <FeaturingBody artist={artist} />
      )}
    </section>
  );
}
