import type { LibraryParams } from '@features/library/core/libraryView';
import {
  defaultSortOf,
  MIN_QUERY_LENGTH,
  paramsOf,
  searchableText,
  searchOf,
} from '@features/library/core/libraryView';
import { playlistPath } from '@features/library/core/routes';
import { LibraryControls } from '@features/library/view/Controls';
import {
  AlbumsSection,
  ArtistsSection,
  PlaylistsSection,
} from '@features/library/view/GroupSections';
import { NameDialog } from '@features/library/view/NameDialog';
import { TracksSection } from '@features/library/view/TracksSection';
import { useCreatePlaylist } from '@features/library/view/usePlaylistMutations';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import { beginLibraryOpened, recordStarted, useTelemetry } from '@shared/telemetry';
import { useDebouncedValue } from '@shared/ui';
import { useEffect, useRef, useState } from 'react';
import { useNavigate, useSearchParams } from 'react-router-dom';

const QUERY_DEBOUNCE_MS = 300;
const LIBRARY_SUBJECT = 'library';
const ALL_TRACKS = { by: 'all' } as const;
const SHORT_HINT = strings.library.search.short.body({ count: MIN_QUERY_LENGTH });

interface SectionProps {
  params: LibraryParams;
}

function Section({ params }: SectionProps) {
  switch (params.chip) {
    case 'playlists':
      return <PlaylistsSection sort={params.sort === 'az' ? 'az' : 'recent'} />;
    case 'tracks':
      return (
        <TracksSection
          scope={ALL_TRACKS}
          q={params.q}
          sort={params.sort}
          emptyText={
            params.q === '' ? strings.library.tracks.empty : strings.library.tracks.noMatch.empty
          }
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
  const navigate = useNavigate();
  const create = useCreatePlaylist();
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
    <section aria-labelledby="library-title" className="grid gap-4">
      <div className="title-row">
        <h1 id="library-title">{strings.library.screen.title}</h1>
        <ActionButton
          action="playlists.new.open"
          className="button button-primary"
          onAct={() => {
            create.reset();
            setCreating(true);
          }}
        >
          {strings.library.playlist.new.action}
        </ActionButton>
      </div>
      <LibraryControls
        chip={params.chip}
        sort={params.sort}
        text={text}
        hint={typed !== '' && typed.length < MIN_QUERY_LENGTH ? SHORT_HINT : null}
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
      <Section params={params} />
      {creating && (
        <NameDialog
          title={strings.library.playlist.new.title}
          initial=""
          submitLabel={strings.library.name.create.action}
          busy={create.busy}
          failure={create.failure}
          onSubmit={(name) => {
            create.run({ name, trackIds: [] }, ({ playlist }) => {
              setCreating(false);
              void navigate(playlistPath(playlist));
            });
          }}
          onClose={() => {
            setCreating(false);
          }}
        />
      )}
    </section>
  );
}
