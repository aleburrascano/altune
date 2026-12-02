export { DetailScreen } from '@features/detail/view/DetailScreen';
export { UnreleasedAllScreen } from '@features/detail/view/ArtistUnreleasedAll';
export { UnreleasedSearchHits } from '@features/detail/view/UnreleasedSearchHits';
export { DetailProvider } from '@features/detail/view/DetailProvider';
export type { DetailPlayer } from '@features/detail/view/DetailProvider';
export type { DetailQueue } from '@features/detail/core/queueTypes';
export { httpDetailPort } from '@features/detail/adapters/http/detailHttp';
export type { DetailPort } from '@features/detail/ports/ports';
export type {
  DetailAcquisition,
  RetryOptions as DetailRetryOptions,
  RetryRun as DetailRetryRun,
} from '@features/detail/core/acquisitionSlot';
