import type { LibraryParams } from '@features/library/core/libraryView';
import {
  defaultSortOf,
  MIN_QUERY_LENGTH,
  paramsOf,
  searchableText,
  searchOf,
} from '@features/library/core/libraryView';
import { LibraryControls } from '@features/library/view/Controls';
import { FindMusicLink } from '@features/library/view/FindMusicLink';
import {
  AlbumsSection,
  ArtistsSection,
  PlaylistsSection,
} from '@features/library/view/GroupSections';
import { NewPlaylistDialog } from '@features/library/view/NewPlaylistDialog';
import { TracksSection } from '@features/library/view/TracksSection';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import { Icon } from '@shared/icons';
import { beginLibraryOpened, recordStarted, useTelemetry } from '@shared/telemetry';
import { useDebouncedValue } from '@shared/ui';
import { useEffect, useRef, useState } from 'react';
import { useSearchParams } from 'react-router-dom';

const QUERY_DEBOUNCE_MS = 300;
const LIBRARY_SUBJECT = 'library';
const ALL_TRACKS = { by: 'all' } as const;
const SHORT_HINT = strings.library.search.short.body({ count: MIN_QUERY_LENGTH });

interface SectionProps {
  params: LibraryParams;
  onNewPlaylist: () => void;
}

function Section({ params, onNewPlaylist }: SectionProps) {
  switch (params.chip) {
    case 'playlists':
      return (
        <PlaylistsSection sort={params.sort === 'az' ? 'az' : 'recent'} onNew={onNewPlaylist} />
      );
    case 'tracks':
      return (
        <TracksSection
          scope={ALL_TRACKS}
          q={params.q}
          sort={params.sort}
          emptyTitle={params.q === '' ? strings.library.tracks.none.title : undefined}
          emptyText={
            params.q === ''
              ? strings.library.tracks.none.body
              : strings.library.tracks.noMatch.empty
          }
          emptyAction={params.q === '' ? <FindMusicLink /> : undefined}
        />
      );
    case 'albums':
      return <AlbumsSection q={params.q} sort={params.sort} />;
    case 'artists':
      return <ArtistsSection q={params.q} sort={params.sort} />;
  }
}

export function LibraryScreen() {
  const [search, setSearch] = useSearchParams();
  const params = paramsOf(search);
  const [creating, setCreating] = useState(false);
  const [text, setText] = useState(params.q);
  const debounced = useDebouncedValue(text, QUERY_DEBOUNCE_MS);
  const handled = useRef(debounced);
  const telemetry = useTelemetry();

  useEffect(() => {
    recordStarted(telemetry, beginLibraryOpened(telemetry.journeyEnv), LIBRARY_SUBJECT);
    return () => {
      telemetry.journeys.take('library_opened', LIBRARY_SUBJECT);
    };
  }, [telemetry]);

  function change(next: Partial<LibraryParams>, mode: 'push' | 'replace'): void {
    setSearch(searchOf({ ...params, ...next }), { replace: mode === 'replace' });
  }

  useEffect(() => {
    setText((current) => (searchableText(current) === params.q ? current : params.q));
  }, [params.q]);

  useEffect(() => {
    if (handled.current === debounced) return;
    handled.current = debounced;
    const wanted = searchableText(debounced);
    if (wanted !== params.q) {
      setSearch(searchOf({ ...params, q: wanted }), { replace: true });
    }
  }, [debounced, params, setSearch]);

  const typed = text.trim();
  return (
    <section aria-labelledby="library-title" className="stack">
      <header className="page-head">
        <h1 id="library-title">{strings.library.screen.title}</h1>
        <ActionButton
          action="playlists.new.open"
          className="btn btn-primary"
          onAct={() => {
            setCreating(true);
          }}
        >
          <Icon name="add" size={18} />
          {strings.library.playlist.new.action}
        </ActionButton>
      </header>
      <LibraryControls
        chip={params.chip}
        sort={params.sort}
        text={text}
        hint={
          params.chip !== 'playlists' && typed !== '' && typed.length < MIN_QUERY_LENGTH
            ? SHORT_HINT
            : null
        }
        onText={setText}
        onSubmit={() => {
          change({ q: searchableText(text) }, 'replace');
        }}
        onClear={() => {
          setText('');
          change({ q: '' }, 'replace');
        }}
        onChip={(chip) => {
          change({ chip, sort: defaultSortOf(chip) }, 'push');
        }}
        onSort={(sort) => {
          change({ sort }, 'push');
        }}
      />
      <Section
        params={params}
        onNewPlaylist={() => {
          setCreating(true);
        }}
      />
      {creating && (
        <NewPlaylistDialog
          onClose={() => {
            setCreating(false);
          }}
        />
      )}
    </section>
  );
}
