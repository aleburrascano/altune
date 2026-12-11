export const IOS_EVENTS_SWIFT = "apps/ios/AltuneKit/Sources/AltuneTelemetry/Core/EventCatalog.generated.swift";

import { transportOn } from "./events.mjs";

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

function iosScreensSwift(catalog) {
  const screens = catalog.screens.filter((s) => s.platforms.includes("ios"));
  const lines = ["public enum Screen: String, CaseIterable, Sendable {"];
  for (const screen of screens) lines.push(enumCase(screen));
  lines.push("", "    public var route: String {", "        switch self {");
  for (const screen of screens) lines.push(`        case .${swiftCase(screen.name)}: return "${screen.route}"`);
  lines.push("        }", "    }", "", "    public var isSignedIn: Bool {", "        switch self {");
  for (const screen of screens) lines.push(`        case .${swiftCase(screen.name)}: return ${screen.access === "signed_in"}`);
  lines.push("        }", "    }", "}", "");
  return lines;
}

export function iosEventsSwift(catalog) {
  const lines = ["public enum EventType: String, CaseIterable, Codable, Sendable {"];
  for (const event of catalog.events) lines.push(enumCase(event));
  lines.push("", "    public var isOperational: Bool {", "        switch self {");
  for (const event of catalog.events) {
    lines.push(`        case .${swiftCase(event.name)}: return ${event.channel === "operational"}`);
  }
  lines.push("        }", "    }", "}", "", "extension ClientEvent {");
  const built = catalog.events.filter((e) => e.status === "live" && transportOn(e, "ios") === "outbox");
  built.forEach((event, index) => {
    if (index > 0) lines.push("");
    lines.push(...builder(event));
  });
  lines.push("}", "");
  lines.push(...iosScreensSwift(catalog));
  return lines.join("\n");
}
