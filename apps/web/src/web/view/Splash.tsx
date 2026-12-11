import { strings } from '@generated/strings';

export function Splash() {
  return (
    <main className="mx-auto w-full max-w-sm p-4" aria-busy="true">
      <p role="status">{strings.app.splash.status}</p>
    </main>
  );
}
