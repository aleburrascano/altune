import { addedText, createdText } from '@features/library/core/playlistRules';
import { sheetPlaylistsOptions } from '@features/library/core/queries';
import { useLibraryPorts } from '@features/library/view/LibraryProvider';
import { NameDialog } from '@features/library/view/NameDialog';
import { useAddToPlaylist, useCreatePlaylist } from '@features/library/view/usePlaylistMutations';
import { strings } from '@generated/strings';
import { failureKindOf } from '@shared/failure';
import { Dialog, failureReason, Loading, RetryNotice } from '@shared/ui';
import { useQuery } from '@tanstack/react-query';
import { useState } from 'react';

export interface AddToPlaylistSheetProps {
  trackIds: readonly string[];
  label: string;
  onClose: () => void;
}

export function AddToPlaylistSheet({ trackIds, label, onClose }: AddToPlaylistSheetProps) {
  const { playlists } = useLibraryPorts();
  const list = useQuery(sheetPlaylistsOptions(playlists));
  const add = useAddToPlaylist();
  const create = useCreatePlaylist();
  const [creating, setCreating] = useState(false);
  const [confirmation, setConfirmation] = useState<string | null>(null);

  if (creating) {
    return (
      <NameDialog
        title={strings.library.playlist.new.title}
        initial=""
        submitLabel={strings.library.name.createAndAdd.action}
        busy={create.busy}
        failure={create.failure}
        onSubmit={(name) => {
          create.run({ name, trackIds }, (created) => {
            setCreating(false);
            setConfirmation(createdText(created));
          });
        }}
        onClose={() => {
          create.reset();
          setCreating(false);
        }}
      />
    );
  }

  return (
    <Dialog title={strings.library.addToPlaylist.title} onClose={onClose}>
      <p className="muted">{label}</p>
      <p role="status">{confirmation}</p>
      {add.failure !== null && (
        <p role="alert" className="alert">
          {add.failure}
        </p>
      )}
      <button
        type="button"
        className="button"
        disabled={add.busy}
        onClick={() => {
          setConfirmation(null);
          setCreating(true);
        }}
      >
        {strings.library.playlist.new.action}
      </button>
      {list.isError && (
        <RetryNotice
          text={strings.library.playlists.failed({
            reason: failureReason(failureKindOf(list.error)),
          })}
          action="playlists.picker.retry"
          onRetry={() => {
            void list.refetch();
          }}
        />
      )}
      {list.data === undefined ? (
        !list.isError && <Loading label={strings.library.addToPlaylist.loading.status} />
      ) : (
        <ul className="result-list dialog-list">
          {list.data.items.map((playlist) => (
            <li key={playlist.id}>
              <button
                type="button"
                className="button option-button"
                disabled={add.busy}
                onClick={() => {
                  add.run({ playlistId: playlist.id, trackIds }, (outcome) => {
                    setConfirmation(addedText(outcome, playlist.name));
                  });
                }}
              >
                <span>{strings.library.addToPlaylist.option.action({ name: playlist.name })}</span>
                <span className="muted result-line">
                  {strings.library.tracks.count({ count: playlist.trackCount })}
                </span>
              </button>
            </li>
          ))}
        </ul>
      )}
      {list.data?.items.length === 0 && (
        <p className="muted">{strings.library.addToPlaylist.empty}</p>
      )}
      <div className="dialog-actions">
        <button type="button" className="button" onClick={onClose}>
          {strings.library.addToPlaylist.done.action}
        </button>
      </div>
    </Dialog>
  );
}
