import type { DiscoveryResult } from '@shared/catalog';
import { discoveryResultFactory } from '@testing/factories';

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
