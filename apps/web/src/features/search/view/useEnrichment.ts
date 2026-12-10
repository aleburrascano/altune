import { useQuery } from '@tanstack/react-query';
import type { Enrichment } from '@features/search/core/enrichment';
import type { Hit } from '@features/search/core/hit';
import { enrichmentOptions } from '@features/search/core/queries';
import type { EnrichmentLookup } from '@features/search/ports/searchPorts';
import { useSearchPorts } from '@features/search/view/SearchProvider';

function lookupOf(hit: Hit): EnrichmentLookup | null {
  if (hit.kind !== 'track' && hit.kind !== 'album') return null;
  if (hit.title.trim() === '') return null;
  return { kind: hit.kind, title: hit.title, subtitle: hit.subtitle, mbid: hit.mbid };
}

const NO_LOOKUP: EnrichmentLookup = { kind: 'track', title: '', subtitle: null, mbid: null };

export function useEnrichment(hit: Hit): Enrichment {
  const { detail } = useSearchPorts();
  const lookup = lookupOf(hit);
  const options = enrichmentOptions(detail, lookup ?? NO_LOOKUP);
  const musicBrainz = useQuery({ ...options.musicBrainz, enabled: lookup !== null });
  const deezer = useQuery({ ...options.deezer, enabled: lookup !== null });
  return { musicBrainz: musicBrainz.data, deezer: deezer.data };
}
