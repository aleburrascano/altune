import { hitLine } from '@features/search/core/display';
import { guestsOf } from '@features/search/core/enrichment';
import {
  albumFacts,
  artworkOf,
  detailsDegraded,
  isExplicit,
  originalYearNote,
} from '@features/search/core/facts';
import type { Hit, HitSource } from '@features/search/core/hit';
import { listViewOf } from '@features/search/core/listView';
import { libraryCountText, playableTracks } from '@features/search/core/owned';
import { albumTracksOptions } from '@features/search/core/queries';
import type { PlayTrack } from '@features/search/ports/searchPorts';
import { FactList } from '@features/search/view/detail/FactList';
import { DetailGate } from '@features/search/view/detail/Gate';
import { DetailHeader } from '@features/search/view/detail/Header';
import { LibraryTracksSection } from '@features/search/view/detail/LibraryTracksSection';
import { OwnLine } from '@features/search/view/detail/OwnLine';
import { SourceLinks } from '@features/search/view/detail/SourceLinks';
import { TrackSections } from '@features/search/view/detail/TrackSections';
import { useDetailHit } from '@features/search/view/detail/useDetailHit';
import { useEnrichment } from '@features/search/view/detail/useEnrichment';
import type { SaveAllControl } from '@features/search/view/detail/useSaveAll';
import { useSaveAll } from '@features/search/view/detail/useSaveAll';
import { FailedActionNotices } from '@features/search/view/FailedActionNotices';
import { HitControls } from '@features/search/view/hit/Controls';
import { HitNotes } from '@features/search/view/hit/Notes';
import { useSearchPorts } from '@features/search/view/SearchProvider';
import {
  subjectOf,
  useDetailSession,
  useDetailSettled,
} from '@features/search/view/useDiscoverySignals';
import { usePlayback } from '@features/search/view/usePlayback';
import type { RowActions } from '@features/search/view/useRowActions';
import { useRowActions } from '@features/search/view/useRowActions';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import { Icon } from '@shared/icons';
import { ActionMessages } from '@shared/ui';
import { useQuery } from '@tanstack/react-query';

const ICON_PX = 18;
const NO_PLAYABLE: readonly PlayTrack[] = [];
const NO_TRACKS: readonly Hit[] = [];

interface AlbumMarksProps {
  explicit: boolean;
  owned: string | null;
}

function AlbumMarks({ explicit, owned }: AlbumMarksProps) {
  return (
    <>
      {explicit && (
        <p>
          <span className="pill">{strings.search.mark.explicit.status}</span>
        </p>
      )}
      {owned !== null && <OwnLine icon="library" tone="plain" text={owned} />}
    </>
  );
}

interface SaveAllButtonProps {
  saveAll: SaveAllControl;
  primary: boolean;
}

function SaveAllButton({ saveAll, primary }: SaveAllButtonProps) {
  if (saveAll.saving) {
    return (
      <span className="pill busy hit-save">
        <Icon name="retry" size={ICON_PX} />
        {strings.search.save.saving.status}
      </span>
    );
  }
  if (saveAll.unsaved === 0) return null;
  return (
    <ActionButton
      action="album-detail.tracks.save-all"
      className={primary ? 'btn btn-primary' : 'btn'}
      aria-label={strings.search.album.saveAll.label({ count: saveAll.unsaved })}
      onAct={saveAll.saveAll}
    >
      <Icon name="download" size={ICON_PX} />
      {strings.search.album.saveAll.action({ count: saveAll.unsaved })}
    </ActionButton>
  );
}

interface AlbumActionsProps {
  hit: Hit;
  actions: RowActions;
  playable: readonly PlayTrack[];
  saveAll: SaveAllControl;
  onPlay: () => void;
}

function AlbumActions({ hit, actions, playable, saveAll, onPlay }: AlbumActionsProps) {
  const nothingToPlay = playable.length === 0;
  return (
    <div className="detail-actions">
      <ActionButton
        action="album-detail.tracks.play-all"
        className={nothingToPlay ? 'btn' : 'btn btn-primary'}
        disabled={nothingToPlay}
        onAct={onPlay}
      >
        <Icon name="play" size={ICON_PX} />
        {nothingToPlay
          ? strings.library.track.play.action
          : strings.search.album.playAll.action({ count: playable.length })}
      </ActionButton>
      <SaveAllButton saveAll={saveAll} primary={nothingToPlay} />
      <HitControls hit={hit} actions={actions} size="hero" />
      {nothingToPlay && <p className="caption sx-wide">{strings.search.album.saveToPlay.body}</p>}
    </div>
  );
}

interface AlbumBodyProps {
  hit: Hit;
  source: HitSource;
  backTo: string;
}

function AlbumBody({ hit, source, backTo }: AlbumBodyProps) {
  const { detail } = useSearchPorts();
  const { actions, failed, notice } = useRowActions();
  const playback = usePlayback();
  const tracks = useQuery(
    albumTracksOptions(detail, source, { title: hit.title, artist: hit.subtitle }),
  );
  const subject = subjectOf(source);
  useDetailSession(hit.kind, subject);
  useDetailSettled(subject, {
    kind: 'album_tracks',
    status: tracks.status,
    count: tracks.data?.items.length ?? 0,
  });
  const playable = tracks.data === undefined ? NO_PLAYABLE : playableTracks(tracks.data.items);
  const enrichment = useEnrichment(hit);
  const saveAll = useSaveAll(hit, tracks.data?.items ?? NO_TRACKS);
  const originalYear = originalYearNote(hit, enrichment);
  return (
    <div className="sx-wrap">
      <DetailHeader
        title={hit.title}
        line={hitLine(hit, guestsOf(hit, enrichment))}
        imageUrl={artworkOf(hit, enrichment)}
        shape="square"
        backTo={backTo}
      >
        <AlbumMarks explicit={isExplicit(hit, enrichment)} owned={libraryCountText(hit)} />
        <HitNotes hit={hit} variant="line" />
        <SourceLinks links={hit.links} />
        <AlbumActions
          hit={hit}
          actions={actions}
          playable={playable}
          saveAll={saveAll}
          onPlay={() => {
            playback.play({ kind: 'library', tracks: playable });
          }}
        />
        {originalYear !== null && <p className="muted">{originalYear}</p>}
        {saveAll.message !== null && <p role="status">{saveAll.message}</p>}
        <ActionMessages failure={null} notice={playback.notice ?? notice} />
        <FailedActionNotices failed={failed} />
      </DetailHeader>
      <FactList facts={albumFacts(hit, enrichment)} />
      {detailsDegraded(enrichment) && (
        <p role="status" className="muted">
          {strings.search.enrichment.degraded.status}
        </p>
      )}
      <TrackSections
        view={listViewOf({ status: tracks.status, list: tracks.data, error: tracks.error })}
        emptyText={strings.search.album.tracks.empty}
        actions={actions}
        retryAction="album-detail.list.retry"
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
    <DetailGate detail={detail} retryAction="album-detail.load.retry">
      {(hit, source, backTo) => (
        <AlbumBody
          key={`${source.provider}:${source.externalId}`}
          hit={hit}
          source={source}
          backTo={backTo}
        />
      )}
    </DetailGate>
  );
}
