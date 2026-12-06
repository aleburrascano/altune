import type { DiscoveryKind, DiscoverySearchResponse, ResultSection } from '@shared/catalog';
import {
  toResultRowModel,
  toResultRowModels,
  type ResultRowModel,
  type ResultTap,
} from '@features/search/core/resultRow';

export interface ResultSectionModel {
  kind: DiscoveryKind;
  items: readonly ResultRowModel[];
  hasMore: boolean;
}

export interface DiscoverResultsModel {
  count: number;
  sections: readonly ResultSectionModel[];
  topResult: ResultRowModel | undefined;
  rowsByKind: Record<DiscoveryKind, readonly ResultRowModel[]>;
}

type SearchShown = Pick<DiscoverySearchResponse, 'results'> &
  Partial<Pick<DiscoverySearchResponse, 'sections' | 'top_result'>>;

const TOP_RESULT_POSITION = 0;

export function toSectionModel(section: ResultSection, onTap: ResultTap): ResultSectionModel {
  return {
    kind: section.kind,
    items: toResultRowModels(section.items, onTap),
    hasMore: section.has_more,
  };
}

export function toDiscoverResultsModel(
  searchData: SearchShown,
  onTap: ResultTap,
): DiscoverResultsModel {
  const { top_result: top, sections = [], results } = searchData;
  function ofKind(kind: DiscoveryKind): ResultRowModel[] {
    return toResultRowModels(
      results.filter((item) => item.kind === kind),
      onTap,
    );
  }
  return {
    count: results.length,
    sections: sections.map((section) => toSectionModel(section, onTap)),
    topResult: top === undefined ? undefined : toResultRowModel(top, TOP_RESULT_POSITION, onTap),
    rowsByKind: { artist: ofKind('artist'), album: ofKind('album'), track: ofKind('track') },
  };
}
