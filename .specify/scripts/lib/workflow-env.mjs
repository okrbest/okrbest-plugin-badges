// spec-workflow v1.4.0
// Reads .specify/workflow.env, the one place a project keeps its workflow values.
// The file is also `source`d by bash, so only the subset both can read is accepted:
// KEY=value without spaces, KEY="double quoted" (\" \\ \$ \` escapes) or KEY='single quoted'.
import { readFileSync } from 'node:fs';
import { join } from 'node:path';

export const AGENT_SKILL_DIRS = {
  claude: '.claude/skills',
  codex: '.agents/skills',
  'cursor-agent': '.cursor/skills',
};

const REQUIRED = [
  'WORKFLOW_MAIN_BRANCH',
  'WORKFLOW_AGENTS',
  'WORKFLOW_DEFAULT_AGENT',
  'WORKFLOW_CONTEXT_FILES',
  'WORKFLOW_PRESET_ID',
  'WORKFLOW_DOC',
  'WORKFLOW_FORK',
];
const REQUIRED_FOR_FORK = [
  'UPSTREAM_REMOTE',
  'UPSTREAM_BRANCH',
  'UPSTREAM_MIRROR',
  'UPSTREAM_COMMIT_URL',
  'UPSTREAM_LEDGER',
  'UPSTREAM_PROTECTED_PATHS',
  'UPSTREAM_MIGRATION_PATHS',
];

function parseValue(raw, key, lineNo) {
  const fail = () => {
    throw new Error(`workflow.env line ${lineNo}: quote the value of ${key}`);
  };
  if (raw.startsWith("'")) {
    const end = raw.indexOf("'", 1);
    if (end === -1) fail();
    const rest = raw.slice(end + 1).trim();
    if (rest && !rest.startsWith('#')) fail();
    return raw.slice(1, end);
  }
  if (raw.startsWith('"')) {
    let value = '';
    for (let i = 1; i < raw.length; i++) {
      const ch = raw[i];
      if (ch === '\\' && '"\\$`'.includes(raw[i + 1] ?? '')) {
        value += raw[++i];
      } else if (ch === '"') {
        const rest = raw.slice(i + 1).trim();
        if (rest && !rest.startsWith('#')) fail();
        return value;
      } else {
        value += ch;
      }
    }
    fail();
  }
  const [value, ...rest] = raw.split(/\s+/);
  if (rest.length && !rest[0].startsWith('#')) fail();
  return value;
}

export function readWorkflowEnv(root) {
  const env = {};
  const lines = readFileSync(join(root, '.specify/workflow.env'), 'utf8').split('\n');
  lines.forEach((line, index) => {
    const text = line.trim();
    if (!text || text.startsWith('#')) return;
    const match = /^([A-Z_][A-Z0-9_]*)=(.*)$/.exec(text);
    if (!match) throw new Error(`workflow.env line ${index + 1}: expected KEY=value`);
    env[match[1]] = parseValue(match[2], match[1], index + 1);
  });
  const required = env.WORKFLOW_FORK === 'true' ? [...REQUIRED, ...REQUIRED_FOR_FORK] : REQUIRED;
  for (const key of required) {
    if (!env[key]) throw new Error(`workflow.env: missing ${key}`);
  }
  return env;
}

export function isFork(env) {
  if (env.WORKFLOW_FORK !== 'true' && env.WORKFLOW_FORK !== 'false') {
    throw new Error('workflow.env: WORKFLOW_FORK must be true or false');
  }
  return env.WORKFLOW_FORK === 'true';
}

export function agentsOf(env) {
  const agents = env.WORKFLOW_AGENTS.split(/\s+/).filter(Boolean);
  for (const agent of agents) {
    if (!AGENT_SKILL_DIRS[agent]) throw new Error(`workflow.env: unknown agent ${agent}`);
  }
  if (!agents.includes(env.WORKFLOW_DEFAULT_AGENT)) {
    throw new Error(`workflow.env: default agent ${env.WORKFLOW_DEFAULT_AGENT} is not in WORKFLOW_AGENTS`);
  }
  return agents;
}

export const skillDirOf = agent => AGENT_SKILL_DIRS[agent];

// Skills every integration carries, named without the `speckit-` prefix. The core ones are composed with the preset.
export const CORE_SKILLS = ['specify', 'plan', 'tasks', 'implement', 'clarify', 'analyze', 'checklist', 'constitution', 'converge'];
export const skillsOf = env => [...CORE_SKILLS, 'agent-context-update', ...(isFork(env) ? ['sync'] : [])];

export const contextFilesOf = env => env.WORKFLOW_CONTEXT_FILES.split(/\s+/).filter(Boolean);

// WORKFLOW_EXTRA_CHECKS: "file|text;file|text" — project-specific files that must contain a text.
export function extraChecksOf(env) {
  return (env.WORKFLOW_EXTRA_CHECKS ?? '')
    .split(';')
    .map(entry => entry.trim())
    .filter(Boolean)
    .map(entry => {
      const at = entry.indexOf('|');
      if (at <= 0) throw new Error(`workflow.env: WORKFLOW_EXTRA_CHECKS entry needs file|text: ${entry}`);
      return { path: entry.slice(0, at), text: entry.slice(at + 1) };
    });
}
