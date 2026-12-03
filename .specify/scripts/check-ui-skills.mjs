// spec-workflow v1.4.0
// Reports, for each agent app, whether the optional UI design skills (frontend-design, web-design-guidelines,
// ui-ux-pro-max) can be found, and whether a personal copy of a project skill has drifted from the project copy.
// A project may commit a skill or leave it to each developer, so both places are read. Nothing is changed.
//
//   node .specify/scripts/check-ui-skills.mjs [--agents claude,codex,cursor-agent]
//
// Before adoption, run the standard's copy from the target repository.
// States: ok, missing and differs (both exit code 1). `differs` means a personal copy and the project copy of the
// same skill are not the same version; an app may load the personal one, so the developer works from other rules
// or data than the team. Only known paths are read: whether a skill really loads is confirmed in a new session.
import { existsSync, readFileSync, readdirSync, statSync } from 'node:fs';
import { homedir } from 'node:os';
import { dirname, join, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import { spawnSync } from 'node:child_process';
import { AGENT_SKILL_DIRS, agentsOf, readWorkflowEnv, skillDirOf } from './lib/workflow-env.mjs';

const UI_SKILLS = [
  { name: 'frontend-design', source: 'anthropics/skills' },
  { name: 'web-design-guidelines', source: 'vercel-labs/agent-skills' },
  { name: 'ui-ux-pro-max', source: 'nextlevelbuilder/ui-ux-pro-max-skill', bundle: ['scripts/search.py', 'data'] },
];
// Where each app reads personal skills, under the home directory. The Skills CLI keeps one copy in ~/.agents/skills
// for Codex and Cursor and links it into ~/.claude/skills.
const PERSONAL_SKILL_DIRS = {
  claude: ['.claude/skills'],
  codex: ['.agents/skills', '.codex/skills'],
  'cursor-agent': ['.cursor/skills', '.agents/skills'],
};
// The agent names the Skills CLI takes with --agent.
const SKILLS_CLI_AGENT = { claude: 'claude-code', codex: 'codex', 'cursor-agent': 'cursor' };

// The script sits in <repository>/.specify/scripts once adopted; otherwise it checks the current directory.
const installedRoot = resolve(dirname(fileURLToPath(import.meta.url)), '../..');
const root = existsSync(join(installedRoot, '.specify/workflow.env')) ? installedRoot : process.cwd();
const home = homedir();

const rows = [];
const add = (agent, item, state, detail) => rows.push({ agent, item, state, detail });
const fail = message => {
  console.error(message);
  process.exit(1);
};

let agents = Object.keys(AGENT_SKILL_DIRS);
if (existsSync(join(root, '.specify/workflow.env'))) {
  try {
    agents = agentsOf(readWorkflowEnv(root));
  } catch (error) {
    fail(error.message);
  }
}
const args = process.argv.slice(2);
if (args.length) {
  if (args.length !== 2 || args[0] !== '--agents') fail('usage: check-ui-skills.mjs [--agents claude,codex,cursor-agent]');
  agents = args[1].split(',').filter(Boolean);
  for (const agent of agents) if (!AGENT_SKILL_DIRS[agent]) fail(`unknown agent ${agent}`);
}

const hasSkill = dir => existsSync(join(dir, 'SKILL.md'));

// Every file under a skill, following links (the Skills CLI links agent directories to one copy).
function filesOf(dir, prefix = '') {
  const files = [];
  for (const name of readdirSync(join(dir, prefix)).sort()) {
    if (name === '__pycache__') continue;
    const path = join(prefix, name);
    if (statSync(join(dir, path)).isDirectory()) files.push(...filesOf(dir, path));
    else files.push(path);
  }
  return files;
}

// uipro writes the script path of its install location into SKILL.md (~/.claude/skills/… or .claude/skills/…),
// so two copies of one version differ in that prefix only. Anything else that differs is another version.
function sameVersion(personal, project, personalDir, projectDir) {
  const files = filesOf(personal);
  if (files.join('\n') !== filesOf(project).join('\n')) return false;
  return files.every(file => {
    const [mine, theirs] = [readFileSync(join(personal, file)), readFileSync(join(project, file))];
    if (mine.equals(theirs)) return true;
    return file === 'SKILL.md' && mine.toString().replaceAll(`~/${personalDir}`, projectDir) === theirs.toString();
  });
}

// The personal copies of one skill for one agent, each with whether it matches the project copy.
function personalCopies(agent, name) {
  const projectDir = skillDirOf(agent);
  const project = join(root, projectDir, name);
  return PERSONAL_SKILL_DIRS[agent]
    .filter(dir => hasSkill(join(home, dir, name)))
    .map(dir => ({
      label: `~/${dir}/${name}`,
      path: join(home, dir, name),
      same: hasSkill(project) ? sameVersion(join(home, dir, name), project, dir, projectDir) : true,
    }));
}

const ADVICE = 'the app may load the personal copy: bring it to the project version or remove it';

function uiSkill(agent, { name, source, bundle = [] }) {
  const projectDir = skillDirOf(agent);
  const project = hasSkill(join(root, projectDir, name));
  const personal = personalCopies(agent, name);
  if (!project && !personal.length) {
    const places = [projectDir, ...PERSONAL_SKILL_DIRS[agent].map(dir => `~/${dir}`)].join(', ');
    const command = `npx skills add ${source} --skill ${name} -a ${SKILLS_CLI_AGENT[agent]} -y`;
    return ['missing', `not found in ${places}; ${command} (add -g to install it for yourself only)`];
  }
  const used = project ? { label: `${projectDir}/${name}`, path: join(root, projectDir, name) } : personal[0];
  const absent = bundle.filter(part => !existsSync(join(used.path, part)));
  if (absent.length) return ['missing', `${used.label} has no ${absent.join(' or ')}; install the whole skill again`];
  if (!project) return ['ok', `personal ${personal[0].label}`];
  const stale = personal.find(copy => !copy.same);
  if (stale) return ['differs', `personal ${stale.label} differs from project ${projectDir}/${name}; ${ADVICE}`];
  return ['ok', `project ${projectDir}/${name}${personal.length ? '; personal copy matches' : ''}`];
}

// An installer such as uipro adds companion skills beside the one that was asked for, in the project and at home.
// Any project skill can be shadowed by a personal copy of the same name, so the rest are compared as well.
function sameName(agent) {
  const projectDir = skillDirOf(agent);
  const dir = join(root, projectDir);
  const named = new Set(UI_SKILLS.map(skill => skill.name));
  const names = existsSync(dir) ? readdirSync(dir).filter(name => !named.has(name) && hasSkill(join(dir, name))) : [];
  const copies = names.flatMap(name => personalCopies(agent, name));
  const stale = copies.filter(copy => !copy.same).map(copy => copy.label);
  if (stale.length) return ['differs', `${stale.join(', ')} differ${stale.length === 1 ? 's' : ''} from the project; ${ADVICE}`];
  if (!copies.length) return ['ok', 'no personal copies of other project skills'];
  return ['ok', `${copies.length} personal ${copies.length === 1 ? 'copy matches' : 'copies match'}`];
}

const python = spawnSync('python3', ['--version'], { encoding: 'utf8' });
if (python.error?.code === 'ENOENT') add('python3', 'cli', 'missing', 'not found; the ui-ux-pro-max search script needs Python 3');
else add('python3', 'cli', 'ok', (python.stdout || python.stderr).trim());

for (const agent of agents) {
  for (const skill of UI_SKILLS) add(agent, skill.name, ...uiSkill(agent, skill));
  add(agent, 'same-name', ...sameName(agent));
}

const width = key => Math.max(...rows.map(entry => entry[key].length));
const [agentWidth, itemWidth, stateWidth] = [width('agent'), width('item'), width('state')];
for (const entry of rows) {
  console.log(`${entry.agent.padEnd(agentWidth)}  ${entry.item.padEnd(itemWidth)}  ${entry.state.padEnd(stateWidth)}  ${entry.detail}`);
}
const count = state => rows.filter(entry => entry.state === state).length;
const [missing, differs] = [count('missing'), count('differs')];
console.log(
  missing || differs
    ? `\nUI skills incomplete: ${missing} missing, ${differs} differ. Tell the developer before changing their home directory.`
    : '\nUI skills: nothing missing. Confirm in a new session of each app that the skills load.',
);
if (missing || differs) process.exitCode = 1;
