// spec-workflow v1.4.0
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { appendFileSync, readFileSync, rmSync, symlinkSync, writeFileSync } from 'node:fs';
import { createHash } from 'node:crypto';
import { join } from 'node:path';
import { agentsOf, contextFilesOf, isFork, skillDirOf } from '../lib/workflow-env.mjs';
import { copyWiredCheckout, env, runWiring } from './fixture.mjs';

const agents = agentsOf(env);
const fork = isFork(env);
const others = agents.filter(agent => agent !== env.WORKFLOW_DEFAULT_AGENT);
const PREFIX = 'spec-workflow-wiring';

const failsWith = (result, pattern) => {
  assert.notEqual(result.status, 0, 'wiring check should fail');
  assert.match(result.stderr, pattern);
};
const edit = (dir, path, change) => writeFileSync(join(dir, path), change(readFileSync(join(dir, path), 'utf8')));

test('workflow works in another checkout without the global CLI', t => {
  const result = runWiring(copyWiredCheckout(t, PREFIX));
  assert.equal(result.status, 0, result.stderr);
  assert.match(result.stdout, new RegExp(`${agents.length} integrations × \\d+ skills`));
});

test('mismatched scaffold versions fail validation', t => {
  const dir = copyWiredCheckout(t, PREFIX);
  const agent = env.WORKFLOW_DEFAULT_AGENT;
  edit(dir, `.specify/integrations/${agent}.manifest.json`, text => JSON.stringify({ ...JSON.parse(text), version: '0.0.0' }));
  failsWith(runWiring(dir), new RegExp(`${agent}: scaffold version mismatch`));
});

test('empty manifest file lists cannot disable hash verification', t => {
  const dir = copyWiredCheckout(t, PREFIX);
  edit(dir, `.specify/integrations/${env.WORKFLOW_DEFAULT_AGENT}.manifest.json`, text =>
    JSON.stringify({ ...JSON.parse(text), files: {} }));
  failsWith(runWiring(dir), /manifest has no managed files/);
});

test('a missing converge overlay fails validation', t => {
  const dir = copyWiredCheckout(t, PREFIX);
  rmSync(join(dir, '.specify/workflows/overlays'), { recursive: true, force: true });
  failsWith(runWiring(dir), /project-converge.*missing/);
});

test('Claude must have an explicit instruction entry point', t => {
  if (!agents.includes('claude')) return t.skip('no claude agent');
  const dir = copyWiredCheckout(t, PREFIX);
  edit(dir, '.specify/workflow.env', text => text.replace(/^WORKFLOW_CONTEXT_FILES=.*$/m, 'WORKFLOW_CONTEXT_FILES=AGENTS.md'));
  writeFileSync(join(dir, 'CLAUDE.md'), '# Existing Claude rules\n');
  failsWith(runWiring(dir), /claude:.*CLAUDE\.md/);
});

test('Claude can import the shared AGENTS.md without duplicating its contents', t => {
  if (!agents.includes('claude') || !contextFilesOf(env).includes('AGENTS.md')) return t.skip('needs Claude and AGENTS.md');
  const dir = copyWiredCheckout(t, PREFIX);
  edit(dir, '.specify/workflow.env', text => text.replace(/^WORKFLOW_CONTEXT_FILES=.*$/m, 'WORKFLOW_CONTEXT_FILES=AGENTS.md'));
  writeFileSync(join(dir, 'CLAUDE.md'), '@AGENTS.md\n\n# Claude-specific rules\n');
  writeFileSync(join(dir, '.specify/extensions/agent-context/agent-context-config.yml'), 'context_file: AGENTS.md\ncontext_files: []\n');
  const result = runWiring(dir);
  assert.equal(result.status, 0, result.stderr);
});

test('handoff instructions cannot disappear while their marker remains', t => {
  const dir = copyWiredCheckout(t, PREFIX);
  edit(dir, contextFilesOf(env)[0], text => text.replaceAll('writing-plans', 'other-plans'));
  failsWith(runWiring(dir), /missing writing-plans/);
});

test('constitution must remain in the brainstorming handoff', t => {
  const dir = copyWiredCheckout(t, PREFIX);
  edit(dir, contextFilesOf(env)[0], text => text.replaceAll('speckit-constitution', 'other-constitution'));
  failsWith(runWiring(dir), /missing speckit-constitution/);
});

for (const file of [...contextFilesOf(env), env.WORKFLOW_DOC]) {
  test(`${file}: request routing cannot disappear`, t => {
    const dir = copyWiredCheckout(t, PREFIX);
    edit(dir, file, text => text.replace(/<!-- spec-workflow v[\d.]+: routing -->/, ''));
    failsWith(runWiring(dir), /missing the request routing rule/);
  });

  test(`${file}: routing must retain escalation even when its marker remains`, t => {
    const dir = copyWiredCheckout(t, PREFIX);
    edit(dir, file, text => text.replaceAll('재분류:', 'removed escalation:'));
    failsWith(runWiring(dir), /missing 재분류:/);
  });
}

for (const agent of agents) for (const skill of ['plan', 'implement']) {
  test(`${agent}: ${skill} must retain routing after regeneration`, t => {
    const dir = copyWiredCheckout(t, PREFIX);
    const path = `${skillDirOf(agent)}/speckit-${skill}/SKILL.md`;
    edit(dir, path, text => text.replaceAll('Request routing', 'removed routing'));
    edit(dir, `.specify/integrations/${agent}.manifest.json`, text => {
      const manifest = JSON.parse(text);
      manifest.files[path] = createHash('sha256').update(readFileSync(join(dir, path))).digest('hex');
      return JSON.stringify(manifest);
    });
    const result = runWiring(dir);
    failsWith(result, /missing Request routing/);
    assert.doesNotMatch(result.stderr, /managed file differs/);
  });
}

for (const skill of ['using-git-worktrees', 'subagent-driven-development', 'executing-plans',
  'requesting-code-review', 'receiving-code-review', 'finishing-a-development-branch']) {
  test(`implementation discipline must connect ${skill}`, t => {
    const dir = copyWiredCheckout(t, PREFIX);
    edit(dir, '.specify/implementation-discipline.md', text => text.replaceAll(skill, 'removed-skill'));
    failsWith(runWiring(dir), new RegExp(`implementation-discipline\\.md: missing ${skill}`));
  });
}

for (const agent of agents) test(`${agent}: implementation must keep the Spec Kit execution adapter`, t => {
  const dir = copyWiredCheckout(t, PREFIX);
  const path = `${skillDirOf(agent)}/speckit-implement/SKILL.md`;
  edit(dir, path, text => text.replaceAll('Spec Kit execution adapter', 'removed adapter'));
  // Updating the hash models a successful regeneration with a broken preset.
  edit(dir, `.specify/integrations/${agent}.manifest.json`, text => {
    const manifest = JSON.parse(text);
    manifest.files[path] = createHash('sha256').update(readFileSync(join(dir, path))).digest('hex');
    return JSON.stringify(manifest);
  });
  failsWith(runWiring(dir), /missing Spec Kit execution adapter/);
});

test('a disabled converge overlay fails validation', t => {
  const dir = copyWiredCheckout(t, PREFIX);
  appendFileSync(join(dir, '.specify/workflows/overlays/speckit/project-converge.yml'), '\nenabled: false\n');
  failsWith(runWiring(dir), /project-converge.*disabled/);
});

test('edited managed files fail even if wiring markers remain', t => {
  const dir = copyWiredCheckout(t, PREFIX);
  appendFileSync(join(dir, '.specify/scripts/bash/setup-plan.sh'), '\n# Unrecorded modification\n');
  failsWith(runWiring(dir), /setup-plan\.sh: managed file differs from manifest/);
});

test('dangling external symlinks fail portability validation', t => {
  const dir = copyWiredCheckout(t, PREFIX);
  symlinkSync('/nonexistent-workflow-root/memory', join(dir, '.specify/memory/external'));
  failsWith(runWiring(dir), /\.specify\/memory\/external: external symlink/);
});

for (const agent of others) test(`${agent}: losing project composition fails validation`, t => {
  // A plain `specify integration upgrade <agent>` rewrites the skill and its manifest hash together.
  const dir = copyWiredCheckout(t, PREFIX);
  const skill = `${skillDirOf(agent)}/speckit-plan/SKILL.md`;
  const original = readFileSync(join(dir, skill), 'utf8');
  const stripped = original.replace(/<!-- spec-workflow v[\d.]+: project -->[\s\S]*?take precedence over any exemption in them\.\n/, '');
  assert.notEqual(stripped, original, 'fixture must remove the composed block');
  writeFileSync(join(dir, skill), stripped);
  edit(dir, `.specify/integrations/${agent}.manifest.json`, text => {
    const manifest = JSON.parse(text);
    manifest.files[skill] = createHash('sha256').update(stripped).digest('hex');
    return JSON.stringify(manifest);
  });
  const result = runWiring(dir);
  failsWith(result, new RegExp(`${skill.replaceAll('.', '\\.')}: missing the project composition marker`));
  assert.doesNotMatch(result.stderr, /managed file differs/);
});

test('broad agent ignore exceptions fail validation', t => {
  if (!agents.includes('claude')) return t.skip('no claude agent');
  const dir = copyWiredCheckout(t, PREFIX);
  appendFileSync(join(dir, '.gitignore'), '!/.claude/**\n');
  failsWith(runWiring(dir), /\.claude\/settings\.local\.json: local agent file is not ignored/);
});

test('personal paths in saved instructions fail validation', t => {
  const dir = copyWiredCheckout(t, PREFIX);
  const leak = ['', 'home', 'someone', 'work', ''].join('/');
  appendFileSync(join(dir, env.WORKFLOW_DOC), `\nSee ${leak}notes.\n`);
  failsWith(runWiring(dir), new RegExp(`${env.WORKFLOW_DOC.replaceAll('.', '\\.')}: personal path found`));
});

test('a removed handoff rule in a context file fails validation', t => {
  const dir = copyWiredCheckout(t, PREFIX);
  const file = contextFilesOf(env)[0];
  edit(dir, file, text => text.replace(/<!-- spec-workflow v[\d.]+: handoff -->/, ''));
  failsWith(runWiring(dir), new RegExp(`${file.replaceAll('.', '\\.')}: missing the handoff rule`));
});

test('a sentence that calls the discipline automatic fails validation', t => {
  const dir = copyWiredCheckout(t, PREFIX);
  appendFileSync(join(dir, env.WORKFLOW_DOC), '\n구현 중에는 규율이 자동으로 지켜지는 구조다.\n');
  failsWith(runWiring(dir), new RegExp(`${env.WORKFLOW_DOC.replaceAll('.', '\\.')}: forbidden phrase "자동으로 지켜지는"`));
});

test('an unfilled template marker fails validation', t => {
  const dir = copyWiredCheckout(t, PREFIX);
  appendFileSync(join(dir, '.specify/memory/constitution.md'), '\n<!-- PROJECT: fill me -->\n{{WORKFLOW_DOC}}\n');
  const result = runWiring(dir);
  failsWith(result, /\.specify\/memory\/constitution\.md: unfilled PROJECT marker/);
  assert.match(result.stderr, /\.specify\/memory\/constitution\.md: unrendered \{\{placeholder\}\}/);
});

test('agent-context pointing at other context files fails validation', t => {
  const dir = copyWiredCheckout(t, PREFIX);
  edit(dir, '.specify/extensions/agent-context/agent-context-config.yml', text =>
    text.replace(/^context_file:.*$/m, 'context_file: OTHER.md').replace(/^context_files:[\s\S]*?(?=^\S|$(?![\s\S]))/m, 'context_files: []\n'),
  );
  failsWith(runWiring(dir), /agent-context: context files .* do not match WORKFLOW_CONTEXT_FILES/);
});

test('a standalone project does not need the upstream sync module', t => {
  const dir = copyWiredCheckout(t, PREFIX);
  if (fork) {
    edit(dir, '.specify/workflow.env', text => text.replace(/^WORKFLOW_FORK=.*$/m, 'WORKFLOW_FORK="false"'));
    for (const agent of agents) rmSync(join(dir, skillDirOf(agent), 'speckit-sync'), { recursive: true, force: true });
  }
  const result = runWiring(dir);
  assert.equal(result.status, 0, result.stderr);
  assert.match(result.stdout, /standalone/);
});

test('sync skill drift between agents fails validation', t => {
  if (!fork || agents.length < 2) return t.skip('needs the fork module and two agents');
  const dir = copyWiredCheckout(t, PREFIX);
  appendFileSync(join(dir, skillDirOf(agents[0]), 'speckit-sync/SKILL.md'), '\nOne agent only.\n');
  failsWith(runWiring(dir), /speckit-sync differs between agents/);
});

test('sync skills that do not name the upstream ledger fail validation', t => {
  if (!fork) return t.skip('needs the fork module');
  const dir = copyWiredCheckout(t, PREFIX);
  for (const agent of agents) {
    edit(dir, `${skillDirOf(agent)}/speckit-sync/SKILL.md`, text => text.replaceAll(env.UPSTREAM_LEDGER, 'the ledger'));
  }
  failsWith(runWiring(dir), new RegExp(`speckit-sync/SKILL\\.md: missing ${env.UPSTREAM_LEDGER.replaceAll('.', '\\.')}`));
});

test('a fork whose context files or preset templates lack the fork lines fails validation', t => {
  if (!fork) return t.skip('needs the fork module');
  const dir = copyWiredCheckout(t, PREFIX);
  const file = contextFilesOf(env)[0];
  edit(dir, file, text => text.replaceAll('.specify/upstream-policy.md', 'the policy'));
  const presetDir = `.specify/presets/${env.WORKFLOW_PRESET_ID}`;
  edit(dir, `${presetDir}/templates/tasks.md`, text => text.replace(/^.*원본 SHA.*\n/m, ''));
  edit(dir, `${presetDir}/templates/plan.md`, text => text.replace(/^.*원본 충돌 가능성.*\n/m, ''));
  const result = runWiring(dir);
  failsWith(result, new RegExp(`${file.replaceAll('.', '\\.')}: missing \\.specify/upstream-policy\\.md`));
  assert.match(result.stderr, /templates\/tasks\.md: missing 원본 SHA/);
  assert.match(result.stderr, /templates\/plan\.md: missing 원본 충돌 가능성/);
});
