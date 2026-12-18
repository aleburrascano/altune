import { useCallback, useState } from 'react';

export interface FailedAction {
  readonly key: string;
  readonly text: string;
}

export interface FailedActions {
  readonly failed: readonly FailedAction[];
  readonly remember: (key: string, text: string) => void;
  readonly forget: (key: string) => void;
}

const NONE: readonly FailedAction[] = [];

function without(list: readonly FailedAction[], key: string): readonly FailedAction[] {
  return list.filter((action) => action.key !== key);
}

export function useFailedActions(): FailedActions {
  const [failed, setFailed] = useState(NONE);
  const remember = useCallback((key: string, text: string) => {
    setFailed((list) => [...without(list, key), { key, text }]);
  }, []);
  const forget = useCallback((key: string) => {
    setFailed((list) => without(list, key));
  }, []);
  return { failed, remember, forget };
}
