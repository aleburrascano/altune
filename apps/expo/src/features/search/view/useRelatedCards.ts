import type { DetailRoute } from '@features/search/core/detailNavigation';
import { useOpenDetail } from '@features/search/view/useDetailNavigation';
import { useDetailEntity } from '@features/search/view/useDetailEntity';
import { useRelatedTracks } from '@features/search/view/useRelatedTracks';

export interface RelatedCardModel {
  key: string;
  title: string;
  subtitle: string | null;
  imageUrl: string | null;
  onPress: () => void;
}

export function useRelatedCards(detailRoute: DetailRoute): readonly RelatedCardModel[] {
  const parent = useDetailEntity();
  const openDetail = useOpenDetail(detailRoute);
  const { relatedTracks } = useRelatedTracks({ sources: parent.sources });
  return relatedTracks.map((track, index) => ({
    key: track.sources[0]?.external_id ?? String(index),
    title: track.title,
    subtitle: track.subtitle,
    imageUrl: track.image_url ?? null,
    onPress: () => openDetail({ ...track, image_url: track.image_url ?? parent.image_url }),
  }));
}
