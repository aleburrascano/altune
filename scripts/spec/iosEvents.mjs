export const IOS_EVENTS_SWIFT = "apps/ios/AltuneKit/Sources/AltuneTelemetry/Core/EventCatalog.generated.swift";

export const IOS_OPENAPI_SENT = new Set(["wrong_album"]);

export function swiftCase(name) {
  const [first, ...rest] = name.split("_");
  return first + rest.map((word) => word[0].toUpperCase() + word.slice(1)).join("");
}

export function pascal(name) {
  const camel = swiftCase(name);
  return camel[0].toUpperCase() + camel.slice(1);
}

function enumCase(event) {
  const swift = swiftCase(event.name);
  return swift === event.name ? `    case ${swift}` : `    case ${swift} = "${event.name}"`;
}

function builder(event) {
  const lead = event.channel === "discovery" ? "searchID: String? = nil, " : "";
  const pass = event.channel === "discovery" ? "searchID: searchID, " : "";
  return [
    `    public static func build${pascal(event.name)}(`,
    `        ${lead}payload: Payload? = nil`,
    "    ) -> ClientEvent {",
    `        ClientEvent(type: .${swiftCase(event.name)}, ${pass}payload: payload)`,
    "    }",
  ];
}

export function iosEventsSwift(catalog) {
  const lines = ["public enum EventType: String, CaseIterable, Codable, Sendable {"];
  for (const event of catalog.events) lines.push(enumCase(event));
  lines.push("", "    public var isOperational: Bool {", "        switch self {");
  for (const event of catalog.events) {
    lines.push(`        case .${swiftCase(event.name)}: return ${event.channel === "operational"}`);
  }
  lines.push("        }", "    }", "}", "", "extension ClientEvent {");
  const built = catalog.events.filter((e) => e.status === "live" && e.senders.includes("ios") && !IOS_OPENAPI_SENT.has(e.name));
  built.forEach((event, index) => {
    if (index > 0) lines.push("");
    lines.push(...builder(event));
  });
  lines.push("}", "");
  return lines.join("\n");
}
