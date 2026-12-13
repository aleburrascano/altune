import { strings } from '@generated/strings';
import type { ReactNode } from 'react';

interface AuthPageProps {
  children: ReactNode;
}

export function AuthPage({ children }: AuthPageProps) {
  return (
    <div className="auth-root">
      <main className="auth-main">
        <div className="auth-card stack">{children}</div>
      </main>
      <aside className="auth-brand" aria-label={strings.account.brand.label}>
        <p className="auth-wordmark">{strings.app.frame.brand.title}</p>
        <p className="auth-claim">{strings.account.brand.claim.title}</p>
        <p className="auth-sub">{strings.account.brand.pitch.body}</p>
      </aside>
    </div>
  );
}
