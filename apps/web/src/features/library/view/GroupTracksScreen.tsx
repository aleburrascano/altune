import { groupMeta, yearOf } from '@features/library/core/display';
import { CHIP_PARAM } from '@features/library/core/libraryView';
import { tracksOptions } from '@features/library/core/queries';
import {
  ARTWORK_PARAM,
  LIBRARY_PATH,
  SUBTITLE_PARAM,
  TITLE_PARAM,
  YEAR_PARAM,
} from '@features/library/core/routes';
import type { TrackScope } from '@features/library/ports/libraryPorts';
import { BackLink } from '@features/library/view/BackLink';
import { ArtistAlbumsSection } from '@features/library/view/GroupSections';
import { useLibraryPorts } from '@features/library/view/LibraryProvider';
import type { RowNumbering } from '@features/library/view/TrackRows';
import { TracksSection } from '@features/library/view/TracksSection';
import { strings } from '@generated/strings';
import { Notice, Thumb, webUrlOrNull } from '@shared/ui';
import { useInfiniteQuery } from '@tanstack/react-query';
import { useEffect } from 'react';
import { useParams, useSearchParams } from 'react-router-dom';

const NO_SCOPE: TrackScope = { by: 'all' };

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
    readonly tracksTitle: string | null;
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
    tracksTitle: null,
    numbering: 'track',
    showAlbum: false,
  },
  artist: {
    fallback: strings.library.artist.fallback.title,
    chip: 'artists',
    back: strings.library.artist.back.action,
    empty: strings.library.artist.empty,
    shape: 'round',
    tracksTitle: strings.library.chip.tracks.title,
    numbering: 'none',
    showAlbum: true,
  },
};

interface GroupMetaProps {
  scope: TrackScope | null;
  subtitle: string | null;
  year: number | null;
}

function GroupMeta({ scope, subtitle, year }: GroupMetaProps) {
  const { library } = useLibraryPorts();
  const query = useInfiniteQuery({
    ...tracksOptions(library, scope ?? NO_SCOPE, '', null),
    enabled: scope !== null,
  });
  const total = query.data?.pages[0]?.total ?? null;
  const text = groupMeta(subtitle, year, total);
  return text === '' ? null : <p className="meta num">{text}</p>;
}

function GroupTracksPage({ by }: GroupTracksPageProps) {
  const { identityKey } = useParams();
  const [hint] = useSearchParams();
  const group = GROUPS[by];
  const title = hint.get(TITLE_PARAM) ?? group.fallback;
  const subtitle = hint.get(SUBTITLE_PARAM);
  const year = yearOf(hint.get(YEAR_PARAM));
  const artworkUrl = webUrlOrNull(hint.get(ARTWORK_PARAM));
  const scope: TrackScope | null = identityKey === undefined ? null : { by, identityKey };

  useEffect(() => {
    document.title = strings.library.document.title({ title });
  }, [title]);

  return (
    <section aria-labelledby="group-title" className="stack">
      <header className="stack">
        <BackLink to={`${LIBRARY_PATH}?${CHIP_PARAM}=${group.chip}`}>{group.back}</BackLink>
        <div className="col-head">
          <Thumb url={artworkUrl} round={group.shape} size="head" label={title} />
          <div className="stack">
            <h1 id="group-title">{title}</h1>
            <GroupMeta scope={scope} subtitle={subtitle} year={year} />
          </div>
        </div>
      </header>
      {scope === null ? (
        <Notice kind="warn">{strings.library.group.unknown.failed}</Notice>
      ) : (
        <>
          {scope.by === 'artist' && <ArtistAlbumsSection artistKey={scope.identityKey} />}
          <section aria-label={group.tracksTitle ?? undefined} className="section">
            {group.tracksTitle !== null && (
              <div className="section-head">
                <h2 className="section-title">{group.tracksTitle}</h2>
              </div>
            )}
            <TracksSection
              scope={scope}
              q=""
              sort={null}
              emptyText={group.empty}
              numbering={group.numbering}
              showAlbum={group.showAlbum}
            />
          </section>
        </>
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
