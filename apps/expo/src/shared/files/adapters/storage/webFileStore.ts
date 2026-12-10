import type { FileStore, StoredDirectory, StoredFile } from '@shared/files/ports/fileStore';
import { browserStorage } from '@shared/files/adapters/storage/browserStorage';

const KEY_PREFIX = 'altune:file:';
const ROOT = 'localstorage://document';
const BYTES_PER_KIB = 1024;
const BYTES_PER_MIB = BYTES_PER_KIB * BYTES_PER_KIB;
const CONSERVATIVE_AVAILABLE_MIB = 5;
const CONSERVATIVE_AVAILABLE_BYTES = CONSERVATIVE_AVAILABLE_MIB * BYTES_PER_MIB;

interface KeyValueStore {
  readonly length: number;
  getItem(key: string): string | null;
  setItem(key: string, value: string): void;
  removeItem(key: string): void;
  key(index: number): string | null | undefined;
}

class WebDownloadUnsupportedError extends Error {
  constructor() {
    super('download() is not supported on web');
    this.name = 'WebDownloadUnsupportedError';
  }
}

interface FileCtx {
  storage: KeyValueStore;
  key: string;
  uri: string;
}
interface DirCtx {
  storage: KeyValueStore;
  uri: string;
  path: string;
  marker: string;
}

function relativePath(uri: string): string {
  return uri.slice(ROOT.length + 1);
}

function fileKey(path: string): string {
  return `${KEY_PREFIX}${path}`;
}

function dirMarkerKey(path: string): string {
  return fileKey(`${path}/.dir`);
}

function fileSize(storage: KeyValueStore, key: string): number | null {
  const contents = storage.getItem(key);
  return contents === null ? null : contents.length;
}

function readFileText(storage: KeyValueStore, key: string, uri: string): string {
  const contents = storage.getItem(key);
  if (contents === null) throw new Error(`ENOENT: ${uri}`);
  return contents;
}

function moveFile(storage: KeyValueStore, sourceKey: string, destPath: string, uri: string): void {
  const contents = storage.getItem(sourceKey);
  if (contents === null) throw new Error(`ENOENT: ${uri}`);
  storage.setItem(fileKey(destPath), contents);
  storage.removeItem(sourceKey);
}

function fileMethods({ storage, key, uri }: FileCtx) {
  return {
    textSync: () => readFileText(storage, key, uri),
    write: (contents: string) => storage.setItem(key, contents),
    delete: () => storage.removeItem(key),
    moveTo: (dest: StoredFile) => moveFile(storage, key, relativePath(dest.uri), uri),
  };
}

function fileHandle(storage: KeyValueStore, uri: string): StoredFile {
  const ctx: FileCtx = { storage, key: fileKey(relativePath(uri)), uri };
  return Object.assign(
    {
      uri,
      get exists() {
        return storage.getItem(ctx.key) !== null;
      },
      get size() {
        return fileSize(storage, ctx.key);
      },
    },
    fileMethods(ctx),
  );
}

function directChildName(key: string, prefix: string): string | null {
  if (!key.startsWith(prefix)) return null;
  const rest = key.slice(prefix.length);
  return rest !== '.dir' && !rest.includes('/') ? rest : null;
}

function namesDirectlyUnder(storage: KeyValueStore, path: string): readonly string[] {
  const prefix = fileKey(`${path}/`);
  const names: string[] = [];
  for (let i = 0; i < storage.length; i += 1) {
    const key = storage.key(i);
    const name = key == null ? null : directChildName(key, prefix);
    if (name !== null) names.push(name);
  }
  return names;
}

function listFiles({ storage, uri, path, marker }: DirCtx): readonly StoredFile[] {
  if (storage.getItem(marker) === null) throw new Error(`ENOENT: ${uri}`);
  return namesDirectlyUnder(storage, path).map((name) => fileHandle(storage, `${uri}/${name}`));
}

function dirMethods(ctx: DirCtx) {
  return {
    create: () => ctx.storage.setItem(ctx.marker, '1'),
    list: () => listFiles(ctx),
    openFile: (name: string) => fileHandle(ctx.storage, `${ctx.uri}/${name}`),
  };
}

function directoryHandle(storage: KeyValueStore, uri: string): StoredDirectory {
  const path = relativePath(uri);
  const ctx: DirCtx = { storage, uri, path, marker: dirMarkerKey(path) };
  return Object.assign(
    {
      uri,
      get exists() {
        return storage.getItem(ctx.marker) !== null;
      },
    },
    dirMethods(ctx),
  );
}

function createWebFileStore(storage: KeyValueStore): FileStore {
  return {
    openDirectory: (name) => directoryHandle(storage, `${ROOT}/${name}`),
    download: () => Promise.reject(new WebDownloadUnsupportedError()),
    availableBytes: () => CONSERVATIVE_AVAILABLE_BYTES,
  };
}

class InMemoryStore implements KeyValueStore {
  private readonly entries = new Map<string, string>();

  get length(): number {
    return this.entries.size;
  }

  getItem(key: string): string | null {
    return this.entries.get(key) ?? null;
  }

  setItem(key: string, value: string): void {
    this.entries.set(key, value);
  }

  removeItem(key: string): void {
    this.entries.delete(key);
  }

  key(index: number): string | undefined {
    return [...this.entries.keys()][index];
  }
}

function resolveBrowserOrFallbackStorage(): KeyValueStore {
  return browserStorage() ?? new InMemoryStore();
}

function onFirstUse(open: () => FileStore): () => FileStore {
  let store: FileStore | undefined;
  return () => {
    store ??= open();
    return store;
  };
}

export function openWebFileStore(): FileStore {
  const currentStore = onFirstUse(() => createWebFileStore(resolveBrowserOrFallbackStorage()));
  return {
    openDirectory: (name) => currentStore().openDirectory(name),
    download: (url, dest, signal) => currentStore().download(url, dest, signal),
    availableBytes: () => currentStore().availableBytes(),
  };
}
