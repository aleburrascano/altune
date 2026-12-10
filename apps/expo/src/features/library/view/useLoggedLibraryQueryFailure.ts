import { useEffect } from 'react';
import type { LibrarySort } from '@features/library/core/library/groups';
import { failureLogFields } from '@features/library/core/errors';
import { useLibraryPort } from '@features/library/view/library/Provider';
import type { LibraryChip } from '@features/library/core/library/view';

type LibraryQueryChip = LibraryChip;

interface LibraryQueryContext {
  chip: LibraryQueryChip;
  sort?: LibrarySort;
  isSearching: boolean;
}

export function useLoggedLibraryQueryFailure(
  error: Error | null,
  { chip, sort, isSearching }: LibraryQueryContext,
): void {
  const { warn } = useLibraryPort();
  useEffect(() => {
    if (error === null) {
      return;
    }
    warn(`[library] ${chip} query failed`, {
      sort,
      isSearching,
      ...failureLogFields(error),
    });
  }, [warn, error, chip, sort, isSearching]);
}
