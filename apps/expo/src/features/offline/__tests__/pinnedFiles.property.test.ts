import fc from 'fast-check';
import { asTrackId } from '@shared/catalog';
import { deviceFileStore } from '@shared/files';
import { createMemoryFileStore } from '@testing/fakes/files/inMemoryFileStore';
import { createPinnedFiles } from '@features/offline/adapters/storage/pinnedFiles';

const { deleteAllPinned, downloadPinned, setPinnedFileStore } = createPinnedFiles(deviceFileStore);

const PINNED_T1 = 'memory://document/offline-audio/t1';

describe('law: a pinned file always takes a non-empty extension beginning with a dot', () => {
  beforeEach(() => {
    setPinnedFileStore(createMemoryFileStore());
  });

  afterEach(() => {
    setPinnedFileStore();
  });

  it('holds for any url', async () => {
    await fc.assert(
      fc.asyncProperty(fc.string(), async (url) => {
        const uri = await downloadPinned(asTrackId('t1'), url);
        deleteAllPinned();
        const ext = uri.slice(PINNED_T1.length);

        expect(ext.length).toBeGreaterThan(0);
        expect(ext.startsWith('.')).toBe(true);
      }),
    );
  });
});
