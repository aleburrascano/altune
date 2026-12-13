import { playlistPath } from '@features/library/core/routes';
import { NameDialog } from '@features/library/view/NameDialog';
import { useCreatePlaylist } from '@features/library/view/usePlaylistMutations';
import { strings } from '@generated/strings';
import { useNavigate } from 'react-router-dom';

interface NewPlaylistDialogProps {
  onClose: () => void;
}

export function NewPlaylistDialog({ onClose }: NewPlaylistDialogProps) {
  const create = useCreatePlaylist();
  const navigate = useNavigate();
  return (
    <NameDialog
      title={strings.library.playlist.new.title}
      initial=""
      submitLabel={strings.library.name.create.action}
      busy={create.busy}
      failure={create.failure}
      onSubmit={(name) => {
        create.run({ name, trackIds: [] }, ({ playlist }) => {
          onClose();
          void navigate(playlistPath(playlist));
        });
      }}
      onClose={onClose}
    />
  );
}
