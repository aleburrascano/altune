import type {
  AuthChangeEvent,
  AuthChangeListener,
  AuthSession,
  AuthSource,
  Credentials,
  CurrentSession,
  SignInReply,
  SignOutReply,
} from '@shared/auth';

export interface FakeAuthSourceScript {
  readonly session?: Promise<CurrentSession>;
  readonly signIn?: (credentials: Credentials) => Promise<SignInReply>;
  readonly signOut?: () => Promise<SignOutReply>;
}

export interface FakeAuthSource {
  readonly source: AuthSource;
  readonly signIns: Credentials[];
  signOutCount(): number;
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

export function fakeAuthSource(script: FakeAuthSourceScript = {}): FakeAuthSource {
  const signIns: Credentials[] = [];
  const listeners = new Set<AuthChangeListener>();
  let signOuts = 0;
  return {
    signIns,
    signOutCount: () => signOuts,
    listenerCount: () => listeners.size,
    emit: (event, session) => {
      listeners.forEach((listener) => {
        listener(event, session);
      });
    },
    source: {
      getSession: () => script.session ?? signedOutRead(),
      signInWithPassword: (credentials) => {
        signIns.push(credentials);
        return (
          script.signIn ?? (() => Promise.resolve<SignInReply>({ ok: false, reason: 'unknown' }))
        )(credentials);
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
