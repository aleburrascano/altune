import { afterEach, describe, expect, it } from 'vitest';
import { createAuthStorage } from '@shared/auth/adapters/storage/authStorage';
import { MapStorage } from '@testing/mapStorage';

const KEY = 'altune-auth-session-altune-signed-out';

afterEach(() => {
  window.localStorage.clear();
});

describe('createAuthStorage over the browser', () => {
  it('keeps a value in localStorage and reads it back', async () => {
    const storage = createAuthStorage();

    await storage.setItem(KEY, '1');

    expect(window.localStorage.getItem(KEY)).toBe('1');
    expect(await storage.getItem(KEY)).toBe('1');
  });

  it('reads nothing for a key it never held', async () => {
    expect(await createAuthStorage().getItem(KEY)).toBeNull();
  });

  it('removes a value', async () => {
    const storage = createAuthStorage();
    await storage.setItem(KEY, '1');

    await storage.removeItem(KEY);

    expect(window.localStorage.getItem(KEY)).toBeNull();
    expect(await storage.getItem(KEY)).toBeNull();
  });
});

describe('createAuthStorage when the browser refuses', () => {
  it('keeps the value for this page when a write fails, so a sign-out still sticks', async () => {
    const storage = createAuthStorage(() => new MapStorage({ failWrites: true }));

    await storage.setItem(KEY, '1');

    expect(await storage.getItem(KEY)).toBe('1');
  });

  it('forgets the in-page copy on remove even when the browser refuses the remove', async () => {
    const storage = createAuthStorage(
      () => new MapStorage({ failWrites: true, failRemoves: true }),
    );
    await storage.setItem(KEY, '1');

    await storage.removeItem(KEY);

    expect(await storage.getItem(KEY)).toBeNull();
  });

  it('reads nothing when a read fails', async () => {
    const storage = createAuthStorage(() => new MapStorage({ failReads: true }));

    expect(await storage.getItem(KEY)).toBeNull();
  });

  it('works from memory alone when there is no storage at all', async () => {
    const storage = createAuthStorage(() => undefined);

    await storage.setItem(KEY, '1');
    expect(await storage.getItem(KEY)).toBe('1');

    await storage.removeItem(KEY);
    expect(await storage.getItem(KEY)).toBeNull();
  });
});
