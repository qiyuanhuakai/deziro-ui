// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

import { execFileSync } from "node:child_process";
import { readFileSync, writeFileSync } from "node:fs";
import { join, posix, relative, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import ts from "typescript";

const root = fileURLToPath(new URL("../", import.meta.url));
const json = path => JSON.parse(readFileSync(path, "utf8"));
const sorted = entries => Object.fromEntries(Object.keys(entries).sort().map(k => [k, entries[k]]));

export function nativeSurface(dir = root) {
  const output = execFileSync(process.env.DEZIRO_GO ?? "go", ["run", "scripts/api/native.go", dir],
    { cwd: root, encoding: "utf8", maxBuffer: 8 << 20 });
  return sorted(JSON.parse(output));
}

// Follow the declarations that the package actually publishes, including
// re-exports and import("...") references. Never consult a possibly stale dist.
export function reactSurface(dir = root) {
  const pkg = join(dir, "packages/ui-react");
  const config = join(pkg, "tsconfig.build.json");
  const { options, fileNames, errors } = ts.parseJsonConfigFileContent(json(config), ts.sys, pkg,
    { emitDeclarationOnly: true, removeComments: true, newLine: ts.NewLineKind.LineFeed });
  const program = ts.createProgram(fileNames, options);
  const files = new Map();
  const emit = program.emit(undefined, (file, content) => {
    files.set(relative(pkg, file).replaceAll("\\", "/"), content);
  });
  const diagnostics = errors.concat(ts.getPreEmitDiagnostics(program), emit.diagnostics);
  if (diagnostics.length) throw Error(ts.formatDiagnostics(diagnostics, {
    getCurrentDirectory: () => pkg, getCanonicalFileName: x => x, getNewLine: () => "\n",
  }));

  const visited = new Set();
  const entries = Object.create(null);
  const printer = ts.createPrinter({ removeComments: true, newLine: ts.NewLineKind.LineFeed });
  function visit(file) {
    if (visited.has(file)) return;
    visited.add(file);
    if (!files.has(file)) throw Error("Missing exported declaration " + file);
    const content = files.get(file);
    const tree = ts.createSourceFile(file, content, ts.ScriptTarget.Latest, true);
    for (const stmt of tree.statements) {
      const name = stmt.name ?? stmt.declarationList?.declarations[0]?.name;
      const key = file + "#" + (name?.getText(tree) ?? ts.SyntaxKind[stmt.kind]);
      const decl = printer.printNode(ts.EmitHint.Unspecified, stmt, tree);
      entries[key] = entries[key] ? entries[key] + "\n" + decl : decl;
    }
    for (const { fileName: ref } of ts.preProcessFile(content).importedFiles) {
      if (ref.startsWith(".") && !ref.endsWith(".css")) visit(posix.join(posix.dirname(file), ref.replace(/(?:\.js)?$/, ".d.ts")));
    }
  }
  for (const [key, target] of Object.entries(json(join(pkg, "package.json")).exports)) {
    entries["export " + key] = JSON.stringify(target);
    if (target.types) visit(posix.normalize(target.types));
  }
  return sorted(entries);
}

export function compareSurface(before, after) {
  const keys = new Set([...Object.keys(before), ...Object.keys(after)]);
  return [...keys].sort().flatMap(key => {
    if (!Object.hasOwn(after, key)) return ["removed " + key];
    if (!Object.hasOwn(before, key)) return ["added " + key];
    return before[key] === after[key] ? [] : ["changed " + key];
  });
}

if (process.argv[1] && resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  const write = process.argv.includes("--write");
  for (const [name, surface] of [["native", nativeSurface()], ["react", reactSurface()]]) {
    const file = join(root, "scripts/api", name + ".json");
    if (write) writeFileSync(file, JSON.stringify(surface, null, 2) + "\n");
    const changes = compareSurface(json(file), surface);
    if (changes.length) {
      console.error(name + " public API drift. Review compatibility and run pnpm run verify:api --write for intentional changes.");
      console.error(changes.join("\n"));
      process.exitCode = 1;
    } else console.log(name, Object.keys(surface).length, write ? "entries recorded" : "entries verified");
  }
}
