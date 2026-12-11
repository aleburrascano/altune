export const IOS_EVENTS_DIR = "apps/ios/AltuneKit/Sources/AltuneTelemetry/Core";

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
  return lines.join("\n");
}

function iosEventTypeSwift(catalog) {
  const lines = ["public enum EventType: String, CaseIterable, Codable, Sendable {"];
  for (const event of catalog.events) lines.push(enumCase(event));
  lines.push("}", "");
  return lines.join("\n");
}

function iosEventChannelSwift(catalog) {
  const lines = ["extension EventType {", "    public var isOperational: Bool {", "        switch self {"];
  for (const event of catalog.events) {
    lines.push(`        case .${swiftCase(event.name)}: return ${event.channel === "operational"}`);
  }
  lines.push("        }", "    }", "}", "");
  return lines.join("\n");
}

function iosBuildersSwift(events) {
  const lines = ["extension ClientEvent {"];
  events.forEach((event, index) => {
    if (index > 0) lines.push("");
    lines.push(...builder(event));
  });
  lines.push("}", "");
  return lines.join("\n");
}

export function iosEventFiles(catalog) {
  const files = [
    { name: "EventType", content: iosEventTypeSwift(catalog) },
    { name: "EventType+Channel", content: iosEventChannelSwift(catalog) },
    { name: "Screen", content: iosScreensSwift(catalog) },
  ];
  const built = catalog.events.filter((e) => e.status === "live" && transportOn(e, "ios") === "outbox");
  for (const channel of [...new Set(built.map((e) => e.channel))]) {
    const events = built.filter((e) => e.channel === channel);
    files.push({ name: `ClientEvent+${pascal(channel)}`, content: iosBuildersSwift(events) });
  }
  return files.map(({ name, content }) => ({ path: `${IOS_EVENTS_DIR}/${name}.generated.swift`, content }));
}
