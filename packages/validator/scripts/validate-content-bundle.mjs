#!/usr/bin/env node
import { readFile } from 'node:fs/promises';
import { resolve } from 'node:path';
import { ContentBundleSchema } from '../../contract/dist/index.js';
import { validateContentBundle } from '../dist/index.js';

const input = process.argv[2];
if (!input) {
  console.error('Usage: node scripts/validate-content-bundle.mjs <content-bundle.json>');
  process.exit(2);
}

const file = resolve(process.cwd(), input);
let raw;
try {
  raw = JSON.parse(await readFile(file, 'utf8'));
} catch (error) {
  console.error(`Cannot read/parse ${file}: ${error instanceof Error ? error.message : String(error)}`);
  process.exit(2);
}

const parsed = ContentBundleSchema.safeParse(raw);
if (!parsed.success) {
  console.error(`ContentBundle schema validation failed: ${parsed.error.issues.length} error(s)`);
  for (const issue of parsed.error.issues) {
    const path = issue.path.length ? issue.path.join('.') : '<root>';
    console.error(`- ${path}: ${issue.message}`);
  }
  process.exit(1);
}

const issues = validateContentBundle(parsed.data);
if (issues.length) {
  console.error(`ContentBundle relationship validation failed: ${issues.length} error(s)`);
  for (const issue of issues) console.error(`- ${issue.code} ${issue.path}: ${issue.message}`);
  process.exit(1);
}

console.log(`OK: ${input}`);
console.log(`  concepts:    ${parsed.data.concepts.length}`);
console.log(`  evidence:    ${parsed.data.concepts.reduce((n, c) => n + c.definition.evidence.length, 0)}`);
console.log(`  mechanics:   ${parsed.data.mechanics.length}`);
console.log(`  capabilities:${parsed.data.capabilities.length}`);
console.log(`  variants:    ${parsed.data.variants.length}`);
