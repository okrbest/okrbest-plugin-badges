#!/usr/bin/env bash
# spec-workflow v1.4.0
# Spec Kit 1.4.5 composes presets and extensions only into the default integration, and a plain
# `specify integration upgrade <other agent>` silently drops the project composition from that agent.
# Upgrade every other agent while it is temporarily the default, then restore the default agent and
# re-record its manifest. Agents and the default come from .specify/workflow.env.
# Use --recompose after `specify preset update`, when the other agents' skills no longer match their manifests.
# Run in a disposable clone first and review the diff; see the project's workflow document.
set -euo pipefail

other_args=()
case "${1:-}" in
  '') ;;
  --recompose) other_args=(--force) ;;
  *)
    echo 'Usage: upgrade-integrations.sh [--recompose]' >&2
    exit 2
    ;;
esac
cd "$(git rev-parse --show-toplevel)"
[[ -f .specify/workflow.env ]] || { echo '.specify/workflow.env is missing.' >&2; exit 1; }
# shellcheck source=/dev/null
source .specify/workflow.env
default=${WORKFLOW_DEFAULT_AGENT:?workflow.env: missing WORKFLOW_DEFAULT_AGENT}
others=()
found=0
for agent in ${WORKFLOW_AGENTS:?workflow.env: missing WORKFLOW_AGENTS}; do
  if [[ $agent == "$default" ]]; then found=1; else others+=("$agent"); fi
done
if [[ $found -ne 1 ]]; then
  echo "WORKFLOW_DEFAULT_AGENT $default is not in WORKFLOW_AGENTS." >&2
  exit 1
fi

# Track the switch explicitly: after a signal, $? in the EXIT trap is the last finished command.
switched=0
restore_default() {
  local status=$?
  trap - EXIT
  if [[ $switched -eq 1 ]]; then
    echo "Upgrade stopped while another agent was the default; restoring $default." >&2
    if ! specify integration use "$default" >&2; then
      echo "Could not restore $default as the default integration. Run: specify integration use $default" >&2
      [[ $status -ne 0 ]] || status=1
    fi
  fi
  exit "$status"
}
trap restore_default EXIT
trap 'exit 129' HUP
trap 'exit 130' INT
trap 'exit 143' TERM

switched=1
for agent in ${others[@]+"${others[@]}"}; do
  specify integration use "$agent"
  specify integration upgrade "$agent" ${other_args[@]+"${other_args[@]}"}
done
specify integration use "$default"
switched=0
# --force re-records the default agent's manifest after the preset rewrote its skills.
specify integration upgrade "$default" --force
node .specify/scripts/check-workflow-wiring.mjs
