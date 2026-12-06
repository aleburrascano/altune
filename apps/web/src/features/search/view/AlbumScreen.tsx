import { useQuery } from '@tanstack/react-query';
import { hitLine } from '@features/search/core/display';
import type { Hit, HitSource } from '@features/search/core/hit';
import { libraryCountText, playableTracks } from '@features/search/core/owned';
import { albumTracksOptions } from '@features/search/core/queries';
import type { PlayTrack } from '@features/search/ports/searchPorts';
import { DetailGate } from '@features/search/view/DetailGate';
import { DetailHeader } from '@features/search/view/DetailHeader';
import { HitControls } from '@features/search/view/HitControls';
import { HitListSection } from '@features/search/view/HitListSection';
import { LibraryTracksSection } from '@features/search/view/LibraryTracksSection';
import { ActionMessages } from '@features/search/view/Notices';
import { listViewOf } from '@features/search/view/listView';
import { useDetailHit } from '@features/search/view/useDetailHit';
import { usePlayback } from '@features/search/view/usePlayback';
import { useRowActions } from '@features/search/view/useRowActions';
import { useSearchPorts } from '@features/search/view/SearchProvider';

const NO_PLAYABLE: readonly PlayTrack[] = [];

interface AlbumBodyProps {
  hit: Hit;
  source: HitSource;
  backTo: string;
}

function AlbumBody({ hit, source, backTo }: AlbumBodyProps) {
  const { detail } = useSearchPorts();
  const { actions, failure, notice } = useRowActions();
  const playback = usePlayback();
  const tracks = useQuery(
    albumTracksOptions(detail, source, { title: hit.title, artist: hit.subtitle }),
  );
  const playable = tracks.data === undefined ? NO_PLAYABLE : playableTracks(tracks.data.items);
  const owned = libraryCountText(hit);
  return (
    <div className="grid gap-6">
      <DetailHeader
        title={hit.title}
        line={hitLine(hit)}
        imageUrl={hit.imageUrl}
        shape="square"
        backTo={backTo}
      >
        {owned !== null && <p className="owned-note">{owned}</p>}
        <div className="hit-controls">
          <button
            type="button"
            className="button button-primary"
            disabled={playable.length === 0}
            onClick={() => {
              playback.play({ kind: 'library', tracks: playable });
            }}
          >
            {playable.length === 0 ? 'Play' : `Play ${String(playable.length)}`}
          </button>
          <HitControls hit={hit} actions={actions} />
        </div>
        {playable.length === 0 && (
          <p className="muted">Save tracks to your library to play them here.</p>
        )}
        <ActionMessages failure={failure} notice={playback.notice ?? notice} />
      </DetailHeader>
      <HitListSection
        title="Tracks"
        view={listViewOf({ status: tracks.status, list: tracks.data, error: tracks.error })}
        emptyText="No tracks found for this album."
        actions={actions}
        onRetry={() => {
          void tracks.refetch();
        }}
      />
      <LibraryTracksSection by="album" identityKey={hit.identityKey} />
    </div>
  );
}

export function AlbumScreen() {
  const detail = useDetailHit('album');
  return (
    <DetailGate detail={detail}>
      {(hit, source, backTo) => <AlbumBody hit={hit} source={source} backTo={backTo} />}
    </DetailGate>
  );
}
