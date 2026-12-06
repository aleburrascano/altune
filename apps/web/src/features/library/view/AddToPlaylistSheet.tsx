import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { failureKindOf } from '@shared/failure';
import { Dialog, Loading, RetryNotice, countLabel, failureText } from '@shared/ui';
import { addedText, createdText } from '@features/library/core/playlistRules';
import { sheetPlaylistsOptions } from '@features/library/core/queries';
import { useLibraryPorts } from '@features/library/view/LibraryProvider';
import { NameDialog } from '@features/library/view/NameDialog';
import { useAddToPlaylist, useCreatePlaylist } from '@features/library/view/usePlaylistMutations';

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
        title="New playlist"
        initial=""
        submitLabel="Create and add"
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
    <Dialog title="Add to playlist" onClose={onClose}>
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
        New playlist
      </button>
      {list.isError && (
        <RetryNotice
          text={failureText('load your playlists', failureKindOf(list.error))}
          onRetry={() => {
            void list.refetch();
          }}
        />
      )}
      {list.data === undefined ? (
        !list.isError && <Loading label="Loading your playlists…" />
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
                <span>Add to {playlist.name}</span>
                <span className="muted result-line">
                  {countLabel(playlist.trackCount, 'track')}
                </span>
              </button>
            </li>
          ))}
        </ul>
      )}
      {list.data?.items.length === 0 && (
        <p className="muted">No playlists yet. Create one above.</p>
      )}
      <div className="dialog-actions">
        <button type="button" className="button" onClick={onClose}>
          Done
        </button>
      </div>
    </Dialog>
  );
}
