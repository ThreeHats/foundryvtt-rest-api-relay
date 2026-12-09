import { existsSync, mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";

import { buildModel, renderModule, type OpenApiDoc } from "./generate-core.js";

const mcpRoot = resolve(dirname(fileURLToPath(import.meta.url)), "..");
const specPath = resolve(mcpRoot, "..", "public", "openapi.json");
const outFile = resolve(mcpRoot, "src", "generated", "index.ts");

if (!existsSync(specPath)) {
  throw new Error(`No OpenAPI spec found at ${specPath}`);
}

const doc = JSON.parse(readFileSync(specPath, "utf8")) as OpenApiDoc;
const model = buildModel(doc);

mkdirSync(dirname(outFile), { recursive: true });
writeFileSync(outFile, renderModule(model));

const gatedCount = model.operations.filter((op) => op.destructive).length;
console.error(`[generate] spec: ${specPath}`);
console.error(
  `[generate] ${model.operations.length} operations -> ${model.safeTools.length} safe tools, ` +
    `${model.destructiveTools.length} tools with gated operations, ${gatedCount} gated operations`,
);
console.error(`[generate] wrote ${outFile}`);
