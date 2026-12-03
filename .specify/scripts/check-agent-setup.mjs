// spec-workflow v1.4.0
// Reports, for each agent app, whether this repository's spec-kit skills are in place and whether the developer's
// own environment has the Superpowers plugin. Plugins live outside the repository, so every developer runs this.
//
//   node .specify/scripts/check-agent-setup.mjs [--agents claude,codex,cursor-agent]
//
// Before adoption, run the standard's copy from the target repository: only the environment is checked.
// States: ok, missing (exit code 1), check (cannot be decided from here; confirm in the app).
// A plugin that is installed still has to be confirmed by loading its skills in a new session of that app.
import { existsSync, readFileSync, readdirSync, realpathSync } from 'node:fs';
import { homedir } from 'node:os';
import { dirname, join, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import { spawnSync } from 'node:child_process';
import { AGENT_SKILL_DIRS, agentsOf, readWorkflowEnv, skillDirOf, skillsOf } from './lib/workflow-env.mjs';

const SPECIFY_BASELINE = '1.4.5';
const INSTALL = {
  claude: 'in Claude Code run /plugin install superpowers@claude-plugins-official',
  codex: 'in Codex run /plugins, search superpowers and choose Install Plugin',
  'cursor-agent': 'in a Cursor Agent chat run /add-plugin superpowers',
};

// The script sits in <repository>/.specify/scripts once adopted; otherwise it checks the current directory.
const installedRoot = resolve(dirname(fileURLToPath(import.meta.url)), '../..');
const root = existsSync(join(installedRoot, '.specify/workflow.env')) ? installedRoot : process.cwd();
const adopted = existsSync(join(root, '.specify/workflow.env'));

const rows = [];
const add = (agent, item, state, detail) => rows.push({ agent, item, state, detail });
const fail = message => {
  console.error(message);
  process.exit(1);
};

let env;
let agents = Object.keys(AGENT_SKILL_DIRS);
if (adopted) {
  try {
    env = readWorkflowEnv(root);
    agents = agentsOf(env);
  } catch (error) {
    fail(error.message);
  }
}
const args = process.argv.slice(2);
if (args.length) {
  if (args.length !== 2 || args[0] !== '--agents') fail('usage: check-agent-setup.mjs [--agents claude,codex,cursor-agent]');
  agents = args[1].split(',').filter(Boolean);
  for (const agent of agents) if (!AGENT_SKILL_DIRS[agent]) fail(`unknown agent ${agent}`);
}

// Returns the command's stdout, or null when the command is not on PATH or fails.
function output(command, commandArgs) {
  const result = spawnSync(command, commandArgs, { encoding: 'utf8' });
  if (result.error?.code === 'ENOENT') return null;
  return result.status === 0 ? result.stdout : '';
}
function parseJson(text) {
  try {
    return JSON.parse(text);
  } catch {
    return undefined;
  }
}
const samePath = (a, b) => {
  const real = path => (existsSync(path) ? realpathSync(path) : resolve(path));
  return real(a) === real(b);
};

// specify CLI: needed to adopt and upgrade; the skills themselves run without it.
const scaffold = adopted ? parseJson(readFileSync(join(root, '.specify/integration.json'), 'utf8'))?.version : undefined;
const expected = scaffold ?? SPECIFY_BASELINE;
const specify = output('specify', ['--version']);
const cliVersion = /\d+\.\d+\.\d+/.exec(specify ?? '')?.[0];
if (specify === null) add('specify', 'cli', 'check', `not found; needed to adopt or upgrade (${expected})`);
else if (cliVersion === expected) add('specify', 'cli', 'ok', `${cliVersion} (${scaffold ? 'scaffold' : 'baseline'} ${expected})`);
else add('specify', 'cli', 'check', `${cliVersion ?? 'unknown version'}, ${scaffold ? 'scaffold' : 'baseline'} ${expected}: see the upgrade guide`);

if (!adopted) add('repository', 'workflow', 'check', '.specify/workflow.env not found; only the developer environment is checked');

function specKit(agent) {
  const dir = skillDirOf(agent);
  const names = skillsOf(env).map(skill => `speckit-${skill}`);
  const missing = names.filter(name => !existsSync(join(root, dir, name, 'SKILL.md')));
  const count = `${names.length - missing.length}/${names.length} skills in ${dir}`;
  if (missing.length) return ['missing', `${count}; missing ${missing.join(', ')}`];
  return ['ok', count];
}

function claude() {
  const text = output('claude', ['plugin', 'list', '--json']);
  if (text === null) return ['missing', `claude CLI not found; install Claude Code, then ${INSTALL.claude}`];
  const plugins = parseJson(text);
  if (!Array.isArray(plugins)) return ['check', 'could not read `claude plugin list --json`'];
  const all = plugins.filter(plugin => String(plugin.id).startsWith('superpowers@'));
  const active = all.find(plugin => plugin.enabled && (!plugin.projectPath || samePath(plugin.projectPath, root)));
  if (active) return ['ok', `${active.id} ${active.version}`];
  return ['missing', `${all.length ? 'installed, but not enabled for this repository' : 'not installed'}; ${INSTALL.claude}`];
}

// `codex plugin list` is the authority: an enabled entry in the Codex configuration file can be stale.
function codex() {
  const text = output('codex', ['plugin', 'list', '--json']);
  if (text === null) return ['missing', `codex CLI not found; install Codex, then ${INSTALL.codex}`];
  const installed = parseJson(text)?.installed;
  if (!Array.isArray(installed)) return ['check', 'could not read `codex plugin list --json`'];
  const plugin = installed.find(entry => entry.name === 'superpowers');
  if (plugin?.enabled) return ['ok', `${plugin.pluginId} ${plugin.version}`];
  return ['missing', `${plugin ? 'installed but disabled' : 'not in `codex plugin list`'}; ${INSTALL.codex}`];
}

// Cursor has no command that lists plugins, so downloaded files are only a hint.
function cursor() {
  const cache = join(homedir(), '.cursor', 'plugins', 'cache');
  const list = dir => (existsSync(dir) ? readdirSync(dir) : []);
  for (const marketplace of list(cache)) {
    for (const version of list(join(cache, marketplace, 'superpowers'))) {
      const manifest = join(cache, marketplace, 'superpowers', version, '.cursor-plugin', 'plugin.json');
      if (!existsSync(manifest)) continue;
      const found = parseJson(readFileSync(manifest, 'utf8'))?.version ?? 'unknown version';
      return ['check', `plugin files found (${found}); confirm it is enabled in a new Agent chat`];
    }
  }
  return ['check', `no plugin files found; ${INSTALL['cursor-agent']}`];
}

const superpowers = { claude, codex, 'cursor-agent': cursor };
for (const agent of agents) {
  if (adopted) add(agent, 'spec-kit', ...specKit(agent));
  add(agent, 'superpowers', ...superpowers[agent]());
}

const width = key => Math.max(...rows.map(entry => entry[key].length));
const [agentWidth, itemWidth, stateWidth] = [width('agent'), width('item'), width('state')];
for (const entry of rows) {
  console.log(`${entry.agent.padEnd(agentWidth)}  ${entry.item.padEnd(itemWidth)}  ${entry.state.padEnd(stateWidth)}  ${entry.detail}`);
}
const missing = rows.filter(entry => entry.state === 'missing').length;
const check = rows.filter(entry => entry.state === 'check').length;
console.log(
  missing
    ? `\nAgent setup incomplete: ${missing} missing, ${check} to check.`
    : `\nAgent setup: nothing missing, ${check} to check. Confirm in a new session of each app that the Superpowers skills load.`,
);
if (missing) process.exitCode = 1;
