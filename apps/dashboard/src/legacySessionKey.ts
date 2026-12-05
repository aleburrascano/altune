export const sessionStorageKey = "overseer-auth-session";

const legacySessionStorageKey = "overseer-supabase-auth";

type KeyStorage = Pick<Storage, "getItem" | "setItem" | "removeItem">;

export function moveLegacySession(storage: KeyStorage): void {
  try {
    const legacy = storage.getItem(legacySessionStorageKey);
    if (legacy === null) return;
    if (storage.getItem(sessionStorageKey) === null) storage.setItem(sessionStorageKey, legacy);
    storage.removeItem(legacySessionStorageKey);
  } catch (error) {
    console.warn("[auth] moving the stored session to its new key failed", error);
  }
}
