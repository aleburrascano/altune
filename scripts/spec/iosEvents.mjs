export const IOS_EVENTS_DIR = 'apps/ios/AltuneKit/Sources/AltuneTelemetry/Core';

import {
  areaOf,
  ELAPSED_FIELD,
  journeyFields,
  journeyRole,
  sentWithoutJourney,
  stepFields,
  suppliesElapsed,
} from './journeys.mjs';

const MAX_LINE = 100;
const FILE_LINE_BUDGET = 300;
const BUILDER_LINE_BUDGET = 180;
const MIN_NAME_LENGTH = 3;
const RESERVED_NAMES = new Set([
  'none',
  'default',
  'self',
  'case',
  'class',
  'func',
  'in',
  'is',
  'as',
  'for',
  'if',
  'let',
  'var',
  'init',
  'return',
  'switch',
  'where',
  'while',
]);
const SWIFT_TYPES = {
  boolean: 'Bool',
  integer: 'Int',
  number: 'Double',
  server_key: 'String',
  diagnostic: 'String',
};

export function swiftCase(name) {
  const [first, ...rest] = name.split('_');
  return first + rest.map((word) => word[0].toUpperCase() + word.slice(1)).join('');
}

export function pascal(name) {
  const camel = swiftCase(name);
  return camel[0].toUpperCase() + camel.slice(1);
}

function idType(kind) {
  return `Event${pascal(kind.replace(/_id$/, ''))}ID`;
}

export function swiftName(raw) {
  const [first, ...rest] = raw.split(/[_.-]/);
  const camel =
    first +
    rest.map((word) => (word === 'id' ? 'ID' : word[0].toUpperCase() + word.slice(1))).join('');
  const lowered = camel[0].toLowerCase() + camel.slice(1);
  return lowered.length < MIN_NAME_LENGTH || RESERVED_NAMES.has(lowered)
    ? `${lowered}Value`
    : lowered;
}

function enumCase(event) {
  const swift = swiftCase(event.name);
  return swift === event.name ? `    case ${swift}` : `    case ${swift} = "${event.name}"`;
}

function valueCase(value) {
  const swift = swiftName(value);
  return swift === value ? `    case ${swift}` : `    case ${swift} = "${value}"`;
}

function iosScreensSwift(catalog) {
  const screens = catalog.screens.filter((s) => s.platforms.includes('ios'));
  const lines = ['public enum Screen: String, CaseIterable, Sendable {'];
  for (const screen of screens) lines.push(enumCase(screen));
  lines.push('', '    public var route: String {', '        switch self {');
  for (const screen of screens)
    lines.push(`        case .${swiftCase(screen.name)}: return "${screen.route}"`);
  lines.push(
    '        }',
    '    }',
    '',
    '    public var isSignedIn: Bool {',
    '        switch self {',
  );
  for (const screen of screens)
    lines.push(`        case .${swiftCase(screen.name)}: return ${screen.access === 'signed_in'}`);
  lines.push('        }', '    }', '}', '');
  return lines.join('\n');
}

function iosEventTypeSwift(catalog) {
  const lines = ['public enum EventType: String, CaseIterable, Codable, Sendable {'];
  for (const event of catalog.events) lines.push(enumCase(event));
  lines.push('}', '');
  return lines.join('\n');
}

function iosEventChannelSwift(catalog) {
  const lines = [
    'extension EventType {',
    '    public var isOperational: Bool {',
    '        switch self {',
  ];
  for (const event of catalog.events) {
    lines.push(`        case .${swiftCase(event.name)}: return ${event.channel === 'operational'}`);
  }
  lines.push('        }', '    }', '}', '');
  return lines.join('\n');
}

function iosSessionSwift(catalog) {
  const lines = [
    'extension EventType {',
    '    private static let sessions: [EventType: SessionRequirement] = [',
  ];
  for (const event of catalog.events.filter(
    (e) => typeof e.session === 'string' && e.session !== 'required',
  )) {
    lines.push(
      `        .${swiftCase(event.name)}: .${event.session === 'none' ? 'anonymous' : event.session},`,
    );
  }
  lines.push('    ]', '', '    private static let anonymousWhen: [EventType: AnonymousWhen] = [');
  const conditional = catalog.events.filter((e) => typeof e.session === 'object');
  for (const event of conditional) {
    const { field, values } = event.session.noneWhen;
    lines.push(
      `        .${swiftCase(event.name)}: AnonymousWhen(`,
      `            field: "${field}",`,
      '            values: [',
    );
    for (const value of values) lines.push(`                "${value}",`);
    lines.push('            ]', conditional.length > 1 ? '        ),' : '        )');
  }
  lines.push('    ]', '', '    public func session(payload: Payload?) -> SessionRequirement {');
  lines.push(
    '        guard let rule = Self.anonymousWhen[self],',
    '            case .string(let value)? = payload?[rule.field],',
    '            rule.values.contains(value)',
    '        else {',
  );
  lines.push(
    '            return Self.sessions[self] ?? .required',
    '        }',
    '        return .anonymous',
    '    }',
    '}',
    '',
  );
  return lines.join('\n');
}

function iosIdsSwift(catalog) {
  const lines = [];
  for (const [kind, { maxLength }] of catalog.idKinds) {
    const name = idType(kind);
    lines.push(
      `public struct ${name}: EventValue, Hashable, Sendable {`,
      `    public static let maxLength = ${maxLength}`,
      '',
      '    public let value: String',
      '',
    );
    lines.push(
      '    public init?(_ value: String) {',
      '        guard EventID.isValid(value, maxLength: Self.maxLength) else { return nil }',
      '        self.value = value',
      '    }',
      '',
    );
    lines.push('    var json: JSONValue { .string(value) }', '}', '');
  }
  return lines.join('\n');
}

function iosActionsSwift(catalog) {
  const ids = [
    ...new Set(
      catalog.events.flatMap((event) =>
        event.fields.filter((f) => f.from === 'actions').flatMap((f) => f.values),
      ),
    ),
  ];
  if (ids.length === 0)
    return [
      'public struct ActionName: EventValue, Sendable {',
      '    private let rawValue: String',
      '',
      '    var json: JSONValue { .string(rawValue) }',
      '}',
      '',
    ].join('\n');
  const lines = ['public enum ActionName: String, CaseIterable, EventValue, Sendable {'];
  for (const id of ids) lines.push(valueCase(id));
  lines.push('}', '');
  return lines.join('\n');
}

function swiftType(event, field) {
  if (field.type === 'enum')
    return field.from === 'actions'
      ? 'ActionName'
      : `Event${pascal(event.name)}${pascal(field.name)}`;
  if (field.type === 'id') return idType(field.id);
  if (field.type === 'rows') return `[Event${pascal(event.name)}${pascal(field.name)}Row]`;
  return SWIFT_TYPES[field.type];
}

function parameter(event, field) {
  const type = swiftType(event, field);
  return field.required
    ? `${swiftName(field.name)}: ${type}`
    : `${swiftName(field.name)}: ${type}?? = nil`;
}

function entry(field) {
  const name = swiftName(field.name);
  return field.required
    ? `"${field.name}": ${name}.json`
    : `"${field.name}": EventPayload.field(${name})`;
}

function listed(lines) {
  return lines.length > 1 ? lines.map((line) => `${line},`) : lines;
}

function grouped(number) {
  return String(number).replace(/\B(?=(\d{3})+(?!\d))/g, '_');
}

function enumTypes(event, fields) {
  const lines = [];
  for (const field of fields.filter((f) => f.type === 'enum' && f.from !== 'actions')) {
    lines.push(`public enum ${swiftType(event, field)}: String, EventValue, Sendable {`);
    for (const value of field.values) lines.push(valueCase(value));
    lines.push('}', '');
  }
  return lines;
}

function rowTypes(event, fields) {
  const lines = [];
  for (const field of fields.filter((f) => f.type === 'rows')) {
    const name = `Event${pascal(event.name)}${pascal(field.name)}Row`;
    const rowOwner = { name: `${event.name}_${field.name}_row` };
    lines.push(...enumTypes(rowOwner, field.fields));
    lines.push(`public struct ${name}: EventValue, Sendable {`);
    for (const sub of field.fields)
      lines.push(
        `    public let ${swiftName(sub.name)}: ${swiftType(rowOwner, sub)}${sub.required ? '' : '??'}`,
      );
    lines.push('', '    public init(');
    lines.push(field.fields.map((sub) => `        ${parameter(rowOwner, sub)}`).join(',\n'));
    lines.push('    ) {');
    for (const sub of field.fields)
      lines.push(`        self.${swiftName(sub.name)} = ${swiftName(sub.name)}`);
    lines.push('    }', '', '    var json: JSONValue {', '        EventPayload.row([');
    for (const line of listed(field.fields.map(entry))) lines.push(`            ${line}`);
    lines.push('        ])', '    }', '}', '');
  }
  return lines;
}

function journeyTypes(event, journeys) {
  const { ends, starts } = journeyRole(journeys, event);
  const name = pascal(event.name);
  const lines = [];
  if (starts) {
    const steps = journeys.stepsByStart.get(event.name) ?? [];
    lines.push(`public enum ${name}Start: JourneyStart {`);
    if (steps.length > 0) lines.push(`    public typealias Step = ${name}Step`);
    lines.push(`    public static let eventType = EventType.${swiftCase(event.name)}`, '}', '');
    if (steps.length > 0) {
      lines.push(`public enum ${name}Step: String, Sendable {`);
      for (const step of steps) lines.push(valueCase(step));
      lines.push('}', '');
    }
  }
  if (ends !== undefined) {
    lines.push(`public protocol ${name}Starts: JourneyStart {}`, '');
    for (const start of ends) lines.push(`extension ${pascal(start)}Start: ${name}Starts {}`);
    lines.push('');
  }
  return lines;
}

function payloadArgument(fields, extra) {
  const entries = listed([...fields.map(entry), ...extra]);
  if (entries.length === 0) return [];
  return ['payload: EventPayload.object([', ...entries.map((line) => `    ${line}`), '])'];
}

function eventCall(event, correlation, fields, extra, lead) {
  const search = event.channel === 'discovery' ? ['searchID: searchID'] : [];
  const correlated = correlation === undefined ? [] : [`correlationID: ${correlation}`];
  const payload = payloadArgument(fields, extra);
  const heads = [`type: .${swiftCase(event.name)}`, ...search, ...correlated];
  const lines = heads.map((head, index) =>
    index < heads.length - 1 || payload.length > 0 ? `${head},` : head,
  );
  const indent = ' '.repeat(lead.length - lead.trimStart().length);
  return [
    `${lead}ClientEvent(`,
    ...[...lines, ...payload].map((line) => `${indent}    ${line}`),
    `${indent})`,
  ];
}

function builderLines(event, journeys) {
  const name = pascal(event.name);
  const { ends, starts } = journeyRole(journeys, event);
  const fields = journeyFields(journeys, event);
  const search = event.channel === 'discovery' ? ['        searchID: String? = nil'] : [];
  const params = [...fields.map((f) => `        ${parameter(event, f)}`), ...search];
  const signature = (head, lead, generic, ret) => {
    const all = [...lead, ...params];
    const open = `    public static func ${head}${name}${generic}(`;
    return all.length === 0
      ? [`${open}) -> ${ret} {`]
      : [open, all.join(',\n'), `    ) -> ${ret} {`];
  };
  const forms = [];
  if (sentWithoutJourney(journeys, event)) {
    forms.push([
      ...signature('build', [], '', 'ClientEvent'),
      ...eventCall(event, undefined, fields, [], '        '),
      '    }',
    ]);
  }
  if (ends !== undefined) {
    const maximum = event.fields.find((f) => f.name === ELAPSED_FIELD)?.maximum;
    const supplied = suppliesElapsed(journeys, event);
    const extra = supplied ? [`"${ELAPSED_FIELD}": min(elapsedMs, ${grouped(maximum)}).json`] : [];
    const steps = stepFields(event);
    const limits = `${swiftCase(event.name)}StepLimits`;
    const call = eventCall(
      event,
      'journey.correlationID',
      fields,
      extra,
      steps.length > 0 ? '        let event = ' : '        return ',
    );
    const guard = supplied
      ? 'guard let elapsedMs = journey.finish()'
      : 'guard journey.finish() != nil';
    if (steps.length === 1) {
      const head = `    private static let ${limits}: [String: Int] = `;
      const entryText = `"${steps[0].name}": ${grouped(steps[0].maximum)}`;
      forms.push(
        head.length + entryText.length + 2 <= MAX_LINE
          ? [`${head}[${entryText}]`]
          : [`${head}[`, `        ${entryText}`, '    ]'],
      );
    } else if (steps.length > 1) {
      forms.push([
        `    private static let ${limits}: [String: Int] = [`,
        ...steps.map((field) => `        "${field.name}": ${grouped(field.maximum)},`),
        '    ]',
      ]);
    }
    forms.push([
      ...signature(
        'end',
        ['        journey: Journey<Start>'],
        `<Start: ${name}Starts>`,
        'ClientEvent?',
      ),
      `        ${guard} else { return nil }`,
      ...call,
      ...(steps.length > 0
        ? [`        return journey.withSteps(event, limits: Self.${limits})`]
        : []),
      '    }',
    ]);
  }
  if (starts) {
    const call = eventCall(event, 'journey.correlationID', fields, [], '            event: ');
    forms.push([
      ...signature('begin', ['        env: JourneyEnv'], '', `StartedJourney<${name}Start>`),
      `        let journey = Journey<${name}Start>(env: env)`,
      '        return StartedJourney(',
      '            journey: journey,',
      ...call,
      '        )',
      '    }',
    ]);
  }
  if (ends !== undefined && starts) {
    const maximum = event.fields.find((f) => f.name === ELAPSED_FIELD)?.maximum;
    const supplied = suppliesElapsed(journeys, event);
    const extra = supplied ? [`"${ELAPSED_FIELD}": min(elapsedMs, ${grouped(maximum)}).json`] : [];
    const call = eventCall(event, 'next.correlationID', fields, extra, '            event: ');
    const guard = supplied
      ? 'guard let elapsedMs = journey.finish()'
      : 'guard journey.finish() != nil';
    forms.push([
      ...signature(
        'continue',
        ['        journey: Journey<Start>', '        env: JourneyEnv'],
        `<Start: ${name}Starts>`,
        `StartedJourney<${name}Start>?`,
      ),
      `        ${guard} else { return nil }`,
      `        let next = Journey<${name}Start>(env: env.continuing(journey))`,
      '        return StartedJourney(',
      '            journey: next,',
      ...call,
      '        )',
      '    }',
    ]);
  }
  return forms.flatMap((form, index) => (index === 0 ? form : ['', ...form]));
}

function eventBlock(event, journeys) {
  const fields = journeyFields(journeys, event);
  const types = [
    ...enumTypes(event, fields),
    ...rowTypes(event, fields),
    ...journeyTypes(event, journeys),
  ];
  return { types, builder: builderLines(event, journeys) };
}

function chunkBlocks(blocks) {
  const chunks = [];
  let current;
  for (const block of blocks) {
    const size = block.types.length + block.builder.length + 2;
    const builderSize = block.builder.length + 1;
    if (
      current === undefined ||
      current.size + size > FILE_LINE_BUDGET ||
      current.builderSize + builderSize > BUILDER_LINE_BUDGET
    ) {
      current = { blocks: [], size: 0, builderSize: 0 };
      chunks.push(current);
    }
    current.blocks.push(block);
    current.size += size;
    current.builderSize += builderSize;
  }
  return chunks;
}

function chunkSwift(chunk) {
  const lines = [];
  for (const block of chunk.blocks) lines.push(...block.types);
  lines.push('extension ClientEvent {');
  chunk.blocks.forEach((block, index) => {
    if (index > 0) lines.push('');
    lines.push(...block.builder);
  });
  lines.push('}', '');
  return lines.join('\n');
}

function iosBuilderFiles(catalog, journeys) {
  const files = [];
  const events = catalog.events.filter((e) => e.status !== 'legacy');
  for (const area of [...new Set(events.map((e) => areaOf(journeys, e)))].sort()) {
    const blocks = events
      .filter((e) => areaOf(journeys, e) === area)
      .map((e) => eventBlock(e, journeys));
    chunkBlocks(blocks).forEach((chunk, index) => {
      files.push({
        name: `ClientEvent+${pascal(area)}${index === 0 ? '' : index + 1}`,
        content: chunkSwift(chunk),
      });
    });
  }
  return files;
}

function withSharedImport(content) {
  return content.includes('JSONValue') ? `import AltuneShared\n\n${content}` : content;
}

export function iosEventFiles(catalog, journeys) {
  const files = [
    { name: 'EventType', content: iosEventTypeSwift(catalog) },
    { name: 'EventType+Channel', content: iosEventChannelSwift(catalog) },
    { name: 'EventType+Session', content: iosSessionSwift(catalog) },
    { name: 'EventIDs', content: iosIdsSwift(catalog) },
    { name: 'ActionName', content: iosActionsSwift(catalog) },
    { name: 'Screen', content: iosScreensSwift(catalog) },
    ...iosBuilderFiles(catalog, journeys),
  ];
  return files.map(({ name, content }) => ({
    path: `${IOS_EVENTS_DIR}/${name}.generated.swift`,
    content: withSharedImport(content),
  }));
}
