import { useState } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import { warn } from '@shared/log';
import type { Hit } from '@features/search/core/hit';
import { searchKeys } from '@features/search/core/queries';
import { albumTrack, saveAllText, saveBounded, unsavedTracks } from '@features/search/core/saveAll';
import { useSearchPorts } from '@features/search/view/SearchProvider';

export interface SaveAllControl {
  unsaved: number;
  saving: boolean;
  message: string | null;
  saveAll: () => void;
}

export function useSaveAll(album: Hit, tracks: readonly Hit[]): SaveAllControl {
  const { library } = useSearchPorts();
  const client = useQueryClient();
  const [saving, setSaving] = useState(false);
  const [message, setMessage] = useState<string | null>(null);
  const pending = unsavedTracks(tracks);

  function saveAll(): void {
    if (saving || pending.length === 0) return;
    setSaving(true);
    setMessage(null);
    const batch = pending.map((track) => albumTrack(track, album));
    void saveBounded(batch, (track) => library.addTrack(track))
      .then((outcome) => {
        setMessage(saveAllText(outcome));
      })
      .catch((error: unknown) => {
        warn('[search] saving the album failed', error);
      })
      .finally(() => {
        setSaving(false);
        void client.invalidateQueries({ queryKey: searchKeys.all });
      });
  }

  return { unsaved: pending.length, saving, message, saveAll };
}
