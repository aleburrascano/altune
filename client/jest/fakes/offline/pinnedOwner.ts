import { defaultFileStore } from '@shared/files';

export function readPinnedOwner(): string | null {
  const file = defaultFileStore.openDirectory('offline').openFile('pinned-owner');
  return file.exists ? file.textSync() : null;
}
