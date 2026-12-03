// spec-workflow v1.4.0
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { chmodSync, existsSync, mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { dirname, join, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import { spawnSync } from 'node:child_process';

const script = resolve(dirname(fileURLToPath(import.meta.url)), '../bash/upstream-sync.sh');
const LEDGER = 'spec-docs/upstream/upstream-unmerged-commits.md';
const COMMIT_URL = 'https://example.invalid/owner/repo/commit/';

// An "upstream" repository and a fork cloned from it, both under a path that contains a space.
function fixture(t, { main = 'main', mirror = 'upstream-main', remote = 'upstream', upstreamBranch = 'main' } = {}) {
  const root = mkdtempSync(join(tmpdir(), 'spec-workflow sync-'));
  t.after(() => rmSync(root, { recursive: true, force: true }));
  const up = join(root, 'up stream');
  const fork = join(root, 'fork');
  const gitIn = cwd => (...args) => {
    const r = spawnSync('git', args, { cwd, encoding: 'utf8' });
    assert.equal(r.status, 0, `git ${args.join(' ')}: ${r.stderr}`);
    return r.stdout.trim();
  };
  const configure = git => {
    git('config', 'user.name', 'Workflow test');
    git('config', 'user.email', 'workflow@example.invalid');
    git('config', 'commit.gpgsign', 'false');
  };
  mkdirSync(up);
  const upGit = gitIn(up);
  upGit('init', '-q', '-b', upstreamBranch);
  configure(upGit);
  writeFileSync(join(up, 'README.md'), 'base\n');
  upGit('add', '-A');
  upGit('commit', '-q', '-m', 'base');
  assert.equal(spawnSync('git', ['clone', '-q', up, fork]).status, 0);
  const git = gitIn(fork);
  configure(git);
  git('remote', 'rename', 'origin', remote);
  if (main !== upstreamBranch) git('branch', '-m', upstreamBranch, main);
  git('branch', '-q', mirror, `${remote}/${upstreamBranch}`);
  mkdirSync(join(fork, '.specify'), { recursive: true });
  writeFileSync(
    join(fork, '.specify/workflow.env'),
    [
      `WORKFLOW_MAIN_BRANCH=${main}`,
      'WORKFLOW_AGENTS=claude',
      'WORKFLOW_DEFAULT_AGENT=claude',
      'WORKFLOW_CONTEXT_FILES=AGENTS.md',
      'WORKFLOW_PRESET_ID=project-workflow',
      'WORKFLOW_DOC=docs/workflow.md',
      'WORKFLOW_FORK=true',
      `UPSTREAM_REMOTE=${remote}`,
      `UPSTREAM_BRANCH=${upstreamBranch}`,
      `UPSTREAM_MIRROR=${mirror}`,
      `UPSTREAM_COMMIT_URL=${COMMIT_URL.slice(0, -1)}`,
      `UPSTREAM_LEDGER=${LEDGER}`,
      "UPSTREAM_PROTECTED_PATHS='^(server/alembic/versions/|\\.github/workflows/)'",
      "UPSTREAM_MIGRATION_PATHS='(alembic/versions/|migrations/)'",
    ].join('\n') + '\n',
  );
  git('add', '.specify/workflow.env');
  git('commit', '-q', '-m', 'workflow config');

  const writeIn = (dir, files) => {
    for (const [path, text] of Object.entries(files)) {
      mkdirSync(dirname(join(dir, path)), { recursive: true });
      writeFileSync(join(dir, path), text);
    }
  };
  // Commit in the upstream repository; returns the full hash.
  const upstreamCommit = (message, files = { [`notes/${Date.now()}-${Math.random()}.txt`]: 'x\n' }) => {
    writeIn(up, files);
    upGit('add', '-A');
    upGit('commit', '-q', '-m', message);
    return upGit('rev-parse', 'HEAD');
  };
  // An empty fork commit whose message carries the given text (trailers, references).
  const forkNote = message => git('commit', '-q', '--allow-empty', '-m', message);
  const run = (args, env = {}) =>
    spawnSync('bash', [script, ...args], { cwd: fork, encoding: 'utf8', env: { ...process.env, ...env } });
  const ledger = () => (existsSync(join(fork, LEDGER)) ? readFileSync(join(fork, LEDGER), 'utf8') : null);
  return { root, up, fork, git, upGit, upstreamCommit, forkNote, run, ledger, writeIn };
}

const USAGE = /Usage: upstream-sync\.sh update \| status \| next \[n\] \| signals <hash> \| exclude <hash> <reason> \| to-spec <hash> <spec>/;

test('usage errors exit 2, including the removed merge-based prepare command', t => {
  const { run } = fixture(t);
  for (const args of [[], ['bogus'], ['prepare', 'sync/upstream-test']]) {
    const result = run(args);
    assert.equal(result.status, 2, `${args.join(' ')} should be a usage error`);
    assert.match(result.stderr, USAGE);
  }
});


// ---------- helpers for ledger assertions ----------

const section = (text, title) => {
  const start = text.indexOf(`\n## ${title}\n`);
  assert.notEqual(start, -1, `missing section ${title}`);
  const rest = text.slice(start + 1);
  const end = rest.indexOf('\n## ', 1);
  return end === -1 ? rest : rest.slice(0, end);
};
const linkPattern = new RegExp(`${COMMIT_URL.replace(/[.*+?^${}()|[\]\\/]/g, '\\$&')}([0-9a-f]{40})`, 'g');
const hashesIn = text => [...text.matchAll(linkPattern)].map(m => m[1]);
const pendingIn = text => hashesIn(section(text, '미반영 커밋'));
// A table row must never follow a blank line unless it is a header row (next line is the separator).
const assertTablesContiguous = text => {
  const lines = text.split('\n');
  lines.forEach((line, i) => {
    if (line.startsWith('|') && i > 0 && lines[i - 1] === '') {
      assert.match(lines[i + 1] ?? '', /^\|---/, `table row separated by a blank line: ${line}`);
    }
  });
};

// ---------- User Story 1: accurate pending list ----------

test('update fast-forwards the mirror, tracks upstream/main and lists pending commits oldest first', t => {
  const f = fixture(t);
  f.git('branch', '--unset-upstream', 'upstream-main');
  const c1 = f.upstreamCommit('one');
  const c2 = f.upstreamCommit('two');
  const c3 = f.upstreamCommit('three');
  const result = f.run(['update']);
  assert.equal(result.status, 0, result.stderr);
  assert.match(result.stdout, /updated: spec-docs\/upstream\/upstream-unmerged-commits\.md \(pending 3\)/);
  assert.equal(f.git('rev-parse', 'upstream-main'), c3);
  assert.equal(f.git('rev-parse', '--abbrev-ref', 'upstream-main@{upstream}'), 'upstream/main');
  assert.deepEqual(pendingIn(f.ledger()), [c1, c2, c3]);
  assert.match(f.ledger(), /^- 남은 커밋: 3개$/m);
});

test('a failed fetch stops the update and leaves mirror and ledger untouched', t => {
  const f = fixture(t);
  const mirror = f.git('rev-parse', 'upstream-main');
  f.upstreamCommit('unreachable');
  f.git('remote', 'set-url', 'upstream', join(f.root, 'missing remote'));
  const result = f.run(['update']);
  assert.equal(result.status, 1);
  assert.match(result.stderr, /fetch failed; mirror and ledger unchanged\./);
  assert.equal(f.git('rev-parse', 'upstream-main'), mirror);
  assert.equal(f.ledger(), null);
});

test('a diverged mirror is refused rather than reset', t => {
  const f = fixture(t);
  f.git('switch', '-q', 'upstream-main');
  f.forkNote('local commit on the mirror');
  const local = f.git('rev-parse', 'HEAD');
  f.git('switch', '-q', 'main');
  f.upstreamCommit('upstream moved on');
  const result = f.run(['update']);
  assert.equal(result.status, 1);
  assert.match(result.stderr, /upstream-main diverged; inspect it manually\. No reset performed\./);
  assert.equal(f.git('rev-parse', 'upstream-main'), local);
  assert.equal(f.ledger(), null);
});

test('a mirror checked out in another worktree cannot be moved', t => {
  const f = fixture(t);
  const mirror = f.git('rev-parse', 'upstream-main');
  f.git('worktree', 'add', '-q', join(f.root, 'mirror tree'), 'upstream-main');
  f.upstreamCommit('upstream moved on');
  const result = f.run(['update']);
  assert.equal(result.status, 1);
  assert.match(result.stderr, /upstream-main is checked out in a worktree\./);
  assert.equal(f.git('rev-parse', 'upstream-main'), mirror);
  assert.equal(f.ledger(), null);
});

test('fork trailers subtract cherry-picked, adapted and Upstream-linked commits', t => {
  const f = fixture(t);
  const [c1, c2, c3, c4] = ['a', 'b', 'c', 'd'].map(name => f.upstreamCommit(`upstream ${name}`));
  f.git('switch', '-q', '-c', 'sync/upstream-test');
  f.forkNote(`pick a\n\n(cherry picked from commit ${c1})`);
  f.forkNote(`adapt b\n\nfork tweak\n\n(cherry picked from commit ${c2}, adapted for this fork)`);
  f.forkNote(`port c\n\nUpstream: ${COMMIT_URL}${c3}`);
  const result = f.run(['update']);
  assert.equal(result.status, 0, result.stderr);
  assert.deepEqual(pendingIn(f.ledger()), [c4]);
});

test('upstream self-references and partial trailers do not subtract', t => {
  const f = fixture(t);
  const c1 = f.upstreamCommit('original fix');
  const c2 = f.upstreamCommit(`backport\n\n(cherry picked from commit ${c1})\nUpstream: ${COMMIT_URL}${c1}`);
  f.git('switch', '-q', '-c', 'sync/upstream-test');
  f.forkNote(`docs only\n\nUpstream-partial: ${COMMIT_URL}${c1}`);
  const result = f.run(['update']);
  assert.equal(result.status, 0, result.stderr);
  assert.deepEqual(pendingIn(f.ledger()), [c1, c2]);
});

test('a reverted upstream pick becomes pending and a later reapplication processes it again', t => {
  const f = fixture(t);
  const hash = f.upstreamCommit('fix');
  assert.equal(f.run(['update']).status, 0);
  f.git('switch', '-q', '-c', 'sync/upstream-test');
  f.git('cherry-pick', '-x', hash);
  const picked = f.git('rev-parse', 'HEAD');
  f.git('revert', '--no-edit', picked);
  f.git('commit', '--amend', '--no-edit', '--trailer', `Upstream-Revert: ${COMMIT_URL}${hash}`);
  assert.equal(f.run(['next']).stdout.split('\t')[0], hash);
  f.git('cherry-pick', '-x', hash);
  assert.equal(f.run(['next']).stdout, '');
});

test('parents precede children even when upstream commit clocks disagree across a merge', t => {
  const f = fixture(t);
  const tree = f.upGit('rev-parse', 'HEAD^{tree}');
  const commit = (name, year, parents) => {
    const r = spawnSync('git', ['commit-tree', tree, ...parents.flatMap(p => ['-p', p]), '-m', name], {
      cwd: f.up, encoding: 'utf8', env: { ...process.env, GIT_AUTHOR_DATE: `${year}-01-01T00:00:00Z`, GIT_COMMITTER_DATE: `${year}-01-01T00:00:00Z` },
    });
    assert.equal(r.status, 0, r.stderr);
    return r.stdout.trim();
  };
  const a = commit('parent', 2030, [f.upGit('rev-parse', 'HEAD')]);
  const b = commit('child', 2020, [a]);
  const c = commit('side', 2025, [a]);
  const merge = commit('merge', 2035, [b, c]);
  f.upGit('update-ref', 'refs/heads/main', merge);
  assert.equal(f.run(['update']).status, 0);
  const pending = pendingIn(f.ledger());
  for (const [parent, child] of [[a, b], [a, c], [b, merge], [c, merge]]) {
    assert.ok(pending.indexOf(parent) < pending.indexOf(child), `${parent} must precede ${child}`);
  }
});

test('signals exposes changes introduced only by a merge', t => {
  const f = fixture(t);
  f.upGit('switch', '-q', '-c', 'side');
  f.upstreamCommit('side change', { 'side.txt': 'side\n' });
  f.upGit('switch', '-q', 'main');
  f.upstreamCommit('main change', { 'main.txt': 'main\n' });
  f.upGit('merge', '--no-ff', '--no-commit', 'side');
  f.writeIn(f.up, { 'merge-only.txt': 'must not disappear\n' });
  f.upGit('add', '-A');
  f.upGit('commit', '-q', '-m', 'merge with extra changes');
  const hash = f.upGit('rev-parse', 'HEAD');
  assert.equal(f.run(['update']).status, 0);
  const result = f.run(['signals', hash]);
  assert.equal(result.status, 0, result.stderr);
  assert.match(signalSection(result.stdout, 'MERGE REVIEW').join('\n'), /merge-only\.txt/);
});

test('a commit recorded twice is subtracted once and appendix rows survive regeneration', t => {
  const f = fixture(t);
  const c1 = f.upstreamCommit('one');
  const c2 = f.upstreamCommit('two');
  f.git('switch', '-q', '-c', 'sync/upstream-test');
  assert.equal(f.run(['update']).status, 0);
  const header = '## 제외된 커밋\n\n| 커밋 | 제목 | 사유 |\n|---|---|---|\n';
  assert.ok(f.ledger().includes(header), 'empty exclusion table has the contract layout');
  const row = `| \`${c1.slice(0, 8)}\` | [one](${COMMIT_URL}${c1}) | handled by hand |\n`;
  writeFileSync(join(f.fork, LEDGER), f.ledger().replace(header, header + row));
  f.forkNote(`pick one\n\n(cherry picked from commit ${c1})`);
  const result = f.run(['update']);
  assert.equal(result.status, 0, result.stderr);
  assert.match(result.stdout, /\(pending 1\)/);
  assert.deepEqual(pendingIn(f.ledger()), [c2]);
  assert.ok(section(f.ledger(), '제외된 커밋').includes('handled by hand'));
  assertTablesContiguous(f.ledger());
});

test('status reports counts without fetching or writing files', t => {
  const f = fixture(t);
  f.upstreamCommit('one');
  f.upstreamCommit('two');
  f.git('switch', '-q', '-c', 'sync/upstream-test');
  assert.equal(f.run(['update']).status, 0);
  f.git('add', '-A');
  f.git('commit', '-q', '-m', 'ledger');
  f.upstreamCommit('not fetched yet');
  const before = f.ledger();
  const result = f.run(['status']);
  assert.equal(result.status, 0, result.stderr);
  assert.match(result.stdout, /^base: sync\/upstream-test \([0-9a-f]{7,}\)$/m);
  assert.match(result.stdout, /^pending: 2$/m);
  assert.match(result.stdout, /^last processed: [0-9a-f]{7,} base$/m);
  assert.match(result.stdout, /^excluded: 0, spec: 0, baseline: 0$/m);
  assert.equal(f.ledger(), before);
  assert.equal(f.git('status', '--porcelain'), '');
});

// ---------- User Story 2: evaluate the next commit ----------

const signalSection = (out, name) => {
  const lines = out.split('\n');
  const start = lines.findIndex(line => line.startsWith(`=== ${name}`));
  assert.notEqual(start, -1, `missing signals section ${name}`);
  const rest = lines.slice(start + 1);
  const end = rest.findIndex(line => line.startsWith('=== '));
  return (end === -1 ? rest : rest.slice(0, end)).filter(Boolean);
};

test('next returns the oldest pending commits and rejects a bad count', t => {
  const f = fixture(t);
  const [c1, c2] = ['a', 'b', 'c'].map(name => f.upstreamCommit(`upstream ${name}`));
  f.git('switch', '-q', '-c', 'sync/upstream-test');
  assert.equal(f.run(['update']).status, 0);
  const first = f.run(['next']);
  assert.equal(first.status, 0, first.stderr);
  const [line, ...extra] = first.stdout.trim().split('\n');
  assert.deepEqual(extra, []);
  const [hash, date, subject] = line.split('\t');
  assert.equal(hash, c1);
  assert.match(date, /^\d{4}-\d{2}-\d{2}$/);
  assert.equal(subject, 'upstream a');
  const two = f.run(['next', '2']).stdout.trim().split('\n').map(row => row.split('\t')[0]);
  assert.deepEqual(two, [c1, c2]);
  for (const bad of ['0', '-1', 'x']) assert.equal(f.run(['next', bad]).status, 2, `next ${bad}`);
  f.forkNote(`pick a\n\n(cherry picked from commit ${c1})`);
  assert.equal(f.run(['next']).stdout.split('\t')[0], c2);
});

test('signals predicts conflicts against HEAD, so a dependent commit is clean once its predecessor is picked', t => {
  const f = fixture(t);
  const c1 = f.upstreamCommit('add file', { 'a.txt': 'one\n' });
  const c2 = f.upstreamCommit('change file', { 'a.txt': 'two\n' });
  f.git('switch', '-q', '-c', 'sync/upstream-test');
  assert.equal(f.run(['update']).status, 0);
  const prediction = hash => {
    const result = f.run(['signals', hash]);
    assert.equal(result.status, 0, result.stderr);
    return signalSection(result.stdout, 'CONFLICT PREDICTION')[0];
  };
  assert.equal(prediction(c2), 'CONFLICT');
  f.git('cherry-pick', '-x', c1);
  assert.equal(prediction(c2), 'CLEAN');
  f.git('cherry-pick', '-x', c2);
  assert.equal(f.git('show', 'HEAD:a.txt'), 'two');
});

test('signals flags size, protected paths, migrations, missing paths, fork history and merge commits', t => {
  const f = fixture(t);
  f.git('switch', '-q', '-c', 'sync/upstream-test');
  f.writeIn(f.fork, { 'docs/guide.md': 'fork\n' });
  f.git('add', '-A');
  f.git('commit', '-q', '-m', 'fork edits guide');
  const sensitive = f.upstreamCommit('touch sensitive paths', {
    'server/alembic/versions/001_init.py': 'x\n',
    '.github/workflows/build.yml': 'x\n',
    'docs/guide.md': 'upstream\n',
  });
  f.upGit('switch', '-q', '-c', 'side');
  f.upstreamCommit('side work', { 'side.txt': 'side\n' });
  f.upGit('switch', '-q', 'main');
  f.upGit('merge', '-q', '--no-ff', 'side', '-m', 'merge side');
  const merge = f.upGit('rev-parse', 'HEAD');
  assert.equal(f.run(['update']).status, 0);

  const out = f.run(['signals', sensitive]).stdout;
  assert.deepEqual(signalSection(out, 'COMMIT').slice(0, 2), [sensitive, 'touch sensitive paths']);
  assert.match(out, /^parents: 1$/m);
  assert.match(signalSection(out, 'SIZE').join('\n'), /3 files changed/);
  assert.deepEqual(signalSection(out, 'PROTECTED PATHS').sort(), ['.github/workflows/build.yml', 'server/alembic/versions/001_init.py']);
  assert.deepEqual(signalSection(out, 'MIGRATIONS'), ['server/alembic/versions/001_init.py']);
  assert.deepEqual(signalSection(out, 'PATHS MISSING IN HEAD').sort(), ['.github/workflows/build.yml', 'server/alembic/versions/001_init.py']);
  assert.match(signalSection(out, 'FORK HISTORY').join('\n'), /fork edits guide/);

  const mergeOut = f.run(['signals', merge]).stdout;
  assert.match(mergeOut, /^parents: 2 \(MERGE\)$/m);
  assert.deepEqual(signalSection(mergeOut, 'PROTECTED PATHS'), ['(none)']);
  assert.deepEqual(signalSection(mergeOut, 'MIGRATIONS'), ['(none)']);
});

test('signals keeps non-ASCII paths readable so missing and protected checks see the real name', t => {
  const f = fixture(t);
  f.upstreamCommit('add korean doc', { '문서.md': 'one\n' });
  f.git('switch', '-q', '-c', 'sync/upstream-test');
  assert.equal(f.run(['update']).status, 0);
  f.git('cherry-pick', '-x', f.git('rev-parse', 'upstream-main'));
  const change = f.upstreamCommit('change korean doc and add a workflow', { '문서.md': 'two\n', '.github/workflows/한글.yml': 'x\n' });
  assert.equal(f.run(['update']).status, 0);
  const out = f.run(['signals', change]).stdout;
  assert.deepEqual(signalSection(out, 'PATHS MISSING IN HEAD'), ['.github/workflows/한글.yml']);
  assert.deepEqual(signalSection(out, 'PROTECTED PATHS'), ['.github/workflows/한글.yml']);
});

test('signals reports the prediction as unavailable when git merge-tree lacks --merge-base (git < 2.40)', t => {
  const f = fixture(t);
  const c1 = f.upstreamCommit('upstream a');
  f.git('switch', '-q', '-c', 'sync/upstream-test');
  assert.equal(f.run(['update']).status, 0);
  const bin = join(f.root, 'old-git');
  mkdirSync(bin);
  const realGit = spawnSync('bash', ['-c', 'command -v git'], { encoding: 'utf8' }).stdout.trim();
  writeFileSync(join(bin, 'git'), `#!/usr/bin/env bash
if [[ $1 == merge-tree && $2 == -h ]]; then echo 'usage: git merge-tree [--write-tree] [<options>] <branch1> <branch2>'; exit 129; fi
if [[ $1 == merge-tree ]]; then echo 'error: unknown option merge-base' >&2; exit 129; fi
exec ${JSON.stringify(realGit)} "$@"
`);
  chmodSync(join(bin, 'git'), 0o755);
  const result = f.run(['signals', c1], { PATH: `${bin}:${process.env.PATH}` });
  assert.equal(result.status, 0, result.stderr);
  assert.deepEqual(signalSection(result.stdout, 'CONFLICT PREDICTION'), ['UNAVAILABLE (git < 2.40)']);
  assert.ok(signalSection(result.stdout, 'FORK HISTORY').length > 0);
});

test('signals rejects an unknown commit', t => {
  const f = fixture(t);
  const result = f.run(['signals', 'deadbeef']);
  assert.equal(result.status, 1);
  assert.match(result.stderr, /unknown commit: deadbeef/);
});

// ---------- User Story 3: record decisions ----------

test('exclude and to-spec append rows with full links and reduce the count', t => {
  const f = fixture(t);
  const [c1, c2, c3] = ['a', 'b', 'c'].map(name => f.upstreamCommit(`upstream ${name}`));
  f.git('switch', '-q', '-c', 'sync/upstream-test');
  assert.equal(f.run(['update']).status, 0);
  let result = f.run(['exclude', c1.slice(0, 10), 'fork rewrote this | area']);
  assert.equal(result.status, 0, result.stderr);
  assert.match(result.stdout, /\(pending 2\)/);
  const excluded = section(f.ledger(), '제외된 커밋');
  assert.deepEqual(hashesIn(excluded), [c1]);
  assert.ok(excluded.includes('fork rewrote this \\| area'), excluded);
  result = f.run(['to-spec', c2, 'specs/003-big-feature']);
  assert.equal(result.status, 0, result.stderr);
  assert.match(result.stdout, /\(pending 1\)/);
  const spec = section(f.ledger(), 'spec 전환 커밋');
  assert.deepEqual(hashesIn(spec), [c2]);
  assert.ok(spec.includes('specs/003-big-feature'));
  assert.deepEqual(pendingIn(f.ledger()), [c3]);
  assertTablesContiguous(f.ledger());
});

test('recording is refused on protected branches, a detached HEAD and bad input, leaving the ledger untouched', t => {
  const f = fixture(t);
  const c1 = f.upstreamCommit('upstream a');
  f.upstreamCommit('upstream b');
  f.git('switch', '-q', '-c', 'sync/upstream-test');
  assert.equal(f.run(['update']).status, 0);
  let before = f.ledger();
  const refuse = (args, pattern) => {
    const result = f.run(args);
    assert.equal(result.status, 1, `${args.join(' ')} should be refused`);
    assert.match(result.stderr, pattern);
    assert.equal(f.ledger(), before);
  };
  f.git('switch', '-q', 'main');
  refuse(['exclude', c1, 'why'], /refusing to record on main; use a sync\/\* work branch\./);
  f.git('switch', '-q', 'upstream-main');
  // The mirror holds only upstream files, so there is no workflow.env to read there.
  refuse(['exclude', c1, 'why'], /\.specify\/workflow\.env is missing; run this on a work branch, not on the mirror\./);
  f.git('switch', '-q', '--detach', 'sync/upstream-test');
  refuse(['to-spec', c1, 'specs/003-x'], /refusing to record on a detached HEAD\./);
  f.git('switch', '-q', 'sync/upstream-test');
  refuse(['exclude', 'deadbeef', 'why'], /unknown commit: deadbeef/);
  refuse(['exclude', f.git('rev-parse', 'main'), 'why'], /not a pending upstream commit:/);
  refuse(['exclude', c1, '   '], /reason must not be empty\./);
  refuse(['to-spec', c1, ''], /spec must not be empty\./);
  assert.equal(f.run(['exclude', c1, 'first decision']).status, 0);
  before = f.ledger();
  refuse(['exclude', c1, 'second decision'], /not a pending upstream commit:/);
});

test('one cherry-pick, one exclusion and one spec conversion reduce the count by exactly three', t => {
  const f = fixture(t);
  const [c1, c2, c3, c4] = ['a', 'b', 'c', 'd'].map(name => f.upstreamCommit(`upstream ${name}`));
  f.git('switch', '-q', '-c', 'sync/upstream-test');
  assert.equal(f.run(['update']).status, 0);
  assert.match(f.run(['status']).stdout, /^pending: 4$/m);
  f.git('cherry-pick', '-x', c1);
  f.git('commit', '-q', '--amend', '--no-edit', '--trailer', `Upstream: ${COMMIT_URL}${c1}`);
  const body = f.git('log', '-1', '--format=%B');
  assert.ok(body.includes(`(cherry picked from commit ${c1})`) && body.includes(`Upstream: ${COMMIT_URL}${c1}`), body);
  assert.equal(f.run(['exclude', c2, 'covered by a fork commit']).status, 0);
  assert.equal(f.run(['to-spec', c3, 'specs/004-follow-up']).status, 0);
  const status = f.run(['status']).stdout;
  assert.match(status, /^pending: 1$/m);
  assert.match(status, /^excluded: 1, spec: 1, baseline: 0$/m);
  assert.equal(f.run(['next']).stdout.split('\t')[0], c4);
});

// ---------- User Story 4: land on main linearly ----------

test('fast-forwarding main keeps the subtraction and adds no merge commit', t => {
  const f = fixture(t);
  const [c1, c2] = ['a', 'b'].map(name => f.upstreamCommit(`upstream ${name}`));
  f.git('switch', '-q', '-c', 'sync/upstream-test');
  assert.equal(f.run(['update']).status, 0);
  for (const hash of [c1, c2]) {
    f.git('cherry-pick', '-x', hash);
    f.git('commit', '-q', '--amend', '--no-edit', '--trailer', `Upstream: ${COMMIT_URL}${hash}`);
  }
  assert.match(f.run(['status'], { SYNC_BASE_BRANCH: 'main' }).stdout, /^pending: 2$/m);
  assert.match(f.run(['status']).stdout, /^pending: 0$/m);
  f.git('switch', '-q', 'main');
  f.git('merge', '-q', '--ff-only', 'sync/upstream-test');
  assert.match(f.run(['status']).stdout, /^pending: 0$/m);
  assert.equal(f.git('rev-list', '--merges', '--count', 'main'), '0');
});

test('update creates a missing mirror and makes it track upstream/main', t => {
  const f = fixture(t);
  f.git('branch', '-D', 'upstream-main');
  const c1 = f.upstreamCommit('one');
  const result = f.run(['update']);
  assert.equal(result.status, 0, result.stderr);
  assert.equal(f.git('rev-parse', 'upstream-main'), c1);
  assert.equal(f.git('rev-parse', '--abbrev-ref', 'upstream-main@{upstream}'), 'upstream/main');
  assert.deepEqual(pendingIn(f.ledger()), [c1]);
});

// ---------- configured names ----------

const CUSTOM = { main: 'trunk', mirror: 'vendor-main', remote: 'src', upstreamBranch: 'develop' };

test('custom names: update follows the configured remote branch and mirror', t => {
  const f = fixture(t, CUSTOM);
  const c1 = f.upstreamCommit('one');
  const c2 = f.upstreamCommit('two');
  const result = f.run(['update']);
  assert.equal(result.status, 0, result.stderr);
  assert.equal(f.git('rev-parse', 'vendor-main'), c2);
  assert.equal(f.git('rev-parse', '--abbrev-ref', 'vendor-main@{upstream}'), 'src/develop');
  assert.deepEqual(pendingIn(f.ledger()), [c1, c2]);
});

test('the ledger header names the main branch and HEAD, not the work branch it was refreshed on', t => {
  const f = fixture(t, CUSTOM);
  f.upstreamCommit('one');
  f.git('switch', '-q', '-c', 'sync/upstream-test');
  assert.equal(f.run(['update']).status, 0);
  const text = f.ledger();
  assert.ok(!text.includes('sync/upstream-test'), text);
  assert.match(text, /^`trunk`에 반영되지 않은 `vendor-main`\(원본 `src\/develop`\) 커밋 목록이다/m);
  assert.match(text, /`git log HEAD\.\.vendor-main`/);
});

test('a repeated update without changes leaves the ledger identical and records the upstream tip, not a clock time', t => {
  const f = fixture(t);
  f.upstreamCommit('upstream a');
  const tip = f.upstreamCommit('upstream b');
  f.git('switch', '-q', '-c', 'sync/upstream-test');
  assert.equal(f.run(['update']).status, 0);
  const first = f.ledger();
  assert.doesNotMatch(first, /\b\d{1,2}:\d{2}\b/);
  assert.match(first, new RegExp(`^- 원본 최신 커밋: \`${tip.slice(0, 8)}\` \\[upstream b\\]\\(${COMMIT_URL.replace(/[.*+?^${}()|[\]\\/]/g, '\\$&')}${tip}\\) \\(\\d{4}-\\d{2}-\\d{2}\\)$`, 'm'));
  assert.equal(f.run(['update']).status, 0);
  assert.equal(f.ledger(), first);
});

test('custom names: recording is refused on the configured main branch and mirror', t => {
  const f = fixture(t, CUSTOM);
  const c1 = f.upstreamCommit('one');
  assert.equal(f.run(['update']).status, 0);
  const before = f.ledger();
  let result = f.run(['exclude', c1, 'why']);
  assert.equal(result.status, 1);
  assert.match(result.stderr, /refusing to record on trunk; use a sync\/\* work branch\./);
  f.git('switch', '-q', 'vendor-main');
  result = f.run(['exclude', c1, 'why']);
  assert.equal(result.status, 1);
  assert.match(result.stderr, /\.specify\/workflow\.env is missing; run this on a work branch, not on the mirror\./);
  assert.equal(f.ledger(), before);
});

test('custom names: status reports the configured base and mirror', t => {
  const f = fixture(t, CUSTOM);
  f.upstreamCommit('one');
  f.git('switch', '-q', '-c', 'sync/upstream-test');
  assert.equal(f.run(['update']).status, 0);
  const out = f.run(['status']).stdout;
  assert.match(out, /^base: sync\/upstream-test \([0-9a-f]{7,}\)$/m);
  assert.match(out, /^pending: 1$/m);
});

// ---------- baseline ----------

test('a commit link inside a reason or spec cell is not counted as a decision', t => {
  const f = fixture(t);
  const [c1, c2, c3] = ['a', 'b', 'c'].map(name => f.upstreamCommit(`upstream ${name}`));
  f.git('switch', '-q', '-c', 'sync/upstream-test');
  assert.equal(f.run(['update']).status, 0);
  let result = f.run(['exclude', c1, `superseded; the fix lands in ${COMMIT_URL}${c3}`]);
  assert.equal(result.status, 0, result.stderr);
  result = f.run(['to-spec', c2, `specs/004-x (see [c](${COMMIT_URL}${c3}))`]);
  assert.equal(result.status, 0, result.stderr);
  assert.deepEqual(pendingIn(f.ledger()), [c3]);
  assert.equal(f.run(['next']).stdout.split('\t')[0], c3);
  assert.equal(f.run(['exclude', c3, 'now decided']).status, 0);
});

test('a commit link inside a baseline reason does not move the baseline', t => {
  const f = fixture(t);
  const [c1, c2, c3] = ['a', 'b', 'c'].map(name => f.upstreamCommit(`upstream ${name}`));
  f.git('switch', '-q', '-c', 'sync/upstream-test');
  assert.equal(f.run(['update']).status, 0);
  const result = f.run(['baseline', c1, `snapshot taken before ${COMMIT_URL}${c3}`]);
  assert.equal(result.status, 0, result.stderr);
  assert.deepEqual(pendingIn(f.ledger()), [c2, c3]);
});

const statusOf = f => {
  const result = f.run(['status']);
  assert.equal(result.status, 0, result.stderr);
  return result.stdout;
};

test('baseline clears commits a fork took before it kept provenance', t => {
  const f = fixture(t);
  const [c1, c2, c3, c4] = ['a', 'b', 'c', 'd'].map(name => f.upstreamCommit(`upstream ${name}`));
  f.git('switch', '-q', '-c', 'sync/upstream-test');
  assert.equal(f.run(['update']).status, 0);
  f.git('cherry-pick', c1, c2); // an older sync without -x or Upstream: lines
  assert.match(statusOf(f), /^pending: 4$/m);
  const result = f.run(['baseline', c2.slice(0, 12), 'synced by hand before the ledger existed']);
  assert.equal(result.status, 0, result.stderr);
  assert.deepEqual(pendingIn(f.ledger()), [c3, c4]);
  const baseline = section(f.ledger(), '기준선');
  assert.deepEqual(hashesIn(baseline), [c2]);
  assert.ok(baseline.includes('synced by hand before the ledger existed'));
  assert.match(statusOf(f), /^excluded: 0, spec: 0, baseline: 1$/m);
  assertTablesContiguous(f.ledger());
});

// Replace the fork history with a snapshot that shares no commit with upstream.
const snapshotFork = f => {
  f.git('checkout', '-q', '--orphan', 'snapshot'); // keeps the files, unlike switch --orphan
  f.git('add', '-A');
  f.git('commit', '-q', '-m', 'snapshot import');
  f.git('branch', '-D', 'main');
  f.git('branch', '-m', 'main');
};

test('a fork without common history is told to record a baseline instead of crashing', t => {
  const f = fixture(t);
  snapshotFork(f);
  f.upstreamCommit('upstream a');
  const update = f.run(['update']);
  assert.equal(update.status, 1);
  assert.match(update.stderr, /no common history with upstream-main; record a baseline first\./);
  const status = f.run(['status']);
  assert.equal(status.status, 1);
  assert.match(status.stderr, /no common history with upstream-main; record a baseline first\./);
});

test('baseline lets a fork with unrelated history adopt the module', t => {
  const f = fixture(t);
  snapshotFork(f);
  const [c1, c2, c3] = ['a', 'b', 'c'].map(name => f.upstreamCommit(`upstream ${name}`));
  f.run(['update']); // moves the mirror, then stops at the missing common history
  f.git('switch', '-q', '-c', 'sync/upstream-test');
  const result = f.run(['baseline', c1, 'snapshot taken at upstream a']);
  assert.equal(result.status, 0, result.stderr);
  assert.deepEqual(pendingIn(f.ledger()), [c2, c3]);
  assert.match(statusOf(f), new RegExp(`^last processed: ${c1.slice(0, 7)}[0-9a-f]* upstream a$`, 'm'));
  assert.equal(f.run(['next']).stdout.split('\t')[0], c2);
});

test('baseline is refused on protected branches, outside the mirror and without a reason', t => {
  const f = fixture(t);
  const c1 = f.upstreamCommit('upstream a');
  f.git('switch', '-q', '-c', 'sync/upstream-test');
  assert.equal(f.run(['update']).status, 0);
  const before = f.ledger();
  const refuse = (args, pattern) => {
    const result = f.run(args);
    assert.equal(result.status, 1, `${args.join(' ')} should be refused`);
    assert.match(result.stderr, pattern);
    assert.equal(f.ledger(), before);
  };
  f.git('switch', '-q', 'main');
  refuse(['baseline', c1, 'why'], /refusing to record on main; use a sync\/\* work branch\./);
  f.git('switch', '-q', '--detach', 'sync/upstream-test');
  refuse(['baseline', c1, 'why'], /refusing to record on a detached HEAD\./);
  f.git('switch', '-q', 'sync/upstream-test');
  refuse(['baseline', f.git('rev-parse', 'main'), 'why'], /not a commit of upstream-main:/);
  refuse(['baseline', c1, '  '], /reason must not be empty\./);
  refuse(['baseline', 'deadbeef', 'why'], /unknown commit: deadbeef/);
});
