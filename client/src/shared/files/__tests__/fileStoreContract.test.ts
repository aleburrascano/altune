import { type FileStore } from '@shared/files';
import { createMemoryFileStore } from '@testing/fakes/files/inMemoryFileStore';

import { nativeFileStore } from '@shared/files/adapters/storage/nativeFileStore';

import {
  WEB_DOWNLOAD_UNSUPPORTED,
  fakeLocalStorage,
  webFileStoreOver,
} from '@shared/files/__tests__/webStorage';

type DownloadProgress = { bytesWritten: number; totalBytes: number };

const {
  __fs,
}: {
  __fs: { reportNextDownloadProgress(...progress: DownloadProgress[]): void };
} = require('expo-file-system');

describe.each<[string, () => FileStore]>([
  ['nativeFileStore', () => nativeFileStore],
  ['createMemoryFileStore', createMemoryFileStore],
  ['webFileStore', () => webFileStoreOver(fakeLocalStorage())],
])('%s satisfies the FileStore contract', (_name, makeStore) => {
  let store: FileStore;

  beforeEach(() => {
    store = makeStore();
  });

  it('opens a directory without creating it, and create() makes it exist', () => {
    const dir = store.openDirectory('contract');

    expect(dir.exists).toBe(false);
    dir.create();
    expect(dir.exists).toBe(true);
    expect(store.openDirectory('contract').exists).toBe(true);
  });

  it('list() throws for a directory that does not exist', () => {
    expect(() => store.openDirectory('missing').list()).toThrow();
  });

  it('opens a file without creating it; write, read, size and delete round-trip', () => {
    const dir = store.openDirectory('contract');
    dir.create();
    const file = dir.openFile('a.json');

    expect(file.uri).toBe(`${dir.uri}/a.json`);
    expect(file.exists).toBe(false);
    expect(file.size).toBeNull();
    expect(() => file.textSync()).toThrow();

    file.write('hello');
    expect(file.exists).toBe(true);
    expect(file.size).toBe(5);
    expect(dir.openFile('a.json').textSync()).toBe('hello');

    file.write('replaced');
    expect(file.textSync()).toBe('replaced');

    file.delete();
    expect(file.exists).toBe(false);
    expect(file.size).toBeNull();
  });

  it('moveTo() renames a file onto another, replacing what was there', () => {
    const dir = store.openDirectory('contract');
    dir.create();
    const temp = dir.openFile('a.json.tmp');
    temp.write('new');
    dir.openFile('a.json').write('old');

    temp.moveTo(dir.openFile('a.json'));

    expect(dir.openFile('a.json').textSync()).toBe('new');
    expect(dir.openFile('a.json.tmp').exists).toBe(false);
  });

  it('moveTo() onto a file that does not exist yet creates it', () => {
    const dir = store.openDirectory('contract');
    dir.create();
    dir.openFile('a.json.tmp').write('new');

    dir.openFile('a.json.tmp').moveTo(dir.openFile('a.json'));

    expect(dir.openFile('a.json').textSync()).toBe('new');
  });

  it('moveTo() throws for a source file that does not exist', () => {
    const dir = store.openDirectory('contract');
    dir.create();

    expect(() => dir.openFile('missing').moveTo(dir.openFile('a.json'))).toThrow();
  });

  it('list() returns only the files directly inside the directory', () => {
    const dir = store.openDirectory('contract');
    dir.create();
    dir.openFile('a.mp3').write('a');
    dir.openFile('b.mp3').write('b');
    const other = store.openDirectory('contract-other');
    other.create();
    other.openFile('c.mp3').write('c');
    const nested = store.openDirectory('contract/nested');
    nested.create();
    nested.openFile('d.mp3').write('d');

    expect(
      dir
        .list()
        .map((f) => f.uri)
        .sort(),
    ).toEqual([`${dir.uri}/a.mp3`, `${dir.uri}/b.mp3`]);
  });

  it('availableBytes() reports a non-negative byte count', () => {
    const bytes = store.availableBytes();

    expect(Number.isFinite(bytes)).toBe(true);
    expect(bytes).toBeGreaterThanOrEqual(0);
  });
});

describe.each<[string, () => FileStore]>([
  ['nativeFileStore', () => nativeFileStore],
  ['createMemoryFileStore', createMemoryFileStore],
])('%s download() actually downloads', (_name, makeStore) => {
  let store: FileStore;

  beforeEach(() => {
    store = makeStore();
  });

  it('download() writes into the destination file and resolves to its uri', async () => {
    const dir = store.openDirectory('contract');
    dir.create();
    const dest = dir.openFile('t1.mp3');

    await expect(
      store.download('https://cdn.example.com/t1.mp3', dest, new AbortController().signal),
    ).resolves.toBe(dest.uri);
    expect(dest.exists).toBe(true);
  });

  it('download() rejects without writing when its signal is already aborted', async () => {
    const dir = store.openDirectory('contract');
    dir.create();
    const dest = dir.openFile('t1.mp3');
    const controller = new AbortController();
    controller.abort();

    await expect(
      store.download('https://cdn.example.com/t1.mp3', dest, controller.signal),
    ).rejects.toThrow();
    expect(dest.exists).toBe(false);
  });
});

describe('webFileStore download() is unsupported', () => {
  it('download() rejects with WebDownloadUnsupportedError and writes nothing', async () => {
    const store = webFileStoreOver(fakeLocalStorage());
    const dir = store.openDirectory('contract');
    dir.create();
    const dest = dir.openFile('t1.mp3');

    await expect(
      store.download('https://cdn.example.com/t1.mp3', dest, new AbortController().signal),
    ).rejects.toMatchObject(WEB_DOWNLOAD_UNSUPPORTED);
    expect(dest.exists).toBe(false);
  });
});

describe('nativeFileStore download() progress', () => {
  it('download() relays the platform progress events to the caller', async () => {
    __fs.reportNextDownloadProgress({ bytesWritten: 5, totalBytes: 10 });
    const dir = nativeFileStore.openDirectory('progress');
    dir.create();
    const seen: DownloadProgress[] = [];

    await nativeFileStore.download(
      'https://cdn.example.com/t1.mp3',
      dir.openFile('t1.mp3'),
      new AbortController().signal,
      (progress) => seen.push(progress),
    );

    expect(seen).toEqual([{ bytesWritten: 5, totalBytes: 10 }]);
  });

  it('download() without a progress listener still downloads', async () => {
    __fs.reportNextDownloadProgress({ bytesWritten: 5, totalBytes: 10 });
    const dir = nativeFileStore.openDirectory('progress');
    dir.create();
    const dest = dir.openFile('t1.mp3');

    await nativeFileStore.download(
      'https://cdn.example.com/t1.mp3',
      dest,
      new AbortController().signal,
    );

    expect(dest.exists).toBe(true);
  });
});
