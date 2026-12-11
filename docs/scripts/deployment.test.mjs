import test from 'node:test';
import assert from 'node:assert/strict';
import { existsSync, readFileSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const site = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const repo = path.resolve(site, '..');

test('docs deployments are explicit and separate from the API', () => {
  const docs = JSON.parse(readFileSync(path.join(site, 'vercel.json'), 'utf8'));
  const api = JSON.parse(readFileSync(path.join(repo, 'vercel.json'), 'utf8'));
  assert.equal(docs.framework, 'astro');
  assert.equal(docs.git.deploymentEnabled, false);
  assert.equal(docs.outputDirectory, 'dist');
  assert.equal(Object.hasOwn(docs, 'ignoreCommand'), false);
  assert.equal(api.git.deploymentEnabled.main, true);
  assert.ok(api.rewrites.some(({ source, destination }) => source === '/mcp' && destination === '/api/mcp'));
  assert.equal(existsSync(path.join(repo, '.github/workflows/docs-deploy.yml')), false);
});
