import type {
  AuthChangeEvent,
  AuthChangeListener,
  AuthSession,
  AuthSource,
  Credentials,
  CurrentSession,
  LinkReply,
  LinkRequest,
  OAuthProvider,
  PasswordUpdateReply,
  SignInReply,
  SignOutReply,
  SignUpReply,
  TransientReply,
} from '@shared/auth';

export interface FakeAuthSourceScript {
  readonly session?: Promise<CurrentSession>;
  readonly signIn?: (credentials: Credentials) => Promise<SignInReply>;
  readonly signOut?: () => Promise<SignOutReply>;
  readonly signUp?: (credentials: Credentials) => Promise<SignUpReply>;
  readonly reset?: (email: string) => Promise<TransientReply>;
  readonly updatePassword?: (password: string) => Promise<PasswordUpdateReply>;
  readonly revokeOthers?: () => Promise<SignOutReply>;
  readonly oauth?: (provider: OAuthProvider) => Promise<TransientReply>;
  readonly exchange?: (code: string) => Promise<LinkReply>;
  readonly verify?: (request: LinkRequest) => Promise<LinkReply>;
}

export interface FakeAuthSource {
  readonly source: AuthSource;
  readonly signIns: Credentials[];
  readonly signUps: Credentials[];
  readonly resets: string[];
  readonly updates: string[];
  readonly oauths: OAuthProvider[];
  readonly exchanges: string[];
  readonly verifies: LinkRequest[];
  signOutCount(): number;
  revokeCount(): number;
  listenerCount(): number;
  emit(event: AuthChangeEvent, session: AuthSession | null): void;
}

export interface Deferred<T> {
  readonly promise: Promise<T>;
  resolve(value: T): void;
}

export function deferred<T>(): Deferred<T> {
  const settlers: ((value: T) => void)[] = [];
  const promise = new Promise<T>((settle) => {
    settlers.push(settle);
  });
  function resolve(value: T): void {
    settlers.forEach((settle) => {
      settle(value);
    });
  }
  return { promise, resolve };
}

export function signedOutRead(): Promise<CurrentSession> {
  return Promise.resolve({ session: null, error: null });
}

function recorded<A, R>(
  into: A[],
  handler: ((arg: A) => Promise<R>) | undefined,
  otherwise: R,
): (arg: A) => Promise<R> {
  return (arg) => {
    into.push(arg);
    return (handler ?? (() => Promise.resolve(otherwise)))(arg);
  };
}

export function fakeAuthSource(script: FakeAuthSourceScript = {}): FakeAuthSource {
  const signIns: Credentials[] = [];
  const signUps: Credentials[] = [];
  const resets: string[] = [];
  const updates: string[] = [];
  const oauths: OAuthProvider[] = [];
  const exchanges: string[] = [];
  const verifies: LinkRequest[] = [];
  const listeners = new Set<AuthChangeListener>();
  let signOuts = 0;
  let revokes = 0;
  return {
    signIns,
    signUps,
    resets,
    updates,
    oauths,
    exchanges,
    verifies,
    signOutCount: () => signOuts,
    revokeCount: () => revokes,
    listenerCount: () => listeners.size,
    emit: (event, session) => {
      listeners.forEach((listener) => {
        listener(event, session);
      });
    },
    source: {
      getSession: () => script.session ?? signedOutRead(),
      signInWithPassword: recorded<Credentials, SignInReply>(signIns, script.signIn, {
        ok: false,
        reason: 'unknown',
      }),
      signUp: recorded<Credentials, SignUpReply>(signUps, script.signUp, {
        ok: false,
        reason: 'unknown',
      }),
      requestPasswordReset: recorded<string, TransientReply>(resets, script.reset, {
        ok: false,
        reason: 'unknown',
      }),
      updatePassword: recorded<string, PasswordUpdateReply>(updates, script.updatePassword, {
        ok: false,
        reason: 'unknown',
      }),
      startOAuth: recorded<OAuthProvider, TransientReply>(oauths, script.oauth, { ok: true }),
      exchangeCode: recorded<string, LinkReply>(exchanges, script.exchange, {
        ok: false,
        reason: 'unknown',
      }),
      verifyLink: recorded<LinkRequest, LinkReply>(verifies, script.verify, {
        ok: false,
        reason: 'unknown',
      }),
      signOutOtherSessions: () => {
        revokes += 1;
        return (script.revokeOthers ?? (() => Promise.resolve({ error: null })))();
      },
      signOut: () => {
        signOuts += 1;
        return (script.signOut ?? (() => Promise.resolve({ error: null })))();
      },
      onAuthStateChange: (listener) => {
        listeners.add(listener);
        return () => {
          listeners.delete(listener);
        };
      },
    },
  };
}
