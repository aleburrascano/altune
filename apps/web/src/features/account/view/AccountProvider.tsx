import type { AccountFlows } from '@features/account/ports/accountFlows';
import type { ReactNode } from 'react';
import { createContext, useContext } from 'react';

const AccountContext = createContext<AccountFlows | null>(null);

interface AccountProviderProps {
  flows: AccountFlows;
  children: ReactNode;
}

export function AccountProvider({ flows, children }: AccountProviderProps) {
  return <AccountContext.Provider value={flows}>{children}</AccountContext.Provider>;
}

export function useAccountFlows(): AccountFlows {
  const flows = useContext(AccountContext);
  if (flows === null) throw new Error('useAccountFlows needs an AccountProvider above it');
  return flows;
}
