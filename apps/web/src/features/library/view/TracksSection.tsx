import type { LibrarySort } from '@features/library/core/libraryView';
import { loadedItems, tracksOptions } from '@features/library/core/queries';
import type { TrackScope } from '@features/library/ports/libraryPorts';
import { useLibraryPorts } from '@features/library/view/LibraryProvider';
import { PagedBody } from '@features/library/view/PagedBody';
import { PlayControls } from '@features/library/view/PlayControls';
import { RetryRefusals } from '@features/library/view/RetryRefusals';
import { SelectionBar } from '@features/library/view/SelectionBar';
import type { RowNumbering } from '@features/library/view/TrackRows';
import { TrackRows } from '@features/library/view/TrackRows';
import { usePlayAll } from '@features/library/view/usePlayAll';
import { useSelection } from '@features/library/view/useSelection';
import { useDeleteDanger, useTrackActions } from '@features/library/view/useTrackActions';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import { Icon } from '@shared/icons';
import { ActionMessages } from '@shared/ui';
import { useInfiniteQuery } from '@tanstack/react-query';
import type { ReactNode } from 'react';
import { useState } from 'react';

interface TracksSectionProps {
  scope: TrackScope;
  q: string;
  sort: LibrarySort | null;
  emptyText: string;
  emptyTitle?: string | undefined;
  emptyAction?: ReactNode | undefined;
  numbering?: RowNumbering;
  showAlbum?: boolean;
}

export function TracksSection({
  scope,
  q,
  sort,
  emptyText,
  emptyTitle,
  emptyAction,
  numbering = 'none',
  showAlbum = true,
}: TracksSectionProps) {
  const { library } = useLibraryPorts();
  const query = useInfiniteQuery(tracksOptions(library, scope, q, sort));
  const tracks = loadedItems(query.data);
  const total = query.data?.pages[0]?.total ?? 0;
  const actions = useTrackActions(tracks, useDeleteDanger());
  const selection = useSelection(tracks);
  const playAll = usePlayAll(query);
  const [bulkNotice, setBulkNotice] = useState<string | null>(null);
  return (
    <div className="stack">
      <PagedBody
        query={query}
        count={tracks.length}
        failed={strings.library.tracks.failed}
        retryAction="library-browse.tracks.retry"
        loadingText={strings.library.tracks.loading.status}
        emptyText={emptyText}
        emptyTitle={emptyTitle}
        emptyAction={emptyAction}
      >
        <div className="controls">
          <p className="muted num" aria-live="polite">
            {strings.library.tracks.count({ count: total })}
          </p>
          {!selection.selecting && (
            <div className="row">
              <PlayControls
                busy={playAll.busy}
                onPlayAll={playAll.playAll}
                onShuffle={playAll.shuffle}
              />
              <ActionButton
                action="library-selection.begin"
                className="btn btn-quiet"
                onAct={selection.begin}
              >
                <Icon name="checkCircle" size={18} />
                {strings.library.select.action}
              </ActionButton>
            </div>
          )}
        </div>
        <div className="selectable">
          {selection.selecting && <SelectionBar selection={selection} onNotice={setBulkNotice} />}
          <TrackRows
            tracks={tracks}
            actions={actions.rows}
            selection={selection}
            numbering={numbering}
            showAlbum={showAlbum}
          />
        </div>
      </PagedBody>
      <RetryRefusals refusals={actions.refusals} />
      <ActionMessages
        failure={actions.failure}
        notice={playAll.notice ?? bulkNotice ?? actions.notice}
      />
      {actions.overlay}
    </div>
  );
}
