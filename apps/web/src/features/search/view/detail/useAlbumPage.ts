import type { AlbumPage } from '@features/search/core/albumPage';
import type { HitSource } from '@features/search/core/hit';
import { albumPageOptions } from '@features/search/core/queries';
import type { DetailState } from '@features/search/view/detail/useDetailHit';
import { detailStateOf, useSourceInPath } from '@features/search/view/detail/useDetailHit';
import { useSearchPorts } from '@features/search/view/SearchProvider';
import { useAddressQuery } from '@features/search/view/searchBox/useAddressQuery';
import { searchPath } from '@shared/routes';
import { useQuery } from '@tanstack/react-query';

const ALBUM_PAGE_PROVIDER = 'youtube';
const NO_SOURCE: HitSource = { provider: '', externalId: '' };

export function useAlbumPage(): DetailState<AlbumPage> {
  const { detail } = useSearchPorts();
  const backTo = searchPath(useAddressQuery());
  const inPath = useSourceInPath();
  const source = inPath?.provider === ALBUM_PAGE_PROVIDER ? inPath : null;
  const page = useQuery({
    ...albumPageOptions(detail, source ?? NO_SOURCE),
    enabled: source !== null,
  });

  if (source === null) return { status: 'missing', backTo };
  return detailStateOf(page, source, backTo);
}
