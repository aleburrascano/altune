import { topMatchOptions } from '@features/search/core/queries';
import { useSearchPorts } from '@features/search/view/SearchProvider';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import { failureKindOf } from '@shared/failure';
import { failureReason } from '@shared/ui';
import { useQuery } from '@tanstack/react-query';
import { useState } from 'react';
import { useNavigate } from 'react-router-dom';

interface TopMatchButtonProps {
  name: string;
}

export function TopMatchButton({ name }: TopMatchButtonProps) {
  const { search } = useSearchPorts();
  const navigate = useNavigate();
  const [missing, setMissing] = useState(false);
  const match = useQuery(topMatchOptions(search, name));

  async function open(): Promise<void> {
    setMissing(false);
    const found = await match.refetch();
    if (found.isError) return;
    if (found.data === null || found.data === undefined) setMissing(true);
    else void navigate(found.data);
  }

  return (
    <div className="grid gap-2">
      <ActionButton
        action="featuring.explore"
        className="button"
        disabled={match.isFetching}
        onAct={() => {
          void open();
        }}
      >
        {match.isFetching
          ? strings.library.featuring.searching.status
          : strings.library.featuring.explore.action({ name })}
      </ActionButton>
      {match.isError && (
        <p role="alert" className="alert">
          {strings.search.topMatch.failed({
            name,
            reason: failureReason(failureKindOf(match.error)),
          })}
        </p>
      )}
      {missing && (
        <p role="status" className="muted">
          {strings.search.topMatch.noMatch.empty({ name })}
        </p>
      )}
    </div>
  );
}
