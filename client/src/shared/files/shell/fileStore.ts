import type { FileStore, StoredDirectory } from '@shared/files/ports/fileStore';

export interface FileStoreSlot {
  get(): FileStore;
  set(store?: FileStore): void;
  ensureDir(name: string): StoredDirectory;
}

function ensureDirectory(store: FileStore, name: string): StoredDirectory {
  const dir = store.openDirectory(name);
  if (!dir.exists) dir.create();
  return dir;
}

export function createFileStoreSlot(defaultStore: FileStore): FileStoreSlot {
  let store = defaultStore;
  return {
    get: () => store,
    set: (next = defaultStore) => {
      store = next;
    },
    ensureDir: (name) => ensureDirectory(store, name),
  };
}
