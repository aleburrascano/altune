import { CHIP_PARAM } from '@features/library/core/libraryView';
import { LIBRARY_PATH, SUBTITLE_PARAM, TITLE_PARAM } from '@features/library/core/routes';
import type { TrackScope } from '@features/library/ports/libraryPorts';
import { TracksSection } from '@features/library/view/TracksSection';
import { strings } from '@generated/strings';
import { useEffect } from 'react';
import { Link, useParams, useSearchParams } from 'react-router-dom';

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
  }
> = {
  album: {
    fallback: strings.library.album.fallback.title,
    chip: 'albums',
    back: strings.library.album.back.action,
    empty: strings.library.album.empty,
  },
  artist: {
    fallback: strings.library.artist.fallback.title,
    chip: 'artists',
    back: strings.library.artist.back.action,
    empty: strings.library.artist.empty,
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
    <section aria-labelledby="group-title" className="grid gap-4">
      <Link to={`${LIBRARY_PATH}?${CHIP_PARAM}=${group.chip}`} className="back-link">
        {group.back}
      </Link>
      <header className="grid gap-1">
        <h1 id="group-title">{title}</h1>
        {subtitle !== null && <p className="muted">{subtitle}</p>}
      </header>
      {scope === null ? (
        <p className="muted">{strings.library.group.unknown.failed}</p>
      ) : (
        <TracksSection scope={scope} q="" sort={null} emptyText={group.empty} />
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
