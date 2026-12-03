// spec-workflow v1.4.0
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { appendFileSync, chmodSync, existsSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { spawn, spawnSync } from 'node:child_process';
import { setTimeout as delay } from 'node:timers/promises';
import { copyWiredCheckout } from './fixture.mjs';

const script = '.specify/scripts/bash/upgrade-integrations.sh';

// A stand-in for the specify CLI that records each call. FAIL_ON lists calls (separated by |) that
// exit 1; SLEEP_ON names one call that blocks so a test can interrupt the script there.
function fakeSpecify(t) {
  const bin = mkdtempSync(join(tmpdir(), 'spec-workflow-fake-specify '));
  t.after(() => rmSync(bin, { recursive: true, force: true }));
  const log = join(bin, 'calls.log');
  writeFileSync(
    join(bin, 'specify'),
    [
      '#!/usr/bin/env bash',
      'echo "$*" >> "$LOG"',
      'if [[ "$*" == "${SLEEP_ON:-}" ]]; then sleep 30; fi',
      "IFS='|' read -ra fails <<< \"${FAIL_ON:-}\"",
      'for f in "${fails[@]}"; do if [[ "$*" == "$f" ]]; then exit 1; fi; done',
      'exit 0',
      '',
    ].join('\n'),
  );
  chmodSync(join(bin, 'specify'), 0o755);
  return { bin, log };
}

const envFor = ({ bin, log }, extra = {}) => ({ ...process.env, PATH: `${bin}:${process.env.PATH}`, LOG: log, ...extra });

function upgrade(dir, cli, { args = [], failOn = '' } = {}) {
  return spawnSync('bash', [script, ...args], { cwd: dir, encoding: 'utf8', env: envFor(cli, { FAIL_ON: failOn }) });
}

// Call-order tests pin the agent list so they hold in any adopted project; a later line wins in bash.
function pinAgents(dir, agents = 'claude codex', defaultAgent = 'claude') {
  appendFileSync(join(dir, '.specify/workflow.env'), `WORKFLOW_AGENTS="${agents}"\nWORKFLOW_DEFAULT_AGENT=${defaultAgent}\n`);
}

const calls = log => (existsSync(log) ? readFileSync(log, 'utf8').trim().split('\n') : []);

test('upgrades both integrations in order and ends on claude', t => {
  const dir = copyWiredCheckout(t, 'spec-workflow-upgrade');
  pinAgents(dir);
  const cli = fakeSpecify(t);
  upgrade(dir, cli);
  assert.deepEqual(calls(cli.log), [
    'integration use codex',
    'integration upgrade codex',
    'integration use claude',
    'integration upgrade claude --force',
  ]);
});

test('recompose mode forces the codex upgrade after a preset update', t => {
  const dir = copyWiredCheckout(t, 'spec-workflow-upgrade');
  pinAgents(dir);
  const cli = fakeSpecify(t);
  upgrade(dir, cli, { args: ['--recompose'] });
  assert.deepEqual(calls(cli.log).slice(0, 4), [
    'integration use codex',
    'integration upgrade codex --force',
    'integration use claude',
    'integration upgrade claude --force',
  ]);
});

test('unknown arguments are rejected before switching integrations', t => {
  const dir = copyWiredCheckout(t, 'spec-workflow-upgrade');
  pinAgents(dir);
  const cli = fakeSpecify(t);
  const result = upgrade(dir, cli, { args: ['--force'] });
  assert.equal(result.status, 2);
  assert.match(result.stderr, /Usage: upgrade-integrations\.sh \[--recompose\]/);
  assert.deepEqual(calls(cli.log), []);
});

test('restores claude as default when a step fails', t => {
  const dir = copyWiredCheckout(t, 'spec-workflow-upgrade');
  pinAgents(dir);
  const cli = fakeSpecify(t);
  const result = upgrade(dir, cli, { failOn: 'integration upgrade codex' });
  assert.notEqual(result.status, 0);
  assert.deepEqual(calls(cli.log), ['integration use codex', 'integration upgrade codex', 'integration use claude']);
});

test('reports a failed restore with the recovery command', t => {
  const dir = copyWiredCheckout(t, 'spec-workflow-upgrade');
  pinAgents(dir);
  const cli = fakeSpecify(t);
  const result = upgrade(dir, cli, { failOn: 'integration upgrade codex|integration use claude' });
  assert.notEqual(result.status, 0);
  assert.match(result.stderr, /Could not restore claude as the default integration/);
  assert.match(result.stderr, /specify integration use claude/);
});

for (const [signal, code] of [
  ['SIGTERM', 143],
  ['SIGHUP', 129],
  ['SIGINT', 130],
]) {
  test(`restores claude as default when interrupted by ${signal}`, async t => {
    const dir = copyWiredCheckout(t, 'spec-workflow-upgrade');
    pinAgents(dir);
    const cli = fakeSpecify(t);
    const child = spawn('bash', [script], {
      cwd: dir,
      env: envFor(cli, { SLEEP_ON: 'integration upgrade codex' }),
      detached: true,
      stdio: 'ignore',
    });
    const exited = new Promise(resolve => child.on('exit', (status, sig) => resolve({ status, sig })));
    for (let i = 0; i < 100 && !calls(cli.log).includes('integration upgrade codex'); i++) await delay(50);
    assert.deepEqual(calls(cli.log), ['integration use codex', 'integration upgrade codex']);
    process.kill(-child.pid, signal); // the whole group, as a closed terminal or job cancel would
    const { status } = await exited;
    assert.equal(status, code);
    assert.deepEqual(calls(cli.log), ['integration use codex', 'integration upgrade codex', 'integration use claude']);
  });
}

test('every non-default agent is upgraded before the default is re-recorded', t => {
  const dir = copyWiredCheckout(t, 'spec-workflow-upgrade');
  // A later line wins when bash sources the file, so this overrides the agent list.
  appendFileSync(join(dir, '.specify/workflow.env'), 'WORKFLOW_AGENTS="codex claude cursor-agent"\nWORKFLOW_DEFAULT_AGENT=claude\n');
  const cli = fakeSpecify(t);
  upgrade(dir, cli, { args: ['--recompose'] });
  assert.deepEqual(calls(cli.log).slice(0, 6), [
    'integration use codex',
    'integration upgrade codex --force',
    'integration use cursor-agent',
    'integration upgrade cursor-agent --force',
    'integration use claude',
    'integration upgrade claude --force',
  ]);
});

test('a default agent outside the agent list is refused before switching', t => {
  const dir = copyWiredCheckout(t, 'spec-workflow-upgrade');
  appendFileSync(join(dir, '.specify/workflow.env'), 'WORKFLOW_DEFAULT_AGENT=cursor-agent\nWORKFLOW_AGENTS="claude codex"\n');
  const cli = fakeSpecify(t);
  const result = upgrade(dir, cli);
  assert.equal(result.status, 1);
  assert.match(result.stderr, /WORKFLOW_DEFAULT_AGENT cursor-agent is not in WORKFLOW_AGENTS/);
  assert.deepEqual(calls(cli.log), []);
});

test('with the project configuration the run ends on the default agent and passes the wiring check', t => {
  const dir = copyWiredCheckout(t, 'spec-workflow-upgrade');
  const defaultAgent = /^WORKFLOW_DEFAULT_AGENT="?([a-z-]+)"?/m.exec(readFileSync(join(dir, '.specify/workflow.env'), 'utf8'))[1];
  const cli = fakeSpecify(t);
  const result = upgrade(dir, cli);
  assert.equal(result.status, 0, result.stderr);
  assert.deepEqual(calls(cli.log).slice(-2), [`integration use ${defaultAgent}`, `integration upgrade ${defaultAgent} --force`]);
  assert.match(result.stdout, /Workflow wiring OK/);
});
