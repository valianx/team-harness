#!/usr/bin/env bash
# Exercise OpenCode installation and update with native settings and no TH agents.

set -euo pipefail

PASS=0
FAIL=1

# Resolve repo root (two dirs up from this script).
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"

# Skip when go is absent.
if ! command -v go &>/dev/null; then
  echo "SKIP: go not found — skipping opencode frontmatter smoke test"
  exit 0
fi

echo "=== opencode agent frontmatter smoke test ==="

# Build the installer binary into a temp location.
BIN_DIR="$(mktemp -d)"
trap 'rm -rf "${BIN_DIR}"' EXIT

BINARY="${BIN_DIR}/th-installer"
echo "Building installer..."
if ! (cd "${REPO_ROOT}" && go build -o "${BINARY}" ./cmd/install) 2>&1; then
  echo "FAIL: go build failed"
  exit ${FAIL}
fi
echo "  Binary: ${BINARY}"

# Create a temp HOME for the apply run (no actual ~/.claude modification).
FAKE_HOME="$(mktemp -d)"
state_dir="${FAKE_HOME}/test-state"
if command -v cygpath >/dev/null 2>&1; then
  state_dir="$(cygpath -w "${state_dir}")"
fi
export TEAM_HARNESS_DATA_HOME="${state_dir}"
trap 'rm -rf "${FAKE_HOME}" "${BIN_DIR}"' EXIT

OPENCODE_DIR="${FAKE_HOME}/.opencode"

echo "Running apply --runtime opencode ..."
# Ambient credentials must not opt a fresh install into either integration.
HOME="${FAKE_HOME}" MEMORY_MCP_URL="https://smoke-test.example.com/mcp" CONTEXT7_API_KEY="ctx7-smoke-test" \
  "${BINARY}" apply \
    --runtime opencode \
    --opencode-dir "${OPENCODE_DIR}" \
    2>&1 | tail -5

python3 - "${OPENCODE_DIR}" <<'PY'
import json, pathlib, sys
root = pathlib.Path(sys.argv[1])
config_path = root / 'opencode.json'
config = json.loads(config_path.read_text())
guide = root / 'th-references/agents/_shared/native-workflow-guide.md'
assert 'mcp' not in config, 'ambient variables registered an optional server'
assert (root / 'skills/setup/optional.md').is_file(), 'missing shared configuration guide'
assert 'default_agent' not in config, 'fresh install replaced native general agent'
assert not list((root / 'agents').glob('*.md')), 'fresh install registered TH agents'
assert config['instructions'].count(guide.as_posix()) == 1 and guide.is_file()
for skill in ('analyze', 'plan', 'implement', 'validate', 'review-pr', 'create-pr'):
    assert (root / 'skills' / skill / 'SKILL.md').is_file(), skill
assert not (root / 'skills/spec/SKILL.md').exists(), 'fresh install registered retired Spec skill'
config['default_agent'] = 'custom-general'
config['model'] = 'native/provider-model'
agent = root / 'agents/custom-general.md'
agent.parent.mkdir(exist_ok=True)
agent.write_text('custom instructions\n')
config['instructions'].append('company.md')
config_path.write_text(json.dumps(config))
PY

# Sequential setup requests must preserve the first integration and its backup.
for option in --context7 --memory-url=https://selected.example.com/mcp; do
  HOME="${FAKE_HOME}" "${BINARY}" apply --runtime opencode \
    --opencode-dir "${OPENCODE_DIR}" "$option" >"${BIN_DIR}/setup.log"
done
python3 - "${OPENCODE_DIR}" <<'PY'
import json, pathlib, sys
root = pathlib.Path(sys.argv[1])
servers = json.loads((root / 'opencode.json').read_text())['mcp']
assert servers['context7']['headers']['CONTEXT7_API_KEY'] == '{env:CONTEXT7_API_KEY}'
assert servers['memory']['url'] == 'https://selected.example.com/mcp'
assert len(list(root.glob('opencode.json.bak-*'))) >= 2
PY

HOME="${FAKE_HOME}" "${BINARY}" update --runtime opencode \
  --opencode-dir "${OPENCODE_DIR}" --non-interactive >"${BIN_DIR}/update.log" 2>&1
python3 - "${OPENCODE_DIR}" <<'PY'
import json, pathlib, sys
root = pathlib.Path(sys.argv[1])
config = json.loads((root / 'opencode.json').read_text())
guide = root / 'th-references/agents/_shared/native-workflow-guide.md'
assert config['default_agent'] == 'custom-general', 'update replaced selected agent'
assert config['model'] == 'native/provider-model', 'update replaced native model'
assert sorted(path.name for path in (root / 'agents').glob('*.md')) == ['custom-general.md']
assert (root / 'agents/custom-general.md').read_text() == 'custom instructions\n'
assert config['instructions'].count(guide.as_posix()) == 1
assert config['instructions'][-1] == 'company.md', 'update changed unrelated instructions'
print('PASS: native workflow discovery and selected general agent survive update')
PY
