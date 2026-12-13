import type { AccountFlows } from '@features/account/ports/accountFlows';
import { useSession } from '@shared/auth';
import type { ReactNode } from 'react';
import { createContext, useContext, useEffect, useMemo, useState } from 'react';

interface WeakPasswordMark {
  readonly weak: boolean;
  readonly setWeak: (weak: boolean) => void;
}

interface AccountContextValue {
  readonly flows: AccountFlows;
  readonly mark: WeakPasswordMark;
}

const AccountContext = createContext<AccountContextValue | null>(null);

interface AccountProviderProps {
  flows: AccountFlows;
  children: ReactNode;
}

export function AccountProvider({ flows, children }: AccountProviderProps) {
  const [weak, setWeak] = useState(false);
  const { status } = useSession();
  useEffect(() => {
    if (status !== 'signed-in') setWeak(false);
  }, [status]);
  const value = useMemo(() => ({ flows, mark: { weak, setWeak } }), [flows, weak]);
  return <AccountContext.Provider value={value}>{children}</AccountContext.Provider>;
}

function useAccountContext(): AccountContextValue {
  const value = useContext(AccountContext);
  if (value === null) throw new Error('useAccountFlows needs an AccountProvider above it');
  return value;
}

export function useAccountFlows(): AccountFlows {
  return useAccountContext().flows;
}

export function useWeakPasswordMark(): WeakPasswordMark {
  return useAccountContext().mark;
}
