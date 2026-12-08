import type { ReactNode } from 'react';

interface AuthPageProps {
  children: ReactNode;
}

export function AuthPage({ children }: AuthPageProps) {
  return <main className="mx-auto grid w-full max-w-sm gap-4 p-4">{children}</main>;
}
