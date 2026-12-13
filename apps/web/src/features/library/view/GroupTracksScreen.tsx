import { groupFacts, groupMeta } from '@features/library/core/display';
import { CHIP_PARAM } from '@features/library/core/libraryView';
import { loadedItems, tracksOptions } from '@features/library/core/queries';
import { LIBRARY_PATH, SUBTITLE_PARAM, TITLE_PARAM } from '@features/library/core/routes';
import type { TrackScope } from '@features/library/ports/libraryPorts';
import { BackLink } from '@features/library/view/BackLink';
import { ArtistAlbumsSection } from '@features/library/view/GroupSections';
import { useLibraryPorts } from '@features/library/view/LibraryProvider';
import type { RowNumbering } from '@features/library/view/TrackRows';
import { TracksSection } from '@features/library/view/TracksSection';
import { strings } from '@generated/strings';
import { Notice, Thumb } from '@shared/ui';
import { useInfiniteQuery } from '@tanstack/react-query';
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
    readonly showYear: boolean;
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
    showYear: true,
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
    showYear: false,
    tracksTitle: strings.library.chip.tracks.title,
    numbering: 'none',
    showAlbum: true,
  },
};

interface GroupHeadProps {
  scope: TrackScope | null;
  title: string;
  subtitle: string | null;
  group: (typeof GROUPS)[GroupKind];
}

function GroupHead({ scope, title, subtitle, group }: GroupHeadProps) {
  const { library } = useLibraryPorts();
  const query = useInfiniteQuery({
    ...tracksOptions(library, scope ?? { by: 'all' }, '', null),
    enabled: scope !== null,
  });
  const facts = groupFacts(loadedItems(query.data));
  const total = query.data?.pages[0]?.total ?? null;
  const text = groupMeta(subtitle, group.showYear ? facts.year : null, total);
  return (
    <div className="col-head">
      <Thumb url={facts.artworkUrl} round={group.shape} size="head" label={title} />
      <div className="stack">
        <h1 id="group-title">{title}</h1>
        {text !== '' && <p className="meta num">{text}</p>}
      </div>
    </div>
  );
}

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
        <GroupHead scope={scope} title={title} subtitle={subtitle} group={group} />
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
