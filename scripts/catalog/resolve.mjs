import { presentPlatforms } from './model.mjs';

export const NO_OWNER = '(no owner)';

export const CLAIM = 'claim';
export const OWNER = 'owner';
export const CODE = 'code';
export const WIRED = 'wired';

function problem(feature, kind, type, message) {
  return { feature, kind, type, message };
}

function winners(kind, claimsByFeature, id) {
  let best = -1;
  let features = [];
  for (const [feature, claims] of claimsByFeature) {
    for (const claim of claims) {
      const score = kind.specificity(claim, id);
      if (score < 0) continue;
      if (score > best) {
        best = score;
        features = [feature];
      } else if (score === best && !features.includes(feature)) {
        features.push(feature);
      }
    }
  }
  return features;
}

function checkClaims(kind, claimsByFeature, universe, derived, source, problems) {
  for (const [featureId, claims] of claimsByFeature) {
    for (const claim of claims) {
      const matched = [...universe.keys()].filter((id) => kind.specificity(claim, id) >= 0);
      if (matched.length === 0) {
        problems.push(
          problem(
            featureId,
            kind.name,
            CLAIM,
            `${kind.field}: ${JSON.stringify(claim)} names nothing in ${source}; fix the name or remove the claim`,
          ),
        );
        continue;
      }
      const decided = matched.filter((id) =>
        winners(kind, claimsByFeature, id).includes(featureId),
      );
      const without = new Map(claimsByFeature).set(
        featureId,
        claims.filter((other) => other !== claim),
      );
      const redundant =
        decided.length > 0 &&
        decided.every(
          (id) =>
            derived.get(id)?.size === 1 &&
            derived.get(id).has(featureId) &&
            winners(kind, without, id).every((owner) => owner === featureId),
        );
      if (redundant)
        problems.push(
          problem(
            featureId,
            kind.name,
            CLAIM,
            `${kind.field}: ${JSON.stringify(claim)} is already derived to this feature from ${kind.derivedFrom}; remove the claim`,
          ),
        );
    }
  }
}

function resolveKind(kind, features, ctx, problems) {
  const universe = kind.universe(ctx);
  const source = [ctx.config.sources[kind.name] ?? kind.name].flat().join(', ');
  const derived = kind.derive ? kind.derive(ctx, universe) : new Map();
  const claimsByFeature = new Map();
  if (kind.field !== null) {
    for (const feature of features.values()) {
      const claims = kind.claimsOf(feature);
      if (claims.length > 0) claimsByFeature.set(feature.id, claims);
    }
  }

  for (const [id, derivedFeatures] of derived) {
    for (const owner of derivedFeatures) {
      if (!features.has(owner))
        problems.push(
          problem(
            NO_OWNER,
            kind.name,
            CLAIM,
            `${kind.describe(id)} belongs to the feature "${owner}", which has no feature file; add ${ctx.config.featuresDir}/${owner}.json or fix the name`,
          ),
        );
    }
  }
  checkClaims(kind, claimsByFeature, universe, derived, source, problems);

  const owners = new Map();
  for (const id of universe.keys()) {
    const claimers = winners(kind, claimsByFeature, id);
    const from = [...(derived.get(id) ?? [])].filter((owner) => features.has(owner)).sort();
    if (claimers.length > 1) {
      problems.push(
        problem(
          NO_OWNER,
          kind.name,
          OWNER,
          `${kind.describe(id)} is claimed by ${claimers.sort().join(' and ')}; keep the claim in one feature`,
        ),
      );
    } else if (claimers.length === 1) {
      owners.set(id, [claimers[0]]);
    } else if (kind.shared) {
      if (from.length === 0)
        problems.push(
          problem(
            NO_OWNER,
            kind.name,
            OWNER,
            `${kind.describe(id)} is used by no feature; use it in a feature's code or remove it from ${source}`,
          ),
        );
      else owners.set(id, from);
    } else if (from.length === 1) {
      owners.set(id, from);
    } else if (from.length === 0) {
      const how =
        kind.field === null
          ? `label it with a feature in ${source}`
          : `add it to the ${kind.field} of the feature it belongs to, or remove it from ${source}`;
      problems.push(
        problem(NO_OWNER, kind.name, OWNER, `no feature owns ${kind.describe(id)}; ${how}`),
      );
    } else {
      problems.push(
        problem(
          NO_OWNER,
          kind.name,
          OWNER,
          `${kind.describe(id)} derives to ${from.join(' and ')} from ${kind.derivedFrom}; claim it in the ${kind.field} of one of them`,
        ),
      );
    }
  }
  return { universe, owners };
}

function checkCode(feature, platforms, ctx, problems) {
  for (const platform of presentPlatforms(feature, platforms)) {
    const dirs = feature.code[platform] ?? [];
    if (dirs.length === 0) {
      problems.push(
        problem(
          feature.id,
          'code',
          CODE,
          `${platform}: no code directory is declared; add code.${platform}, or declare ${platform} absent with a reason`,
        ),
      );
    }
    for (const dir of dirs) {
      if (!ctx.files.isDirectory(dir))
        problems.push(
          problem(
            feature.id,
            'code',
            CODE,
            `${platform}: code directory ${dir} does not exist; fix the path`,
          ),
        );
    }
  }
}

function ownedBy(owners) {
  const owned = new Map();
  for (const [id, ids] of owners) {
    for (const owner of ids) owned.set(owner, [...(owned.get(owner) ?? []), id]);
  }
  return owned;
}

export function resolve({ features, kinds, platforms, ctx }) {
  const problems = [];
  ctx.features = features;
  ctx.platforms = platforms;
  ctx.owners = new Map();
  ctx.universes = new Map();

  for (const feature of features.values()) checkCode(feature, platforms, ctx, problems);

  for (const kind of kinds) {
    const { universe, owners } = resolveKind(kind, features, ctx, problems);
    ctx.owners.set(kind.name, owners);
    ctx.universes.set(kind.name, universe);
  }

  for (const kind of kinds) {
    if (kind.verify)
      problems.push(
        ...kind
          .verify(ctx)
          .map(({ feature, message }) => problem(feature, kind.name, WIRED, message)),
      );
    if (!kind.wired) continue;
    const owned = ownedBy(ctx.owners.get(kind.name));
    for (const feature of features.values()) {
      const items = owned.get(feature.id) ?? [];
      if (items.length === 0) continue;
      for (const platform of presentPlatforms(feature, platforms)) {
        for (const message of kind.wired(ctx, feature, platform, items))
          problems.push(problem(feature.id, kind.name, WIRED, `${platform}: ${message}`));
      }
    }
  }
  return problems;
}
