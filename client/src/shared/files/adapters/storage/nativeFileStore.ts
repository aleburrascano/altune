import { Directory, File, Paths } from 'expo-file-system';

import type { FileStore, StoredDirectory, StoredFile } from '@shared/files/ports/fileStore';

function fileSize(file: File): number | null {
  return file.exists ? file.size : null;
}

function fileOperations(file: File): Omit<StoredFile, 'exists' | 'size'> {
  return {
    uri: file.uri,
    textSync: () => file.textSync(),
    write: (contents) => file.write(contents),
    delete: () => file.delete(),
    moveTo: (dest) => file.moveSync(new File(dest.uri), { overwrite: true }),
  };
}

function fileHandle(file: File): StoredFile {
  return Object.assign(
    {
      get exists() {
        return file.exists;
      },
      get size() {
        return fileSize(file);
      },
    },
    fileOperations(file),
  );
}

function listFiles(dir: Directory): StoredFile[] {
  return dir
    .list()
    .filter((entry): entry is File => entry instanceof File)
    .map(fileHandle);
}

function directoryOperations(dir: Directory): Omit<StoredDirectory, 'uri' | 'exists'> {
  return {
    create: () => dir.create({ intermediates: true }),
    list: () => listFiles(dir),
    openFile: (name) => fileHandle(new File(dir, name)),
  };
}

function directoryHandle(dir: Directory): StoredDirectory {
  return Object.assign(
    {
      uri: dir.uri,
      get exists() {
        return dir.exists;
      },
    },
    directoryOperations(dir),
  );
}

export const nativeFileStore: FileStore = {
  openDirectory: (name) => directoryHandle(new Directory(Paths.document, name)),
  download: (url, dest, signal, onProgress) =>
    File.downloadFileAsync(url, new File(dest.uri), {
      idempotent: true,
      signal,
      ...(onProgress === undefined ? {} : { onProgress }),
    }).then((file) => file.uri),
  availableBytes: () => Paths.availableDiskSpace,
};
