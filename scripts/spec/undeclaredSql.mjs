import { IMPLICIT_FIELDS } from './events.mjs';

export const UNDECLARED_SQL = 'apps/api/deploy/ops/undeclared-event-fields.sql';

function quote(text) {
  return `'${text.replaceAll("'", "''")}'`;
}

export function undeclaredFieldsSql(catalog) {
  const declared = [];
  for (const event of catalog.events.filter((e) => e.status !== 'legacy')) {
    const keys = new Set([...event.fields.map((field) => field.name), ...IMPLICIT_FIELDS]);
    for (const key of keys) declared.push(`(${quote(event.name)}, ${quote(key)})`);
  }
  return [
    'BEGIN READ ONLY;',
    '',
    'WITH declared(event_type, field) AS (VALUES',
    `    ${declared.join(',\n    ')}`,
    '),',
    'stored AS (',
    "    SELECT 'client_events' AS store, event_type, payload",
    '    FROM client_events',
    "    WHERE occurred_at >= now() - make_interval(days => current_setting('undeclared.days')::int)",
    '    UNION ALL',
    "    SELECT 'search_events', event_type, payload",
    '    FROM search_events',
    "    WHERE occurred_at >= now() - make_interval(days => current_setting('undeclared.days')::int)",
    '),',
    'counted AS (',
    '    SELECT s.store, s.event_type, k.field, count(*) AS n',
    '    FROM stored s',
    "    CROSS JOIN LATERAL jsonb_object_keys(CASE WHEN jsonb_typeof(s.payload) = 'object' THEN s.payload ELSE '{}'::jsonb END) AS k(field)",
    '    WHERE s.event_type IN (SELECT event_type FROM declared)',
    '      AND NOT EXISTS (SELECT 1 FROM declared d WHERE d.event_type = s.event_type AND d.field = k.field)',
    '    GROUP BY s.store, s.event_type, k.field',
    ')',
    "SELECT concat_ws(E'\\t', store, event_type, field, n)",
    'FROM counted',
    'ORDER BY n DESC, event_type, field;',
    '',
    'COMMIT;',
    '',
  ].join('\n');
}
