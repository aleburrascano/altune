import { Outlet } from 'react-router-dom';
import { SignOutButton } from '@features/account';

interface AppFrameProps {
  email: string | undefined;
}

export function AppFrame({ email }: AppFrameProps) {
  return (
    <>
      <header className="flex flex-wrap items-center justify-between gap-2 border-b border-current p-4">
        <span className="text-lg font-semibold">Altune</span>
        <div className="flex flex-wrap items-center gap-2">
          {email !== undefined && <span>{email}</span>}
          <SignOutButton />
        </div>
      </header>
      <main className="mx-auto w-full max-w-3xl p-4">
        <Outlet />
      </main>
    </>
  );
}
