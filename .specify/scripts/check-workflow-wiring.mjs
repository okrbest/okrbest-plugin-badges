// spec-workflow v1.4.0
// Checks that the spec-kit + Superpowers workflow is wired for every configured agent and stays portable.
// Dependency-free so CI and fresh checkouts can run it without the specify CLI. Values come from .specify/workflow.env.
import { existsSync, lstatSync, readFileSync, readdirSync, readlinkSync } from 'node:fs';
import { dirname, isAbsolute, relative, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import { spawnSync } from 'node:child_process';
import { createHash } from 'node:crypto';
import { CORE_SKILLS as coreSkills, agentsOf, contextFilesOf, extraChecksOf, isFork, readWorkflowEnv, skillDirOf, skillsOf } from './lib/workflow-env.mjs';

const root = resolve(dirname(fileURLToPath(import.meta.url)), '../..');
const errors = [];
let env;
try {
  env = readWorkflowEnv(root);
} catch (error) {
  console.error(error.message);
  process.exit(1);
}
const agents = agentsOf(env);
const fork = isFork(env);
const contexts = contextFilesOf(env);
const doc = env.WORKFLOW_DOC;
const presetDir = `.specify/presets/${env.WORKFLOW_PRESET_ID}`;

const exists = path => existsSync(resolve(root, path));
const read = path => readFileSync(resolve(root, path), 'utf8');
const sha256 = path => createHash('sha256').update(readFileSync(resolve(root, path))).digest('hex');
const readJson = path => {
  try {
    return JSON.parse(read(path));
  } catch {
    errors.push(`${path}: missing or unreadable JSON`);
    return {};
  }
};
const requireText = (path, text) => {
  if (!exists(path) || !read(path).includes(text)) errors.push(`${path}: missing ${text}`);
};
const requirePattern = (path, pattern, label) => {
  if (!exists(path) || !pattern.test(read(path))) errors.push(`${path}: missing ${label}`);
};
// git check-ignore status: 0 ignored, 1 not ignored, 128 error.
const ignoreStatus = path => spawnSync('git', ['check-ignore', '--no-index', '-q', path], { cwd: root }).status;
const listMd = dir => (exists(dir) ? readdirSync(resolve(root, dir)).filter(n => n.endsWith('.md')).map(n => `${dir}/${n}`) : []);

const COMPOSED = /<!-- spec-workflow v\d+\.\d+\.\d+: project -->/;
const HANDOFF = /<!-- spec-workflow v\d+\.\d+\.\d+: handoff -->/;
const ROUTING = /<!-- spec-workflow v\d+\.\d+\.\d+: routing -->/;
const ROUTING_CHECKS = ['요청을 먼저 분류한다', '조회·설명·검토', '원본 동기화', '원칙 변경',
  '기존 작업 재개', '단순 수정', '국소 버그 수정', '전체 결합 흐름', '분류:', '재분류:', 'API·데이터·권한·호환성'];
const NOT_AUTOMATIC = '자동으로 적용되지 않는다';
const FORBIDDEN = ['자동으로 지켜지는', '자동으로 적용된다', '자동 적용된다'];
const DISCIPLINE_SKILLS = [
  'using-git-worktrees', 'subagent-driven-development', 'executing-plans',
  'test-driven-development', 'systematic-debugging', 'requesting-code-review',
  'receiving-code-review', 'verification-before-completion', 'finishing-a-development-branch',
];
const TASK_CHECKS = ['품질 게이트', '종단 검증', 'SC 검증', '코드 리뷰', '태스크 ID'];
const skills = skillsOf(env);

// 1-2. Scaffold: configured integrations installed, the default as configured, managed files unchanged.
const integration = readJson('.specify/integration.json');
for (const agent of agents) {
  if (!integration.installed_integrations?.includes(agent)) errors.push(`${agent}: integration is not installed`);
}
if (integration.default_integration !== env.WORKFLOW_DEFAULT_AGENT) {
  errors.push(`default integration must be ${env.WORKFLOW_DEFAULT_AGENT}`);
}
for (const name of ['speckit', ...agents]) {
  const manifest = readJson(`.specify/integrations/${name}.manifest.json`);
  if (manifest.version !== integration.version) errors.push(`${name}: scaffold version mismatch`);
  if (!manifest.files || Object.keys(manifest.files).length === 0) errors.push(`${name}: manifest has no managed files`);
  for (const [path, hash] of Object.entries(manifest.files ?? {})) {
    if (isAbsolute(path) || path.split('/').includes('..')) {
      errors.push(`${name}: invalid manifest path`);
      continue;
    }
    if (!exists(path) || sha256(path) !== hash) errors.push(`${path}: managed file differs from manifest`);
  }
}

// The standard's overlay is deliberately a small, fixed YAML contract. Full workflow resolution
// (including competing overlays) is checked by the real-CLI adoption test and during upgrades.
const overlay = '.specify/workflows/overlays/speckit/project-converge.yml';
for (const [pattern, label] of [
  [/^id:\s*project-converge\s*$/m, 'project-converge id'],
  [/^extends:\s*speckit\s*$/m, 'speckit parent'],
  [/^- insert_after:\s*implement\s*$/m, 'insert_after implement'],
  [/^\s+id:\s*converge\s*$/m, 'converge step'],
  [/^\s+command:\s*speckit\.converge\s*$/m, 'speckit.converge command'],
]) requirePattern(overlay, pattern, label);
if (exists(overlay) && /^enabled:\s*false\s*(?:#.*)?$/m.test(read(overlay))) errors.push(`${overlay}: disabled`);

// 3. Spec Kit 1.4.5 composes presets and extensions only into the default integration unless re-upgraded.
const preset = readJson('.specify/presets/.registry').presets?.[env.WORKFLOW_PRESET_ID];
if (!preset?.enabled) errors.push(`${env.WORKFLOW_PRESET_ID} preset is not enabled`);
const extension = readJson('.specify/extensions/.registry').extensions?.['agent-context'];
if (!extension?.enabled) errors.push('agent-context extension is not enabled');
for (const agent of agents) {
  const registered = preset?.registered_skills?.[agent] ?? [];
  for (const skill of coreSkills) {
    if (!registered.includes(`speckit-${skill}`)) errors.push(`${env.WORKFLOW_PRESET_ID} preset is not registered for ${agent}: speckit-${skill}`);
  }
  if (!extension?.registered_commands?.[agent]) errors.push(`agent-context is not registered for ${agent}`);
}

// 4-6. Skills: composed for each agent, tracked by Git, linked to the discipline; sync skills identical.
for (const agent of agents) {
  const dir = skillDirOf(agent);
  for (const skill of skills) {
    const path = `${dir}/speckit-${skill}/SKILL.md`;
    for (const text of ['name:', 'description:']) requireText(path, text);
    if (coreSkills.includes(skill)) {
      requirePattern(path, COMPOSED, 'the project composition marker');
      for (const text of [`preset:${env.WORKFLOW_PRESET_ID}`, '.specify/memory/constitution.md', doc, 'Request routing']) requireText(path, text);
    }
    if (ignoreStatus(path) !== 1) errors.push(`${path}: ignored or git check failed`);
  }
  for (const skill of ['implement', 'converge']) {
    for (const text of ['.specify/implementation-discipline.md', 'Spec Kit execution adapter', ...DISCIPLINE_SKILLS]) requireText(`${dir}/speckit-${skill}/SKILL.md`, text);
  }
  if (fork) {
    for (const text of ['.specify/upstream-policy.md', env.UPSTREAM_LEDGER, env.UPSTREAM_COMMIT_URL]) {
      requireText(`${dir}/speckit-sync/SKILL.md`, text);
    }
  }
}
if (fork) {
  const copies = agents.map(agent => `${skillDirOf(agent)}/speckit-sync/SKILL.md`).filter(exists).map(read);
  if (copies.some(copy => copy !== copies[0])) errors.push('speckit-sync differs between agents');
  for (const text of [env.UPSTREAM_LEDGER, env.UPSTREAM_COMMIT_URL, env.UPSTREAM_MIRROR]) requireText('.specify/upstream-policy.md', text);
  // The fork blocks of the context files and preset templates are rendered at adoption time; adding the
  // module later must bring them too.
  for (const file of contexts) requireText(file, '.specify/upstream-policy.md');
  requireText(`${presetDir}/templates/plan.md`, '원본 충돌 가능성');
  requireText(`${presetDir}/templates/tasks.md`, '원본 SHA');
}

// 7-10. Project rules: discipline, tasks gates, context files, forbidden phrases, agent-context files.
for (const text of DISCIPLINE_SKILLS) requireText('.specify/implementation-discipline.md', text);
for (const text of TASK_CHECKS) requireText(`${presetDir}/templates/tasks.md`, text);
// Check that every entry point carries the routing contract. Actual decisions require session smoke tests.
for (const file of [...contexts, doc]) {
  requirePattern(file, ROUTING, 'the request routing rule');
  for (const text of ROUTING_CHECKS) requireText(file, text);
}
for (const file of contexts) {
  for (const text of [doc, '<!-- SPECKIT START -->', NOT_AUTOMATIC]) requireText(file, text);
  requirePattern(file, HANDOFF, 'the handoff rule');
  for (const text of ['brainstorming', 'speckit-constitution', 'speckit-specify', 'writing-plans', ...DISCIPLINE_SKILLS]) requireText(file, text);
}
const ruleFiles = [...contexts, doc, '.specify/memory/constitution.md', '.specify/implementation-discipline.md'];
// An AGENTS.md fallback depends on the Claude version, settings, and parent CLAUDE.md files.
// Require a portable entry point instead of assuming that fallback is active everywhere.
if (agents.includes('claude')) {
  const entries = ['CLAUDE.md', '.claude/CLAUDE.md'];
  const wired = entries.some(path => exists(path) && (contexts.includes(path) || contexts.some(context => {
    const imported = relative(dirname(path), context).replaceAll('\\', '/');
    return read(path).split('\n').some(line => line.trim() === `@${imported}`);
  })));
  if (!wired) errors.push('claude: configure CLAUDE.md or .claude/CLAUDE.md as a context file, or import a configured context with @path');
  ruleFiles.push(...entries.filter(exists));
}
if (agents.includes('codex') && !contexts.includes('AGENTS.md')) errors.push('codex: WORKFLOW_CONTEXT_FILES must include AGENTS.md');
if (agents.includes('cursor-agent') && !contexts.includes('AGENTS.md') && !contexts.some(path =>
  path.startsWith('.cursor/rules/') && path.endsWith('.mdc') && exists(path) && /^alwaysApply:\s*true\s*$/m.test(read(path)))) {
  errors.push('cursor-agent: configure AGENTS.md or an alwaysApply Cursor rule');
}
if (fork) ruleFiles.push('.specify/upstream-policy.md', ...agents.map(agent => `${skillDirOf(agent)}/speckit-sync/SKILL.md`));
for (const path of ruleFiles.filter(exists)) {
  for (const phrase of FORBIDDEN) if (read(path).includes(phrase)) errors.push(`${path}: forbidden phrase "${phrase}"`);
}
const agentContext = '.specify/extensions/agent-context/agent-context-config.yml';
if (exists(agentContext)) {
  const text = read(agentContext);
  const single = /^context_file:\s*["']?([^"'\s#]*)["']?\s*$/m.exec(text)?.[1] ?? '';
  const listBlock = /^context_files:\s*\n((?:[ \t]+-[^\n]*\n?)*)/m.exec(text)?.[1] ?? '';
  const listed = [...listBlock.matchAll(/-\s*["']?([^"'\s#]+)/g)].map(m => m[1]);
  const actual = listed.length ? listed : single ? [single] : [];
  if ([...actual].sort().join(' ') !== [...contexts].sort().join(' ')) {
    errors.push(`agent-context: context files [${actual.join(', ')}] do not match WORKFLOW_CONTEXT_FILES [${contexts.join(', ')}]`);
  }
} else errors.push(`${agentContext}: missing`);

// 11. Rendered files keep no template markers.
const rendered = [...ruleFiles, `${presetDir}/preset.yml`, ...listMd(`${presetDir}/commands`), ...listMd(`${presetDir}/templates`)];
for (const path of [...new Set(rendered)].filter(exists)) {
  const text = read(path);
  if (text.includes('<!-- PROJECT:')) errors.push(`${path}: unfilled PROJECT marker`);
  if (/\{\{[A-Z][A-Z0-9_]*\}\}/.test(text)) errors.push(`${path}: unrendered {{placeholder}}`);
}

// 12. Scratch and personal agent files stay out of Git.
for (const path of ['.specify/feature.json', '.worktrees/probe', '.superpowers/probe', 'docs/superpowers/probe']) {
  if (ignoreStatus(path) !== 0) errors.push(`${path}: scratch is not ignored`);
}
if (agents.includes('claude') && ignoreStatus('.claude/settings.local.json') !== 0) {
  errors.push('.claude/settings.local.json: local agent file is not ignored');
}

// 14. Project-specific checks.
for (const { path, text } of extraChecksOf(env)) requireText(path, text);

// 13. Portability: no external symlinks or saved personal paths.
function scan(path) {
  const full = resolve(root, path);
  const stat = lstatSync(full, { throwIfNoEntry: false });
  if (!stat) return;
  if (stat.isSymbolicLink()) {
    const target = readlinkSync(full);
    if (isAbsolute(target) || relative(root, resolve(dirname(full), target)).startsWith('..')) errors.push(`${path}: external symlink`);
  } else if (stat.isDirectory()) {
    for (const item of readdirSync(full)) scan(`${path}/${item}`);
  } else if (path !== '.specify/feature.json') {
    const text = read(path);
    if (
      /\/(?:home|Users)\/[^/\s]+\//.test(text) ||
      /[A-Z]:\\Users\\/i.test(text) ||
      /~\/\.(?:codex|claude|cursor)\/plugins\/cache\//.test(text)
    ) {
      errors.push(`${path}: personal path found`);
    }
  }
}
const skillDirs = agents.flatMap(agent => skills.map(skill => `${skillDirOf(agent)}/speckit-${skill}`));
for (const path of new Set(['.specify', 'specs', ...ruleFiles, ...skillDirs])) scan(path);

if (errors.length) {
  console.error(errors.join('\n'));
  process.exitCode = 1;
} else {
  console.log(
    `Workflow wiring OK: ${agents.length} integrations × ${skills.length} skills (${fork ? 'fork' : 'standalone'}); ` +
      'manifests, presets, rules, ignore rules and portable paths checked.',
  );
}
