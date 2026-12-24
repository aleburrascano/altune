import type { AlbumPage } from '@features/search/core/albumPage';
import { albumHitOf } from '@features/search/core/albumPage';
import { albumPageLine } from '@features/search/core/display';
import { albumPageFacts } from '@features/search/core/facts';
import type { Hit } from '@features/search/core/hit';
import type { ListView } from '@features/search/core/listView';
import { groupView } from '@features/search/core/listView';
import type { PlayTrack } from '@features/search/core/owned';
import { libraryCountText, playableTracks } from '@features/search/core/owned';
import { FactList } from '@features/search/view/detail/FactList';
import { DetailGate } from '@features/search/view/detail/Gate';
import { DetailHeader } from '@features/search/view/detail/Header';
import { LibraryTracksSection } from '@features/search/view/detail/LibraryTracksSection';
import { OwnLine } from '@features/search/view/detail/OwnLine';
import { SourceLinks } from '@features/search/view/detail/SourceLinks';
import { useAlbumPage } from '@features/search/view/detail/useAlbumPage';
import type { DetailState } from '@features/search/view/detail/useDetailHit';
import { useSourceInPath } from '@features/search/view/detail/useDetailHit';
import type { SaveAllControl } from '@features/search/view/detail/useSaveAll';
import { useSaveAll } from '@features/search/view/detail/useSaveAll';
import { FailedActionNotices } from '@features/search/view/FailedActionNotices';
import { HitControls } from '@features/search/view/hit/Controls';
import { HitListSection } from '@features/search/view/hit/ListSection';
import type { SettledContent } from '@features/search/view/useDiscoverySignals';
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

const ICON_PX = 18;
const NO_TRACKS: ListView = { kind: 'empty', why: null };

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
  album: Hit;
  actions: RowActions;
  playable: readonly PlayTrack[];
  saveAll: SaveAllControl;
  onPlay: () => void;
}

function AlbumActions({ album, actions, playable, saveAll, onPlay }: AlbumActionsProps) {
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
      <HitControls hit={album} actions={actions} size="hero" />
      {nothingToPlay && <p className="caption sx-wide">{strings.search.album.saveToPlay.body}</p>}
    </div>
  );
}

interface AlbumBodyProps {
  page: AlbumPage;
  backTo: string;
}

function noRetry(): void {
  return undefined;
}

function tracksView(tracks: readonly Hit[]): ListView {
  return tracks.length === 0 ? NO_TRACKS : groupView(tracks);
}

function AlbumBody({ page, backTo }: AlbumBodyProps) {
  const { actions, failed, notice } = useRowActions();
  const playback = usePlayback();
  const album = albumHitOf(page);
  const playable = playableTracks(page.tracks);
  const saveAll = useSaveAll(album, page.tracks);
  return (
    <div className="sx-wrap">
      <DetailHeader
        title={album.title}
        line={albumPageLine(album, page.about.releaseType)}
        imageUrl={album.imageUrl}
        shape="square"
        backTo={backTo}
      >
        <AlbumMarks explicit={page.about.explicit} owned={libraryCountText(album)} />
        <SourceLinks links={page.about.links} />
        <AlbumActions
          album={album}
          actions={actions}
          playable={playable}
          saveAll={saveAll}
          onPlay={() => {
            playback.play({ kind: 'library', tracks: playable });
          }}
        />
        {saveAll.message !== null && <p role="status">{saveAll.message}</p>}
        <ActionMessages failure={null} notice={playback.notice ?? notice} />
        <FailedActionNotices failed={failed} />
      </DetailHeader>
      <FactList facts={albumPageFacts(page.about)} />
      <HitListSection
        title={strings.library.chip.tracks.title}
        view={tracksView(page.tracks)}
        emptyText={strings.search.album.tracks.empty}
        actions={actions}
        retryAction="album-detail.load.retry"
        onRetry={noRetry}
      />
      <LibraryTracksSection by="album" identityKey={page.about.identityKey} />
    </div>
  );
}

function settledOf(detail: DetailState<AlbumPage>): SettledContent {
  switch (detail.status) {
    case 'ready':
      return { kind: 'album_tracks', status: 'success', count: detail.value.tracks.length };
    case 'failed':
      return { kind: 'album_tracks', status: 'error', count: 0 };
    case 'loading':
    case 'missing':
      return { kind: 'album_tracks', status: 'pending', count: 0 };
  }
}

export function AlbumScreen() {
  const detail = useAlbumPage();
  const subject = subjectOf(useSourceInPath() ?? undefined);
  useDetailSession('album', subject);
  useDetailSettled(subject, settledOf(detail));
  return (
    <DetailGate detail={detail} retryAction="album-detail.load.retry">
      {(page, source, backTo) => <AlbumBody key={subjectOf(source)} page={page} backTo={backTo} />}
    </DetailGate>
  );
}
