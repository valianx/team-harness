import assert from "node:assert/strict";
import fs from "node:fs/promises";
import os from "node:os";
import path from "node:path";
import test from "node:test";
import { inspectPiWorkspace } from "../runtime/pi/context.mjs";

test('retained source-bound Space takes precedence and both native operations remain exactly unavailable', async t => {
  const directory = await fs.mkdtemp(path.join(os.tmpdir(), 'th-pi-bound-space-'));
  t.after(() => fs.rm(directory, { recursive: true, force: true }));
  const binding = { context: { kind: 'gpt-space', space_id: 'space_fixture', container_page_id: 'page_container',
    effort_page_id: 'page_effort', url: 'https://chatgpt.com/space/page_effort', created_date: '2026-10-17', slug: 'retained-context',
    source_associations: [{ kind: 'repository', identity: 'repository:merchant', role: 'writable-owner', verified: true,
      host_paths: [{ host: 'fixture', path: directory }] }] }, operational_directory: null };
  const retained = [{ type: 'custom', customType: 'th-workspace-binding', data: { binding } }];
  const before = structuredClone(retained);
  for (const settings of [{ 'workspace-mode': 'local' }, { 'workspace-mode': null, 'logs-mode': 'obsidian' }]) {
    const selected = inspectPiWorkspace(settings, retained);
    assert.equal(selected.status, 'ready');
    assert.deepEqual(selected.binding, binding);
    assert.deepEqual(selected.operations, {
      read: { status: 'unavailable', operation: 'read', reason_code: 'native_space_read_unavailable' },
      write: { status: 'unavailable', operation: 'write', reason_code: 'native_space_write_unavailable' },
    });
    assert.deepEqual(await fs.readdir(directory), []);
    assert.deepEqual(retained, before);
  }
  const unbound = inspectPiWorkspace({ 'workspace-mode': 'gpt-space' });
  assert.equal(unbound.status, 'pending');
  assert.equal(unbound.binding, null);
  assert.equal(unbound.operations.read.reason_code, 'native_space_read_unavailable');
});
