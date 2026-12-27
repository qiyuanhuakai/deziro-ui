// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only
import assert from "node:assert/strict";
import { mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { createRequire } from "node:module";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import ts from "typescript";
import { compileTheme } from "./compile-theme.mjs";

function examples(markdown, language, label) {
  const code = [...markdown.replaceAll("\r\n", "\n").matchAll(/^```(\w+)\n([\s\S]*?)^```[ \t]*$/gm)]
    .filter(match => match[1] === language).map(match => match[2]);
  assert.ok(code.length, `${label} has no ${language} examples to verify`);
  return code;
}

const authorGuide = readFileSync(new URL("../docs/authoring.md", import.meta.url), "utf8");
const [paper] = examples(authorGuide, "json", "theme guide");
const preview = compileTheme(JSON.parse(paper));

const table = readFileSync(new URL("../docs/components.md", import.meta.url), "utf8").replaceAll("\r\n", "\n");

function componentRows(group) {
  const rows = table.split("## " + group + "\n")[1].split("\n## ")[0]
    .split("\n").filter(line => line.startsWith("|")).slice(2);
  assert.ok(rows.length, `Missing ${group} contracts`);
  return rows.map(line => {
    const cells = line.slice(1, -1).split("|").map(cell => cell.trim());
    assert.ok(cells.length === 4 && cells.every(Boolean), `Incomplete ${group} contract: ${line}`);
    return cells.map(cell => Array.from(cell.matchAll(/`([^`]+)`/g), match => match[1]));
  });
}

// Check each documented Go selector in the independent consumer. Method
// expressions also check the receiver, including methods with pointer receivers.
export function stageNativeTable(workspace) {
  const names = new Set(["Controls", "Patterns"].flatMap(group => componentRows(group).flatMap(row => row[1])));
  const bindings = Array.from(names, name => {
    assert.match(name, /^[a-zA-Z]+\.[A-Z]\w*(?:\{\})?$/);
    const expression = name.replace(/^kit\./, "(*controls.Kit).").replace(/^([A-Z]\w*)\./, "(*patterns.$1).");
    return "  _ = " + expression;
  });
  writeFileSync(join(workspace, "guide_table.go"), `package main
import (
  "github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
  "github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
)
var (
${bindings.join("\n")}
)
`);
}

// Resolve re-exports in the installed declarations and require each export
// in its own entry column. An unrelated mention in the prose does not count.
function verifyComponentTable(installed) {
  const entries = ["controls", "patterns"].map(name => join(installed, "dist", name + ".d.ts"));
  const program = ts.createProgram(entries, {
    moduleResolution: ts.ModuleResolutionKind.Bundler, noLib: true, types: [], skipLibCheck: true,
  });
  const checker = program.getTypeChecker();
  for (const [index, entry] of entries.entries()) {
    const module = checker.getSymbolAtLocation(program.getSourceFile(entry));
    const values = checker.getExportsOfModule(module).filter(symbol => {
      const declared = symbol.flags & ts.SymbolFlags.Alias ? checker.getAliasedSymbol(symbol) : symbol;
      return declared.flags & ts.SymbolFlags.Value;
    });
    assert.ok(values.length, `No public components found in ${entry}`);
    const rows = componentRows(["Controls", "Patterns"][index]);
    const declared = rows.flatMap(row => row[0]);
    assert.deepEqual(declared.sort(), values.map(symbol => symbol.name).sort(), `Update contracts for ${entry}`);
  }
}

// Resolve side-effect imports too. tsc can silently accept an absent stylesheet.
export function stageReactGuide(consumer, installed) {
  verifyComponentTable(installed);
  const resolve = createRequire(join(consumer, "package.json")).resolve;
  const readme = readFileSync(join(installed, "README.md"), "utf8");
  assert.doesNotMatch(readme, /\]\((?:\.\.\/|\/)/, "The packaged README needs portable links");
  for (const [, path] of readme.matchAll(/["`](@deziro\/ui-react\/[\w./-]+)["`]/g)) {
    resolve(path);
  }
  const docs = [
    ["package", readme],
    ["root", readFileSync(new URL("../README.md", import.meta.url), "utf8")],
  ];
  writeFileSync(join(consumer, "theme.json"), JSON.stringify(preview));
  docs.push(["author", authorGuide], ["extensions", readFileSync(new URL("../docs/extensions.md", import.meta.url), "utf8")]);
  return docs.flatMap(([name, text]) => examples(text, "tsx", name).map((code, index) => {
    const file = `guide-${name}-${index}.tsx`;
    writeFileSync(join(consumer, file), code);
    return file;
  }));
}

export function stageNativeGuide(workspace) {
  const path = fileURLToPath(new URL("../packages/ui-native/README.md", import.meta.url));
  const readme = readFileSync(path, "utf8");
  writeFileSync(join(workspace, "paper.json"), JSON.stringify(preview));
  const root = readFileSync(new URL("../README.md", import.meta.url), "utf8");
  const start = examples(root, "go", "root README");
  assert.equal(start.length, 1, "Keep the root quick start a standalone Go program");
  mkdirSync(join(workspace, "quickstart"));
  writeFileSync(join(workspace, "quickstart/main.go"), start[0]);
  const snippets = [...examples(readme, "go", path),
    ...examples(authorGuide, "go", "theme guide")];
  snippets.forEach((code, index) => {
    writeFileSync(join(workspace, `guide_${index}.go`), code);
  });
}
