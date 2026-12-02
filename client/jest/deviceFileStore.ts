import type * as Files from '@shared/files';

type FilesDoor = Pick<typeof Files, 'deviceFileStore' | 'setDeviceFileStore'>;

export function setDeviceFileStoreIn(
  files: FilesDoor,
  store: Files.FileStore = files.deviceFileStore,
): void {
  files.setDeviceFileStore(store);
}
