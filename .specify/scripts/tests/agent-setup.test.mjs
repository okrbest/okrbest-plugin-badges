// spec-workflow v1.4.0
// Runs check-agent-setup.mjs against a temporary repository, fake agent CLIs and a fake home directory,
// so the result never depends on the plugins installed on the machine that runs the test.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { chmodSync, cpSync, mkdirSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { dirname, join, resolve } from 'node:path';
import { spawnSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';
import { AGENT_SKILL_DIRS } from '../lib/workflow-env.mjs';

const scripts = resolve(dirname(fileURLToPath(import.meta.url)), '..');
const SKILLS = ['specify', 'plan', 'tasks', 'implement', 'clarify', 'analyze', 'checklist', 'constitution', 'converge',
  'agent-context-update', 'sync'];
const claudePlugin = extra => JSON.stringify([
  { id: 'superpowers@claude-plugins-official', version: '7.0.2', scope: 'user', enabled: true, ...extra },
]);
const codexPlugins = (...installed) => JSON.stringify({ installed, available: [] });
const CODEX_SUPERPOWERS = { pluginId: 'superpowers@curated', name: 'superpowers', version: '7.0.1', installed: true, enabled: true };

// A value of null leaves that CLI off PATH.
function setup(t, { adopted = true, clis = {}, cursorFiles = true } = {}) {
  const dir = mkdtempSync(join(tmpdir(), 'spec-workflow agents '));
  t.after(() => rmSync(dir, { recursive: true, force: true }));
  const [repo, bin, home] = ['repo', 'bin', 'home'].map(name => join(dir, name));
  for (const path of [repo, bin, home]) mkdirSync(path);

  // Installed copy inside an adopted repository, or the standard's own copy when the repository is not adopted yet.
  const installed = adopted ? join(repo, '.specify/scripts') : join(dir, 'standard/scripts');
  mkdirSync(join(installed, 'lib'), { recursive: true });
  cpSync(join(scripts, 'check-agent-setup.mjs'), join(installed, 'check-agent-setup.mjs'));
  cpSync(join(scripts, 'lib/workflow-env.mjs'), join(installed, 'lib/workflow-env.mjs'));

  if (adopted) {
    writeFileSync(join(repo, '.specify/workflow.env'), [
      'WORKFLOW_MAIN_BRANCH=main', 'WORKFLOW_AGENTS="claude codex cursor-agent"', 'WORKFLOW_DEFAULT_AGENT=claude',
      'WORKFLOW_CONTEXT_FILES=AGENTS.md', 'WORKFLOW_PRESET_ID=project-workflow', 'WORKFLOW_DOC=docs/workflow.md',
      'WORKFLOW_FORK=true', 'UPSTREAM_REMOTE=upstream', 'UPSTREAM_BRANCH=main', 'UPSTREAM_MIRROR=upstream-main',
      'UPSTREAM_COMMIT_URL=https://example.invalid/owner/repo/commit', 'UPSTREAM_LEDGER=docs/ledger.md',
      "UPSTREAM_PROTECTED_PATHS='^AGENTS'", "UPSTREAM_MIGRATION_PATHS='^migrations/'",
    ].join('\n') + '\n');
    writeFileSync(join(repo, '.specify/integration.json'),
      JSON.stringify({ version: '1.4.5', installed_integrations: Object.keys(AGENT_SKILL_DIRS) }));
    for (const skillDir of Object.values(AGENT_SKILL_DIRS)) {
      for (const skill of SKILLS) {
        mkdirSync(join(repo, skillDir, `speckit-${skill}`), { recursive: true });
        writeFileSync(join(repo, skillDir, `speckit-${skill}`, 'SKILL.md'), '# skill\n');
      }
    }
  }

  const outputs = { specify: 'specify 1.4.5', claude: claudePlugin(), codex: codexPlugins(CODEX_SUPERPOWERS), ...clis };
  for (const [name, output] of Object.entries(outputs)) {
    if (output === null) continue;
    writeFileSync(join(bin, name), `#!/bin/sh\nprintf '%s\\n' '${output}'\n`);
    chmodSync(join(bin, name), 0o755);
  }
  if (cursorFiles) {
    const plugin = join(home, '.cursor/plugins/cache/public/superpowers/abc/.cursor-plugin');
    mkdirSync(plugin, { recursive: true });
    writeFileSync(join(plugin, 'plugin.json'), JSON.stringify({ name: 'superpowers', version: '6.1.1' }));
  }

  return {
    repo,
    run: (...args) => spawnSync(process.execPath, [join(installed, 'check-agent-setup.mjs'), ...args],
      { cwd: repo, env: { PATH: bin, HOME: home }, encoding: 'utf8' }),
  };
}

const row = (agent, item, state) => new RegExp(`^${agent}\\s+${item}\\s+${state}\\b`, 'm');

test('reports every configured agent as ready', t => {
  const result = setup(t).run();
  assert.equal(result.status, 0, result.stdout + result.stderr);
  assert.match(result.stdout, row('specify', 'cli', 'ok'));
  for (const agent of ['claude', 'codex', 'cursor-agent']) assert.match(result.stdout, row(agent, 'spec-kit', 'ok'));
  assert.match(result.stdout, /^claude\s+superpowers\s+ok\s+superpowers@claude-plugins-official 7\.0\.2/m);
  assert.match(result.stdout, /^codex\s+superpowers\s+ok\s+superpowers@curated 7\.0\.1/m);
});

test('Codex without the plugin in its plugin list is missing, whatever its configuration file says', t => {
  const result = setup(t, { clis: { codex: codexPlugins({ name: 'github', installed: true, enabled: true }) } }).run();
  assert.equal(result.status, 1);
  assert.match(result.stdout, /^codex\s+superpowers\s+missing\b.*\/plugins/m);
  assert.match(result.stdout, row('claude', 'superpowers', 'ok'));
});

test('a disabled Codex plugin is missing', t => {
  const result = setup(t, { clis: { codex: codexPlugins({ ...CODEX_SUPERPOWERS, enabled: false }) } }).run();
  assert.equal(result.status, 1);
  assert.match(result.stdout, /^codex\s+superpowers\s+missing\b.*disabled/m);
});

test('a Claude plugin enabled only for another project is missing here', t => {
  const elsewhere = claudePlugin({ scope: 'project', projectPath: join(tmpdir(), 'some-other-project') });
  const result = setup(t, { clis: { claude: elsewhere } }).run();
  assert.equal(result.status, 1);
  assert.match(result.stdout, row('claude', 'superpowers', 'missing'));
});

test('a Claude plugin enabled for this repository counts', t => {
  const fixture = setup(t);
  writeFileSync(join(fixture.repo, '../bin/claude'),
    `#!/bin/sh\nprintf '%s\\n' '${claudePlugin({ scope: 'project', projectPath: fixture.repo })}'\n`);
  assert.match(fixture.run().stdout, row('claude', 'superpowers', 'ok'));
});

test('an agent CLI that is not installed is missing unless --agents leaves it out', t => {
  const fixture = setup(t, { clis: { codex: null } });
  const all = fixture.run();
  assert.equal(all.status, 1);
  assert.match(all.stdout, /^codex\s+superpowers\s+missing\b.*not found/m);
  const narrowed = fixture.run('--agents', 'claude,cursor-agent');
  assert.equal(narrowed.status, 0, narrowed.stdout + narrowed.stderr);
  assert.doesNotMatch(narrowed.stdout, /^codex\b/m);
});

test('a project skill missing from one agent is reported by name', t => {
  const fixture = setup(t);
  rmSync(join(fixture.repo, '.agents/skills/speckit-plan'), { recursive: true });
  const result = fixture.run();
  assert.equal(result.status, 1);
  assert.match(result.stdout, /^codex\s+spec-kit\s+missing\s+10\/11 skills in \.agents\/skills; missing speckit-plan/m);
  assert.match(result.stdout, row('claude', 'spec-kit', 'ok'));
});

test('Cursor is never reported as ready or missing from files alone', t => {
  const found = setup(t).run();
  assert.match(found.stdout, /^cursor-agent\s+superpowers\s+check\s+plugin files found \(6\.1\.1\)/m);
  const none = setup(t, { cursorFiles: false }).run();
  assert.equal(none.status, 0, none.stdout + none.stderr);
  assert.match(none.stdout, /^cursor-agent\s+superpowers\s+check\s+no plugin files found.*\/add-plugin superpowers/m);
});

test('a repository without the workflow still gets the developer environment checked', t => {
  const result = setup(t, { adopted: false }).run();
  assert.equal(result.status, 0, result.stdout + result.stderr);
  assert.match(result.stdout, row('repository', 'workflow', 'check'));
  assert.doesNotMatch(result.stdout, /spec-kit/);
  for (const agent of ['claude', 'codex']) assert.match(result.stdout, row(agent, 'superpowers', 'ok'));
});

test('a specify CLI that differs from the scaffold, or is absent, asks for a check without failing', t => {
  const differs = setup(t, { clis: { specify: 'specify 1.5.0' } }).run();
  assert.equal(differs.status, 0, differs.stdout + differs.stderr);
  assert.match(differs.stdout, /^specify\s+cli\s+check\s+1\.5\.0, scaffold 1\.4\.5/m);
  assert.match(setup(t, { clis: { specify: null } }).run().stdout, /^specify\s+cli\s+check\s+not found/m);
});

test('rejects an unknown agent name', t => {
  const result = setup(t).run('--agents', 'claude,copilot');
  assert.equal(result.status, 1);
  assert.match(result.stderr, /unknown agent copilot/);
});
