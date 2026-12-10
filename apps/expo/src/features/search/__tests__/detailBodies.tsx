import type { ComponentProps, ReactElement } from 'react';

import type { DiscoveryResult, FeaturedArtist } from '@shared/catalog';
import { AlbumDetailBody as AlbumDetailBodyView } from '@features/search/view/album/DetailBody';
import { ArtistDetailBody as ArtistDetailBodyView } from '@features/search/view/artist/DetailBody';
import { RelatedTracksSection as RelatedTracksSectionView } from '@features/search/view/related/TracksSection';
import { TrackDetailBody as TrackDetailBodyView } from '@features/search/view/track/DetailBody';
import { DetailSubjectProvider } from '@features/search/view/detail/useEntity';

interface Subject {
  picked: DiscoveryResult;
  mbYear?: number;
  deezerFeatured?: readonly FeaturedArtist[];
}

const NO_FEATURED: readonly FeaturedArtist[] = [];

interface SubjectedProps extends Subject {
  children: ReactElement;
}

function Subjected({
  picked,
  mbYear = 0,
  deezerFeatured = NO_FEATURED,
  children,
}: SubjectedProps): ReactElement {
  return (
    <DetailSubjectProvider value={{ entity: picked, mbYear, deezerFeatured }}>
      {children}
    </DetailSubjectProvider>
  );
}

export function AlbumDetailBody({
  picked,
  mbYear,
  ...rest
}: ComponentProps<typeof AlbumDetailBodyView> & Subject): ReactElement {
  return (
    <Subjected picked={picked} {...(mbYear !== undefined && { mbYear })}>
      <AlbumDetailBodyView {...rest} />
    </Subjected>
  );
}

export function RelatedTracksSection({
  picked,
  ...rest
}: ComponentProps<typeof RelatedTracksSectionView> & Subject): ReactElement {
  return (
    <Subjected picked={picked}>
      <RelatedTracksSectionView {...rest} />
    </Subjected>
  );
}

export function ArtistDetailBody({
  picked,
  ...rest
}: ComponentProps<typeof ArtistDetailBodyView> & Subject): ReactElement {
  return (
    <Subjected picked={picked}>
      <ArtistDetailBodyView {...rest} />
    </Subjected>
  );
}

export function TrackDetailBody({
  picked,
  mbYear,
  deezerFeatured,
  ...rest
}: ComponentProps<typeof TrackDetailBodyView> & Subject): ReactElement {
  return (
    <Subjected
      picked={picked}
      {...(mbYear !== undefined && { mbYear })}
      {...(deezerFeatured !== undefined && { deezerFeatured })}
    >
      <TrackDetailBodyView {...rest} />
    </Subjected>
  );
}
