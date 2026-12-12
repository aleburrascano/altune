export const SLO_GO = 'apps/api/platform/monitoring/internal/domain/slo_definitions.generated.go';

function goString(text) {
  return JSON.stringify(text);
}

function goStrings(list) {
  return list.length === 0 ? 'nil' : `[]string{${list.map(goString).join(', ')}}`;
}

function specLiteral(slo) {
  const parts = [
    `Name: ${goString(slo.name)}`,
    `Feature: ${goString(slo.feature)}`,
    `Tier: ${goString(slo.tier)}`,
    `Shape: ${goString(slo.shape)}`,
    `Target: ${slo.target}`,
    `WindowDays: ${slo.windowDays}`,
    `Policy: ${goString(slo.policy)}`,
    `Events: ${goStrings(slo.events)}`,
    `Pending: ${goStrings(slo.pending)}`,
    `Route: ${goString(slo.route)}`,
    `RouteNotStatus: ${slo.routeNotStatus}`,
    `RouteNotRejectReason: ${goString(slo.routeNotRejectReason)}`,
    `Query: ${goString(slo.query ?? '')}`,
    `Column: ${goString(slo.column ?? '')}`,
  ];
  return `{${parts.join(', ')}},`;
}

function alertLiteral(alert) {
  const parts = [
    `Name: ${goString(alert.name)}`,
    `Threshold: ${alert.threshold}`,
    `LongSeconds: ${alert.longSeconds}`,
    `ShortSeconds: ${alert.shortSeconds}`,
    `MinTotal: ${alert.minTotal}`,
    `MinBad: ${alert.minBad}`,
  ];
  return `{${parts.join(', ')}},`;
}

export function sloDefinitionsGo(model) {
  return [
    'package domain',
    '',
    'type SLOQueryID string',
    '',
    'type SLOSpec struct {',
    'Name string',
    'Feature string',
    'Tier string',
    'Shape string',
    'Target float64',
    'WindowDays int',
    'Policy string',
    'Events []string',
    'Pending []string',
    'Route string',
    'RouteNotStatus int',
    'RouteNotRejectReason string',
    'Query SLOQueryID',
    'Column string',
    '}',
    '',
    'type SLOQuery struct {',
    'ID SLOQueryID',
    'SQL string',
    'GraceMillis int',
    '}',
    '',
    'type SLOAlertSpec struct {',
    'Name string',
    'Threshold float64',
    'LongSeconds int',
    'ShortSeconds int',
    'MinTotal int',
    'MinBad int',
    '}',
    '',
    'func SLOSpecs() []SLOSpec {',
    'return []SLOSpec{',
    ...model.slos.map(specLiteral),
    '}',
    '}',
    '',
    'func SLOQueries() []SLOQuery {',
    'return []SLOQuery{',
    ...model.queries.map(
      (q) => `{ID: ${goString(q.id)}, SQL: ${goString(q.sql)}, GraceMillis: ${q.graceMs}},`,
    ),
    '}',
    '}',
    '',
    'func SLOAlerts() []SLOAlertSpec {',
    'return []SLOAlertSpec{',
    ...model.alerts.map(alertLiteral),
    '}',
    '}',
    '',
  ].join('\n');
}
