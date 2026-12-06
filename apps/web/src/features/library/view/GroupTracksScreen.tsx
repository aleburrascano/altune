import { useEffect } from 'react';
import { Link, useParams, useSearchParams } from 'react-router-dom';
import { CHIP_PARAM } from '@features/library/core/libraryView';
import { LIBRARY_PATH, SUBTITLE_PARAM, TITLE_PARAM } from '@features/library/core/routes';
import type { TrackScope } from '@features/library/ports/libraryPorts';
import { TracksSection } from '@features/library/view/TracksSection';

type GroupKind = 'album' | 'artist';

interface GroupTracksPageProps {
  by: GroupKind;
}

const GROUPS: Record<
  GroupKind,
  { readonly fallback: string; readonly chip: string; readonly back: string }
> = {
  album: { fallback: 'Album', chip: 'albums', back: 'Back to albums' },
  artist: { fallback: 'Artist', chip: 'artists', back: 'Back to artists' },
};

function GroupTracksPage({ by }: GroupTracksPageProps) {
  const { identityKey } = useParams();
  const [hint] = useSearchParams();
  const group = GROUPS[by];
  const title = hint.get(TITLE_PARAM) ?? group.fallback;
  const subtitle = hint.get(SUBTITLE_PARAM);
  const scope: TrackScope | null = identityKey === undefined ? null : { by, identityKey };

  useEffect(() => {
    document.title = `${title} · Altune`;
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
        <p className="muted">We couldn't tell which one to show.</p>
      ) : (
        <TracksSection
          scope={scope}
          q=""
          sort={null}
          emptyText="Nothing from here is in your library."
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
