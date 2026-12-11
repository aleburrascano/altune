import { readdirSync, readFileSync } from "node:fs";
import { join } from "node:path";
import yaml from "js-yaml";

const SLO_DIR = "spec/slo";
const ROLES = [
  ["altune.app/start", "start"],
  ["altune.app/end", "end"],
];

export function slosNaming(root, eventName) {
  const dir = join(root, SLO_DIR);
  const found = [];
  for (const file of readdirSync(dir).filter((f) => f.endsWith(".yaml")).sort()) {
    for (const doc of yaml.loadAll(readFileSync(join(dir, file), "utf8"))) {
      if (doc?.kind !== "SLO") continue;
      const annotations = doc.metadata?.annotations ?? {};
      for (const [key, role] of ROLES) {
        if (annotations[key] === eventName) found.push({ slo: doc.metadata.name, file: `${SLO_DIR}/${file}`, role });
      }
    }
  }
  return found;
}
