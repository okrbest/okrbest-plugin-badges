// spec-workflow v1.4.0
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { spawnSync } from 'node:child_process';
import { agentsOf, contextFilesOf, isFork, readWorkflowEnv, skillDirOf } from '../lib/workflow-env.mjs';

const BASE = [
  'WORKFLOW_MAIN_BRANCH=main',
  'WORKFLOW_AGENTS="claude codex"',
  'WORKFLOW_DEFAULT_AGENT=claude',
  'WORKFLOW_CONTEXT_FILES=AGENTS.md',
  'WORKFLOW_PRESET_ID=project-workflow',
  'WORKFLOW_DOC=docs/workflow.md',
  'WORKFLOW_FORK=false',
];
const FORK = [
  'UPSTREAM_REMOTE=upstream',
  'UPSTREAM_BRANCH=main',
  'UPSTREAM_MIRROR=upstream-main',
  'UPSTREAM_COMMIT_URL=https://example.invalid/owner/repo/commit',
  'UPSTREAM_LEDGER=docs/upstream/ledger.md',
  "UPSTREAM_PROTECTED_PATHS='^(\\.github/workflows/)|^(AGENTS\\.md)$'",
  "UPSTREAM_MIGRATION_PATHS='(migrations/)'",
];

function repo(t, lines) {
  const root = mkdtempSync(join(tmpdir(), 'spec-workflow env '));
  t.after(() => rmSync(root, { recursive: true, force: true }));
  mkdirSync(join(root, '.specify'));
  writeFileSync(join(root, '.specify/workflow.env'), lines.join('\n') + '\n');
  return root;
}

test('reads quoted and unquoted values, comments and blank lines', t => {
  const root = repo(t, [
    '# comment line',
    '',
    ...BASE,
    'WORKFLOW_PROJECT_NAME="Example App"   # trailing comment',
    "WORKFLOW_EXTRA_CHECKS='.prettierignore|.specify/;notes.md|a \"quoted\" word'",
    'ESCAPED="a \\"b\\" \\$HOME \\\\ c"',
  ]);
  const env = readWorkflowEnv(root);
  assert.equal(env.WORKFLOW_PROJECT_NAME, 'Example App');
  assert.equal(env.WORKFLOW_AGENTS, 'claude codex');
  assert.equal(env.WORKFLOW_EXTRA_CHECKS, '.prettierignore|.specify/;notes.md|a "quoted" word');
  assert.equal(env.ESCAPED, 'a "b" $HOME \\ c');
  assert.deepEqual(agentsOf(env), ['claude', 'codex']);
  assert.deepEqual(contextFilesOf(env), ['AGENTS.md']);
  assert.equal(isFork(env), false);
  assert.equal(skillDirOf('codex'), '.agents/skills');
});

test('bash source reads the same values', t => {
  const root = repo(t, [...BASE, ...FORK.map(line => line.replace('WORKFLOW_FORK=false', ''))]);
  const env = readWorkflowEnv(root);
  for (const key of ['WORKFLOW_AGENTS', 'UPSTREAM_PROTECTED_PATHS', 'UPSTREAM_COMMIT_URL']) {
    const r = spawnSync('bash', ['-c', `set -eu; source .specify/workflow.env; printf '%s' "$${key}"`], { cwd: root, encoding: 'utf8' });
    assert.equal(r.status, 0, r.stderr);
    assert.equal(r.stdout, env[key], key);
  }
});

test('missing or empty required keys are errors', t => {
  for (const key of ['WORKFLOW_MAIN_BRANCH', 'WORKFLOW_AGENTS', 'WORKFLOW_DOC']) {
    const lines = BASE.map(line => (line.startsWith(`${key}=`) ? `${key}=""` : line));
    assert.throws(() => readWorkflowEnv(repo(t, lines)), new RegExp(`workflow.env: missing ${key}`));
  }
  assert.throws(() => readWorkflowEnv(repo(t, BASE.filter(l => !l.startsWith('WORKFLOW_FORK=')))), /missing WORKFLOW_FORK/);
});

test('fork keys are required only when WORKFLOW_FORK is true', t => {
  const forkOn = BASE.map(line => (line === 'WORKFLOW_FORK=false' ? 'WORKFLOW_FORK=true' : line));
  assert.throws(() => readWorkflowEnv(repo(t, forkOn)), /missing UPSTREAM_REMOTE/);
  const env = readWorkflowEnv(repo(t, [...forkOn, ...FORK]));
  assert.equal(isFork(env), true);
  assert.equal(env.UPSTREAM_PROTECTED_PATHS, '^(\\.github/workflows/)|^(AGENTS\\.md)$');
});

test('unknown agents, a default outside the list and a bad fork flag are errors', t => {
  const env = lines => readWorkflowEnv(repo(t, lines));
  assert.throws(() => agentsOf(env(BASE.map(l => (l.startsWith('WORKFLOW_AGENTS=') ? 'WORKFLOW_AGENTS="claude zed"' : l)))), /unknown agent zed/);
  assert.throws(() => agentsOf(env(BASE.map(l => (l.startsWith('WORKFLOW_DEFAULT_AGENT=') ? 'WORKFLOW_DEFAULT_AGENT=cursor-agent' : l)))), /default agent cursor-agent is not in WORKFLOW_AGENTS/);
  assert.throws(() => isFork(env(BASE.map(l => (l === 'WORKFLOW_FORK=false' ? 'WORKFLOW_FORK=yes' : l)))), /WORKFLOW_FORK must be true or false/);
});

test('an unquoted value with spaces is rejected, as bash would misread it', t => {
  assert.throws(() => readWorkflowEnv(repo(t, [...BASE, 'WORKFLOW_PROJECT_NAME=Example App'])), /line \d+: quote the value of WORKFLOW_PROJECT_NAME/);
});
