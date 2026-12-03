// spec-workflow v1.4.0
import assert from 'node:assert/strict';
import { cpSync, existsSync, mkdirSync, mkdtempSync, readdirSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { dirname, join, resolve } from 'node:path';
import { spawnSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';
import { agentsOf, contextFilesOf, extraChecksOf, readWorkflowEnv, skillDirOf } from '../lib/workflow-env.mjs';

export const repoRoot = resolve(dirname(fileURLToPath(import.meta.url)), '../../..');
export const env = readWorkflowEnv(repoRoot);

// Copy only the portable workflow files into a fresh repository whose path contains a space.
export function copyWiredCheckout(t, prefix) {
  const dir = mkdtempSync(join(tmpdir(), `${prefix} `));
  t.after(() => rmSync(dir, { recursive: true, force: true }));
  const files = ['.specify', '.gitignore', 'CLAUDE.md', '.claude/CLAUDE.md', env.WORKFLOW_DOC, ...contextFilesOf(env), ...extraChecksOf(env).map(c => c.path)];
  for (const path of new Set(files)) {
    if (!existsSync(join(repoRoot, path))) continue;
    mkdirSync(dirname(join(dir, path)), { recursive: true });
    cpSync(join(repoRoot, path), join(dir, path), { recursive: true });
  }
  for (const agent of agentsOf(env)) {
    const root = skillDirOf(agent);
    if (!existsSync(join(repoRoot, root))) continue;
    for (const name of readdirSync(join(repoRoot, root)).filter(n => n.startsWith('speckit-'))) {
      cpSync(join(repoRoot, root, name), join(dir, root, name), { recursive: true });
    }
  }
  assert.equal(spawnSync('git', ['init', '-q', '-b', env.WORKFLOW_MAIN_BRANCH], { cwd: dir }).status, 0);
  return dir;
}

export function runWiring(dir) {
  return spawnSync('node', ['.specify/scripts/check-workflow-wiring.mjs'], { cwd: dir, encoding: 'utf8' });
}
