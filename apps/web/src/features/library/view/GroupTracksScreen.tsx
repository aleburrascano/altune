import { CHIP_PARAM } from '@features/library/core/libraryView';
import { LIBRARY_PATH, SUBTITLE_PARAM, TITLE_PARAM } from '@features/library/core/routes';
import type { TrackScope } from '@features/library/ports/libraryPorts';
import { BackLink } from '@features/library/view/BackLink';
import type { RowNumbering } from '@features/library/view/TrackRows';
import { TracksSection } from '@features/library/view/TracksSection';
import { strings } from '@generated/strings';
import { Notice, Thumb } from '@shared/ui';
import { useEffect } from 'react';
import { useParams, useSearchParams } from 'react-router-dom';

type GroupKind = 'album' | 'artist';

interface GroupTracksPageProps {
  by: GroupKind;
}

const GROUPS: Record<
  GroupKind,
  {
    readonly fallback: string;
    readonly chip: string;
    readonly back: string;
    readonly empty: string;
    readonly shape: 'round' | 'square';
    readonly numbering: RowNumbering;
    readonly showAlbum: boolean;
  }
> = {
  album: {
    fallback: strings.library.album.fallback.title,
    chip: 'albums',
    back: strings.library.album.back.action,
    empty: strings.library.album.empty,
    shape: 'square',
    numbering: 'track',
    showAlbum: false,
  },
  artist: {
    fallback: strings.library.artist.fallback.title,
    chip: 'artists',
    back: strings.library.artist.back.action,
    empty: strings.library.artist.empty,
    shape: 'round',
    numbering: 'none',
    showAlbum: true,
  },
};

function GroupTracksPage({ by }: GroupTracksPageProps) {
  const { identityKey } = useParams();
  const [hint] = useSearchParams();
  const group = GROUPS[by];
  const title = hint.get(TITLE_PARAM) ?? group.fallback;
  const subtitle = hint.get(SUBTITLE_PARAM);
  const scope: TrackScope | null = identityKey === undefined ? null : { by, identityKey };

  useEffect(() => {
    document.title = strings.library.document.title({ title });
  }, [title]);

  return (
    <section aria-labelledby="group-title" className="stack">
      <header className="stack">
        <BackLink to={`${LIBRARY_PATH}?${CHIP_PARAM}=${group.chip}`}>{group.back}</BackLink>
        <div className="col-head">
          <Thumb url={null} round={group.shape} size="head" label={title} />
          <div className="stack">
            <h1 id="group-title">{title}</h1>
            {subtitle !== null && <p className="meta">{subtitle}</p>}
          </div>
        </div>
      </header>
      {scope === null ? (
        <Notice kind="warn">{strings.library.group.unknown.failed}</Notice>
      ) : (
        <TracksSection
          scope={scope}
          q=""
          sort={null}
          emptyText={group.empty}
          numbering={group.numbering}
          showAlbum={group.showAlbum}
        />
      )}
    </section>
  );
}

export function AlbumLibraryScreen() {
  return <GroupTracksPage by="album" />;
}

export function ArtistLibraryScreen() {
  return <GroupTracksPage by="artist" />;
}
