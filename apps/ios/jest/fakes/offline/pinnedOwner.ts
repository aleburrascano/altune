import { deviceFileStore } from '@shared/files';

export function readPinnedOwner(): string | null {
  const file = deviceFileStore.openDirectory('offline').openFile('pinned-owner');
  return file.exists ? file.textSync() : null;
}
