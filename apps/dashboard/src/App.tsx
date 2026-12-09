import { useEffect, useState } from "react";
import type { AuthApi, AuthSession } from "./authApi";
import { loadConfig } from "./config";
import { createAuthClient } from "./auth";
import { Login } from "./components/Login";
import { Dashboard } from "./components/Dashboard";

type Boot =
  | { phase: "loading" }
  | { phase: "error"; message: string }
  | { phase: "ready"; auth: AuthApi };

export function App() {
  const [boot, setBoot] = useState<Boot>({ phase: "loading" });
  const [session, setSession] = useState<AuthSession | null>(null);

  useEffect(() => {
    let active = true;
    (async () => {
      try {
        const cfg = await loadConfig();
        const auth = createAuthClient(cfg);
        const { data } = await auth.getSession();
        if (!active) return;
        setSession(data.session);
        auth.onAuthStateChange((_event, s) => setSession(s));
        setBoot({ phase: "ready", auth });
      } catch (err) {
        if (active) setBoot({ phase: "error", message: String(err) });
      }
    })();
    return () => {
      active = false;
    };
  }, []);

  if (boot.phase === "loading") {
    return (
      <div className="login-screen">
        <p className="empty">Loading…</p>
      </div>
    );
  }
  if (boot.phase === "error") {
    return (
      <div className="login-screen">
        <div className="login-card">
          <div className="brand">
            <span className="brand-mark">◆</span>
            <span className="brand-name">Overseer</span>
          </div>
          <p className="login-error">Configuration unavailable: {boot.message}</p>
        </div>
      </div>
    );
  }

  const { auth } = boot;
  if (!session) {
    return <Login auth={auth} />;
  }
  return (
    <Dashboard
      auth={auth}
      ownerEmail={session.user.email ?? "owner"}
      onSignOut={() => void auth.signOut()}
    />
  );
}
