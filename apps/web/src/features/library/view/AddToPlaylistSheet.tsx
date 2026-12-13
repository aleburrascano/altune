import { addedText, createdText } from '@features/library/core/playlistRules';
import { sheetPlaylistsOptions } from '@features/library/core/queries';
import { Cover } from '@features/library/view/Cover';
import { useLibraryPorts } from '@features/library/view/LibraryProvider';
import { NameDialog } from '@features/library/view/NameDialog';
import { useAddToPlaylist, useCreatePlaylist } from '@features/library/view/usePlaylistMutations';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import { failureKindOf } from '@shared/failure';
import { Icon } from '@shared/icons';
import { Dialog, failureReason, Loading, Notice, RetryNotice } from '@shared/ui';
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
    <Dialog title={strings.library.addToPlaylist.title} subtitle={label} onClose={onClose}>
      <div role="status">{confirmation !== null && <Notice kind="ok">{confirmation}</Notice>}</div>
      {add.failure !== null && <Notice kind="bad">{add.failure}</Notice>}
      <div>
        <ActionButton
          action="playlists.new.open"
          className="btn"
          disabled={add.busy}
          onAct={() => {
            setConfirmation(null);
            setCreating(true);
          }}
        >
          <Icon name="add" size={18} />
          {strings.library.playlist.new.action}
        </ActionButton>
      </div>
      {list.isError && (
        <RetryNotice
          text={strings.library.playlists.failed({
            reason: failureReason(failureKindOf(list.error)),
          })}
          action="playlists.picker.retry"
          error={list.error}
          onRetry={() => {
            void list.refetch();
          }}
        />
      )}
      {list.data === undefined ? (
        !list.isError && <Loading label={strings.library.addToPlaylist.loading.status} />
      ) : (
        <div className="option-list dialog-list">
          {list.data.items.map((playlist) => (
            <ActionButton
              key={playlist.id}
              action="playlists.track.add"
              className="option"
              disabled={add.busy}
              onGuardedAct={() => {
                add.run({ playlistId: playlist.id, trackIds }, (outcome) => {
                  setConfirmation(addedText(outcome, playlist.name));
                });
              }}
            >
              <Cover
                imageUrls={playlist.artworkUrls}
                label={playlist.name}
                shape="square"
                icon="playlist"
                size="list"
              />
              <span className="pick-text">
                <span className="pick-name ellipsis">
                  {strings.library.addToPlaylist.option.action({ name: playlist.name })}
                </span>
                <span className="pick-sub">
                  {strings.library.tracks.count({ count: playlist.trackCount })}
                </span>
              </span>
            </ActionButton>
          ))}
        </div>
      )}
      {list.data?.items.length === 0 && (
        <p className="muted">{strings.library.addToPlaylist.empty}</p>
      )}
      <div className="dialog-actions">
        <ActionButton action="playlists.picker.cancel" className="btn btn-primary" onAct={onClose}>
          {strings.library.addToPlaylist.done.action}
        </ActionButton>
      </div>
    </Dialog>
  );
}
