// SPDX-License-Identifier: MIT

export function rgba(color) {
  if (typeof color !== "string" || !/^#[\da-f]{6}(?:[\da-f]{2})?$/i.test(color)) {
    throw new Error(`Invalid Native appearance color: ${color}`);
  }
  return [1, 3, 5, 7].map(offset => offset === 7 && color.length === 7 ? 255 : parseInt(color.slice(offset, offset + 2), 16));
}

export function fillRange(stops) {
  if (!Array.isArray(stops) || stops[0]?.percent !== 0 || stops.at(-1)?.percent !== 100 ||
      stops.some(({ percent }, index) => !Number.isInteger(percent) || (index > 0 && percent <= stops[index - 1].percent))) {
    throw new Error("Native appearance opacity stops must increase from 0 to 100");
  }
  const colors = stops.map(({ percent, color }) => ({ percent, rgba: rgba(color) }));
  return { clear: colors[0].rgba, full: colors.at(-1).rgba, stops: colors };
}

export function shadows(layers) {
  return layers.map(({ color, x, y, blur, spread, inset }) => {
    const values = [x, y, blur, spread];
    if (!values.every(Number.isFinite) || blur < 0 || (inset !== undefined && typeof inset !== "boolean")) {
      throw new Error("Invalid Native appearance shadow");
    }
    return { color: rgba(color), values, ...(inset ? { inset } : {}) };
  });
}

export function resolveAppearanceRoles(roles, variants, layers, label) {
  const allowed = new Set(roles);
  if (layers.some(layer => !layer || Object.keys(layer).some(role => !allowed.has(role))) ||
      Object.keys(variants).some(role => !allowed.has(role))) {
    throw new Error("Invalid Native appearance roles for " + label);
  }
  const resolved = new Map();
  const resolving = new Set();
  function resolve(role) {
    if (resolved.has(role)) return resolved.get(role);
    if (!allowed.has(role) || resolving.has(role)) {
      throw new Error("Invalid Native appearance role inheritance for " + label + ": " + role);
    }
    resolving.add(role);
    const parent = variants[role];
    const style = { ...(parent ? resolve(parent) : {}) };
    for (const layer of layers) Object.assign(style, layer[role]);
    for (const key of Object.keys(style)) {
      if (style[key] === null) delete style[key];
    }
    resolving.delete(role);
    resolved.set(role, style);
    return style;
  }
  return roles.map(role => [role, resolve(role)]);
}
