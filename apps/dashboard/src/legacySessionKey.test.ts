import { moveLegacySession, sessionStorageKey } from "./legacySessionKey";

function held(initial: Record<string, string>) {
  const items = new Map(Object.entries(initial));
  return {
    items,
    storage: {
      getItem: (key: string) => items.get(key) ?? null,
      setItem: (key: string, value: string) => void items.set(key, value),
      removeItem: (key: string) => void items.delete(key),
    },
  };
}

describe("moveLegacySession", () => {
  it("moves the session the owner already holds to the new key, so nobody is signed out", () => {
    const { items, storage } = held({ "overseer-supabase-auth": "stored-session" });

    moveLegacySession(storage);

    expect(items.get(sessionStorageKey)).toBe("stored-session");
    expect(items.has("overseer-supabase-auth")).toBe(false);
  });

  it("keeps the new session and still deletes the old key when both exist", () => {
    const { items, storage } = held({
      "overseer-supabase-auth": "old",
      [sessionStorageKey]: "new",
    });

    moveLegacySession(storage);

    expect([...items.entries()]).toEqual([[sessionStorageKey, "new"]]);
  });

  it("warns and carries on when the storage cannot be read", () => {
    const warn = vi.spyOn(console, "warn").mockImplementation(() => undefined);
    const storage = {
      getItem: () => {
        throw new Error("storage blocked");
      },
      setItem: () => undefined,
      removeItem: () => undefined,
    };

    expect(() => moveLegacySession(storage)).not.toThrow();
    expect(warn).toHaveBeenCalledTimes(1);
    warn.mockRestore();
  });

  it("does nothing when there is no old key", () => {
    const { items, storage } = held({ unrelated: "value" });

    moveLegacySession(storage);

    expect([...items.keys()]).toEqual(["unrelated"]);
  });
});
