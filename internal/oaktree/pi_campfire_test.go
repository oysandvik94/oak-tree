package oaktree

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestPiCampfireBridgeScopesSteerToOneRun(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	dir, err := os.MkdirTemp("", "oak-steer-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	script := piOfficeBridgeSource + "\n" + piCampfireSource + `
import assert from 'node:assert/strict';
const handlers = new Map();
const officeMessages = [];
const pi = {
  events: {on(){}},
  on(event, handler) { const list = handlers.get(event) || []; list.push(handler); handlers.set(event, list); },
  sendUserMessage(text, options) { officeMessages.push({text, options}); },
};
const emit = (event, data, ctx) => (handlers.get(event) || []).map(handler => handler(data, ctx)).find(result => result !== undefined);
const steering = createCampfireSteering(pi);
const bridge = createOfficeQuestionBridge(pi, () => ({session_id:'pi', tmux_pane:'%1', session_file:'/tmp/pi'}), steering);
await bridge.start();
const dir = path.join(process.env.OAK_TREE_STATE_DIR, 'office-bridges');
const socket = path.join(dir, (await fs.promises.readdir(dir))[0]);
const call = (request) => new Promise((resolve, reject) => {
  let output = '';
  const client = net.createConnection(socket, () => client.write(JSON.stringify(request)+'\n'));
  client.on('data', data => output += data);
  client.on('end', () => resolve(JSON.parse(output)));
  client.on('error', reject);
});
const controller = new AbortController();
const ctx = {mode:'tui', signal:controller.signal};
const nextCtx = {mode:'tui', signal:new AbortController().signal};
const text = 'Private reply with its original quote.';
try {
  emit('agent_start', {}, ctx);
  emit('context_with_system', {messages:[]}, ctx);
  const {identity, campfireRunId} = await call({op:'list'});
  const request = {op:'campfire_steer', identity, runId:campfireRunId, requestId:'a'.repeat(32), text};
  assert.ok(campfireRunId);
  for (const key of Object.keys(identity)) {
    assert.equal((await call({...request, identity:{...identity, [key]:'wrong'}})).error, 'closed');
  }
  assert.equal((await call({...request, runId:'b'.repeat(48)})).error, 'closed');
  assert.equal((await call(request)).ok, true);
  assert.equal((await call(request)).ok, true);
  assert.deepEqual(officeMessages, []);
  assert.equal(emit('context_with_system', {messages:[]}, ctx), undefined);
  const boundary = emit('turn_end', {entries:[], outcome:'completed'}, ctx);
  assert.equal(boundary.continue, true);
  assert.equal(boundary.entries.length, 1);
  assert.ok(!JSON.stringify(boundary).includes(text));
  const [entry] = boundary.entries;
  const messages = [{role:'custom', customType:entry.customType, details:entry.details, timestamp:1}];
  assert.deepEqual(emit('context_with_system', {messages}, ctx).messages, [{role:'user', content:[{type:'text',text}],timestamp:1}]);
  controller.abort();
  assert.deepEqual(emit('context_with_system', {messages}, ctx).messages, []);
  assert.equal((await call(request)).error, 'closed');
  emit('agent_end', {}, ctx);
  emit('agent_start', {}, nextCtx);
  assert.deepEqual(emit('context_with_system', {messages}, nextCtx).messages, []);
  assert.equal((await call(request)).error, 'closed');
  assert.equal((await call({op:'message',identity,text:'Office reply'})).ok, true);
  assert.deepEqual(officeMessages, [{text:'Office reply',options:{deliverAs:'followUp'}}]);
} finally { await bridge.stop(); }
`
	file := filepath.Join(dir, "bridge.mjs")
	if err := os.WriteFile(file, []byte(script), 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, node, file)
	cmd.Env = append(os.Environ(), "OAK_TREE_STATE_DIR="+dir, "OAK_TREE_SESSION_ID=managed", "OAK_TREE_AGENT_ROLE=junior")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("Campfire bridge harness: %v: %s", err, output)
	}
}
