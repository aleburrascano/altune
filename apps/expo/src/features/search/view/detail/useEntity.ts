import { createContext, use } from 'react';

import type { DiscoveryResult, FeaturedArtist } from '@shared/catalog';

export interface DetailSubject {
  entity: DiscoveryResult;
  mbYear: number;
  deezerFeatured: readonly FeaturedArtist[];
}

const DetailSubjectContext = createContext<DetailSubject | null>(null);

export const DetailSubjectProvider = DetailSubjectContext.Provider;

export function useDetailSubject(): DetailSubject {
  const subject = use(DetailSubjectContext);
  if (subject === null) throw new Error('no detail subject provided: mount DetailSubjectProvider');
  return subject;
}

export function useDetailEntity(): DiscoveryResult {
  return useDetailSubject().entity;
}
