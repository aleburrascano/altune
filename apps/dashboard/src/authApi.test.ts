import { createAuthApi } from "./authApi";

const KEY = "session";
const HOUR_S = 3600;
const START_MS = 1_800_000_000_000;

function sessionBody(userId: string, lifetimeS = HOUR_S) {
  return {
    access_token: `access-${userId}`,
    refresh_token: `refresh-${userId}`,
    expires_in: lifetimeS,
    user: { id: userId, email: `${userId}@altune.test` },
  };
}

function reply(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), { status });
}

function setup(answer: (url: string) => Response | Promise<Response>) {
  const items = new Map<string, string>();
  const calls: { url: string; init: RequestInit | undefined }[] = [];
  const api = createAuthApi({
    url: "https://fixture.altune.test",
    storageKey: KEY,
    storage: {
      getItem: (key) => items.get(key) ?? null,
      setItem: (key, value) => void items.set(key, value),
      removeItem: (key) => void items.delete(key),
    },
    fetch: (input, init) => {
      calls.push({ url: String(input), init });
      return Promise.resolve(answer(String(input)));
    },
    nowMs: () => START_MS,
  });
  const events: string[] = [];
  api.onAuthStateChange((event) => events.push(event));
  return { api, items, calls, events };
}

function seed(items: Map<string, string>, userId: string, expiresInS: number): void {
  const session = { ...sessionBody(userId), expires_at: START_MS / 1000 + expiresInS };
  items.set(KEY, JSON.stringify(session));
}

describe("signInWithPassword", () => {
  it("posts the credentials and keeps the session", async () => {
    const { api, items, calls, events } = setup(() => reply(200, sessionBody("u1")));

    const { error } = await api.signInWithPassword({ email: "o@altune.test", password: "pw" });

    expect(error).toBeNull();
    expect(calls[0]?.url).toBe("https://fixture.altune.test/auth/v1/token?grant_type=password");
    expect(calls[0]?.init?.body).toBe(JSON.stringify({ email: "o@altune.test", password: "pw" }));
    expect(items.has(KEY)).toBe(true);
    expect(events).toEqual(["SIGNED_IN"]);
  });

  it("returns the server's message when the password is refused", async () => {
    const { api, items } = setup(() => reply(400, { msg: "Invalid login credentials" }));

    const { error } = await api.signInWithPassword({ email: "o@altune.test", password: "bad" });

    expect(error?.message).toBe("Invalid login credentials");
    expect(items.size).toBe(0);
  });

  it("returns a generic message when the refusal has no body", async () => {
    const { api } = setup(() => new Response("", { status: 500 }));

    const { error } = await api.signInWithPassword({ email: "o@altune.test", password: "pw" });

    expect(error?.message).toBe("sign-in refused (HTTP 500)");
  });

  it("reports an unreachable server", async () => {
    const { api } = setup(() => Promise.reject(new TypeError("offline")));

    const { error } = await api.signInWithPassword({ email: "o@altune.test", password: "pw" });

    expect(error?.message).toBe("the auth server could not be reached");
  });

  it("reports an unreadable session", async () => {
    const { api } = setup(() => reply(200, { nothing: true }));

    const { error } = await api.signInWithPassword({ email: "o@altune.test", password: "pw" });

    expect(error?.message).toBe("unreadable reply");
  });
});

describe("getSession and refreshSession", () => {
  it("returns a fresh stored session without a request", async () => {
    const { api, items, calls } = setup(() => reply(500, {}));
    seed(items, "u2", HOUR_S);

    const { data } = await api.getSession();

    expect(data.session?.user.id).toBe("u2");
    expect(calls).toHaveLength(0);
  });

  it("returns no session when nothing is stored or the stored value is unreadable", async () => {
    const { api, items } = setup(() => reply(500, {}));
    expect((await api.getSession()).data.session).toBeNull();
    items.set(KEY, "not json");

    expect((await api.getSession()).data.session).toBeNull();
  });

  it("renews an expiring session once for callers that ask together", async () => {
    const { api, items, calls, events } = setup(() => reply(200, sessionBody("u3-renewed")));
    seed(items, "u3", 30);

    const [first, second] = await Promise.all([api.getSession(), api.getSession()]);

    expect(first.data.session?.user.id).toBe("u3-renewed");
    expect(second.data.session?.user.id).toBe("u3-renewed");
    expect(calls).toHaveLength(1);
    expect(calls[0]?.url).toContain("grant_type=refresh_token");
    expect(events).toEqual(["TOKEN_REFRESHED"]);
  });

  it("signs out when the refresh token is refused for good", async () => {
    const { api, items, events } = setup(() => reply(400, { msg: "Invalid Refresh Token" }));
    seed(items, "u4", 30);

    const { data, error } = await api.refreshSession();

    expect(data.session).toBeNull();
    expect(error?.message).toBe("Invalid Refresh Token");
    expect(items.size).toBe(0);
    expect(events).toEqual(["SIGNED_OUT"]);
  });

  it.each([503, 429, 408])("keeps the session when the refresh answers %i", async (status) => {
    const { api, items } = setup(() => reply(status, {}));
    seed(items, "u5", 30);

    const { error } = await api.refreshSession();

    expect(error).not.toBeNull();
    expect(items.has(KEY)).toBe(true);
  });

  it("keeps the session and reports when the network is down", async () => {
    const { api, items } = setup(() => Promise.reject(new TypeError("offline")));
    seed(items, "u5", 30);

    const { error } = await api.refreshSession();

    expect(error?.message).toBe("the auth server could not be reached");
    expect(items.has(KEY)).toBe(true);
  });

  it("reports an unreadable renewal", async () => {
    const { api, items } = setup(() => reply(200, {}));
    seed(items, "u5", 30);

    const { error } = await api.refreshSession();

    expect(error?.message).toBe("unreadable reply");
  });

  it("reports that there is no session to refresh", async () => {
    const { api } = setup(() => reply(200, {}));

    const { error } = await api.refreshSession();

    expect(error?.message).toBe("no session");
  });
});

describe("signOut", () => {
  it("ends the session on the server with the access token and removes it here", async () => {
    const { api, items, calls, events } = setup(() => new Response(null, { status: 204 }));
    seed(items, "u6", HOUR_S);

    await api.signOut();

    expect(calls[0]?.url).toBe("https://fixture.altune.test/auth/v1/logout?scope=global");
    expect(calls[0]?.init?.headers).toMatchObject({ Authorization: "Bearer access-u6" });
    expect(items.size).toBe(0);
    expect(events).toEqual(["SIGNED_OUT"]);
  });

  it("removes the session here even when the server cannot be reached", async () => {
    const { api, items } = setup(() => Promise.reject(new TypeError("offline")));
    seed(items, "u6", HOUR_S);

    await api.signOut();

    expect(items.size).toBe(0);
  });

  it("stops telling a listener that unsubscribed", async () => {
    const { api } = setup(() => reply(200, sessionBody("u7")));
    const heard: string[] = [];
    const { unsubscribe } = api.onAuthStateChange((event) => heard.push(event));
    unsubscribe();

    await api.signInWithPassword({ email: "o@altune.test", password: "pw" });

    expect(heard).toEqual([]);
  });
});
