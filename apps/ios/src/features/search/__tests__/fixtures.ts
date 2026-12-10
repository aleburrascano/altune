import type { DiscoveryResult, ResultSection } from '@shared/catalog';
import { discoveryResultFactory } from '@testing/factories';
import {
  toDiscoverResultsModel,
  type ResultSectionModel,
} from '@features/search/core/discoverResults';
import {
  toResultRowModel,
  type ResultRowModel,
  type ResultTap,
} from '@features/search/core/resultRow';

export function resultFixture(overrides: Partial<DiscoveryResult> = {}): DiscoveryResult {
  return discoveryResultFactory.build({
    kind: 'track',
    title: 'The Title',
    subtitle: null,
    image_url: null,
    confidence: 'high',
    result_signature: 'sig',
    sources: [{ provider: 'spotify', external_id: 'ext-1', url: 'https://x' }],
    extras: {},
    ...overrides,
  });
}

function ignoreTap(): void {}

export function rowFixture(
  overrides: Partial<DiscoveryResult> = {},
  onTap: ResultTap = ignoreTap,
  position = 0,
): ResultRowModel {
  return toResultRowModel(resultFixture(overrides), position, onTap);
}

export function sectionFixture(
  section: ResultSection,
  onTap: ResultTap = ignoreTap,
): ResultSectionModel {
  const [model] = toDiscoverResultsModel({ results: [], sections: [section] }, onTap).sections;
  if (model === undefined) throw new Error('the section did not map');
  return model;
}
