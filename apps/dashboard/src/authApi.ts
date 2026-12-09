export interface AuthUser {
  id: string;
  email?: string;
}

export interface AuthSession {
  access_token: string;
  refresh_token: string;
  expires_at: number;
  user: AuthUser;
}

export interface AuthFailure {
  message: string;
}

type AuthEvent = "SIGNED_IN" | "SIGNED_OUT" | "TOKEN_REFRESHED";

type AuthListener = (event: AuthEvent, session: AuthSession | null) => void;

export interface AuthApi {
  signInWithPassword(credentials: {
    email: string;
    password: string;
  }): Promise<{ error: AuthFailure | null }>;
  getSession(): Promise<{ data: { session: AuthSession | null } }>;
  refreshSession(): Promise<{ data: { session: AuthSession | null }; error: AuthFailure | null }>;
  onAuthStateChange(listener: AuthListener): { unsubscribe(): void };
  signOut(): Promise<void>;
}

export interface AuthApiParts {
  url: string;
  storageKey: string;
  storage: Pick<Storage, "getItem" | "setItem" | "removeItem">;
  fetch: typeof fetch;
  nowMs: () => number;
}

const EXPIRY_MARGIN_S = 90;
const MS_PER_SECOND = 1000;

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null;
}

function text(source: Record<string, unknown>, name: string): string | undefined {
  const value = source[name];
  return typeof value === "string" && value !== "" ? value : undefined;
}

function readUser(value: unknown): AuthUser | null {
  if (!isRecord(value)) return null;
  const id = text(value, "id");
  if (id === undefined) return null;
  const email = text(value, "email");
  return email === undefined ? { id } : { id, email };
}

function readSession(value: unknown, nowMs: () => number): AuthSession | null {
  if (!isRecord(value)) return null;
  const access = text(value, "access_token");
  const refresh = text(value, "refresh_token");
  const user = readUser(value.user);
  if (access === undefined || refresh === undefined || user === null) return null;
  const lifetime = typeof value.expires_in === "number" ? value.expires_in : 0;
  const expiresAt =
    typeof value.expires_at === "number"
      ? value.expires_at
      : Math.floor(nowMs() / MS_PER_SECOND) + lifetime;
  return { access_token: access, refresh_token: refresh, expires_at: expiresAt, user };
}

async function failureOf(response: Response): Promise<AuthFailure> {
  try {
    const body: unknown = await response.json();
    const message = isRecord(body)
      ? (text(body, "msg") ?? text(body, "error_description"))
      : undefined;
    return { message: message ?? `sign-in refused (HTTP ${response.status})` };
  } catch {
    return { message: `sign-in refused (HTTP ${response.status})` };
  }
}

export function createAuthApi(parts: AuthApiParts): AuthApi {
  const listeners = new Set<AuthListener>();
  let refreshing: Promise<{
    data: { session: AuthSession | null };
    error: AuthFailure | null;
  }> | null = null;

  function announce(event: AuthEvent, session: AuthSession | null): void {
    for (const listener of listeners) listener(event, session);
  }

  function stored(): AuthSession | null {
    const raw = parts.storage.getItem(parts.storageKey);
    if (raw === null) return null;
    try {
      return readSession(JSON.parse(raw), parts.nowMs);
    } catch {
      return null;
    }
  }

  function keep(session: AuthSession, event: AuthEvent): void {
    parts.storage.setItem(parts.storageKey, JSON.stringify(session));
    announce(event, session);
  }

  function refusedForGood(status: number): boolean {
    return status < 500 && status !== 429 && status !== 408;
  }

  function drop(): void {
    parts.storage.removeItem(parts.storageKey);
    announce("SIGNED_OUT", null);
  }

  async function post(
    path: string,
    query: string,
    body: object,
    token?: string,
  ): Promise<Response> {
    const headers: Record<string, string> = { "Content-Type": "application/json" };
    if (token !== undefined) headers.Authorization = `Bearer ${token}`;
    return parts.fetch(`${parts.url}/auth/v1${path}${query}`, {
      method: "POST",
      headers,
      body: JSON.stringify(body),
    });
  }

  async function exchange(refreshToken: string) {
    try {
      const response = await post("/token", "?grant_type=refresh_token", {
        refresh_token: refreshToken,
      });
      if (!response.ok) {
        if (refusedForGood(response.status)) drop();
        return { data: { session: null }, error: await failureOf(response) };
      }
      const session = readSession(await response.json(), parts.nowMs);
      if (session === null)
        return { data: { session: null }, error: { message: "unreadable reply" } };
      keep(session, "TOKEN_REFRESHED");
      return { data: { session }, error: null };
    } catch {
      return {
        data: { session: null },
        error: { message: "the auth server could not be reached" },
      };
    }
  }

  function refreshWith(refreshToken: string) {
    refreshing ??= exchange(refreshToken).finally(() => {
      refreshing = null;
    });
    return refreshing;
  }

  return {
    async signInWithPassword({ email, password }) {
      try {
        const response = await post("/token", "?grant_type=password", { email, password });
        if (!response.ok) return { error: await failureOf(response) };
        const session = readSession(await response.json(), parts.nowMs);
        if (session === null) return { error: { message: "unreadable reply" } };
        keep(session, "SIGNED_IN");
        return { error: null };
      } catch {
        return { error: { message: "the auth server could not be reached" } };
      }
    },

    async getSession() {
      const session = stored();
      if (session === null) return { data: { session: null } };
      if (session.expires_at - EXPIRY_MARGIN_S > Math.floor(parts.nowMs() / MS_PER_SECOND)) {
        return { data: { session } };
      }
      const { data } = await refreshWith(session.refresh_token);
      return { data };
    },

    async refreshSession() {
      const session = stored();
      if (session === null) return { data: { session: null }, error: { message: "no session" } };
      return refreshWith(session.refresh_token);
    },

    onAuthStateChange(listener) {
      listeners.add(listener);
      return { unsubscribe: () => void listeners.delete(listener) };
    },

    async signOut() {
      const session = stored();
      if (session !== null) {
        await post("/logout", "?scope=global", {}, session.access_token).catch(() => undefined);
      }
      drop();
    },
  };
}
