import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import ts from 'typescript';
import { getModelFetchBaseURL } from '../data/channel-realtime.ts';
import { buildFetchModelsProxy } from './channels-fetch-models-proxy.ts';

const source = readFileSync(new URL('./channels-action-dialog.tsx', import.meta.url), 'utf8');
const ast = ts.createSourceFile('dialog.tsx', source, ts.ScriptTarget.Latest, true, ts.ScriptKind.TSX);
let callback;
function visit(node) {
  if (ts.isVariableDeclaration(node) && node.name.getText(ast) === 'handleFetchModels') {
    callback = node.initializer.arguments[0].getText(ast);
  }
  ts.forEachChild(node, visit);
}
visit(ast);
assert.ok(callback);
const helperNames = ['getFetchModelsApiKey', 'isClaudeCodeOAuthCredential', 'parseOauthToken'];
const helpers = ast.statements.filter((node) => ts.isFunctionDeclaration(node) && helperNames.includes(node.name?.text));
assert.equal(helpers.length, helperNames.length);
const { outputText } = ts.transpileModule(`${helpers.map((node) => node.getText(ast)).join('\n')}
export function createHandler(deps) {
  const { form, disabledKeySet, fetchModels, availableModelFetchAPIKeys, modelFetchAPIKey,
    isEdit, currentRow, authMode, toast, catalogGeneration, keepSavedClaudeOAuth,
    proxyType, proxyUrl, proxyConfig, ProxyType, buildFetchModelsProxy, getModelFetchBaseURL, selectedApiFormat, realtimeHost, setModelCatalog, setFetchedModels, setFetchedModelPrices,
    setUseFetchedModels, setShowFetchedModelsPanel, setShowSupportedModelsPanel,
    setShowApiKeysPanel, setSelectedFetchedModels, setFetchedModelsSearch,
    setShowNotAddedModelsOnly, setApplyPatternFilter } = deps;
  return ${callback};
}`, { compilerOptions: { module: ts.ModuleKind.ESNext, target: ts.ScriptTarget.ES2023 } });
const { createHandler } = await import(`data:text/javascript;base64,${Buffer.from(outputText).toString('base64')}`);

function setup(values, overrides = {}, respond = async () => ({ models: [], fallback: false })) {
  const calls = [];
  const errors = [];
  const state = {};
  const setters = Object.fromEntries([
    'modelCatalog', 'fetchedModels', 'fetchedModelPrices', 'useFetchedModels',
    'showFetchedModelsPanel', 'showSupportedModelsPanel', 'showApiKeysPanel',
    'selectedFetchedModels', 'fetchedModelsSearch', 'showNotAddedModelsOnly', 'applyPatternFilter',
  ].map((key) => [`set${key[0].toUpperCase()}${key.slice(1)}`, (value) => { state[key] = value; }]));
  const deps = {
    form: { getValues: (name) => values[name] },
    disabledKeySet: new Set(), availableModelFetchAPIKeys: [], modelFetchAPIKey: '',
    isEdit: false, currentRow: undefined, authMode: 'third-party',
    catalogGeneration: { current: 0 }, keepSavedClaudeOAuth: false,
    proxyType: 'environment', proxyUrl: '', proxyConfig: {}, ProxyType: { URL: 'url' }, buildFetchModelsProxy, getModelFetchBaseURL, selectedApiFormat: '', realtimeHost: '',
    toast: { error: (error) => errors.push(error) },
    fetchModels: { mutateAsync: async (input) => {
      calls.push(input);
      return respond(input, deps);
    } },
    ...setters,
    ...overrides,
  };
  return { run: createHandler(deps), calls, errors, state };
}

test('Vertex discovery skips disabled keys, keeps each project binding and stops at first success', async () => {
  const rows = ['disabled', 'bad', 'good', 'unused'].map((key) => ({ apiKey: key, projectID: `project-${key}`, region: 'global' }));
  const values = { type: 'gemini_vertex', baseURL: 'https://vertex.example/v1', 'credentials.vertexApiKeys': rows };
  const scenario = setup(values, {
    disabledKeySet: new Set(['disabled']),
    isEdit: true, currentRow: { id: 'channel-1' }, authMode: 'third-party',
  }, async (input) => ({ models: [], error: input.apiKey === 'good' ? undefined : 'rejected' }));
  await scenario.run();
  assert.deepEqual(scenario.errors, []);
  assert.deepEqual(scenario.calls.map(({ apiKey, projectID, region }) => ({ apiKey, projectID, region })), [
    { apiKey: 'bad', projectID: 'project-bad', region: 'global' },
    { apiKey: 'good', projectID: 'project-good', region: 'global' },
  ]);
  assert.equal(scenario.state.showFetchedModelsPanel, true);
});

test('Codex third-party discovery sends the selected plain key first without inherited OAuth', async () => {
  const scenario = setup({
    type: 'codex', baseURL: 'https://relay.example/v1',
    'credentials.apiKey': '{"access_token":"old-account"}',
  }, { availableModelFetchAPIKeys: ['first', 'selected'], modelFetchAPIKey: 'selected' });
  await scenario.run();
  assert.equal(scenario.calls.length, 1);
  assert.equal(scenario.calls[0].apiKey, undefined);
  assert.deepEqual(scenario.calls[0].apiKeys, ['selected', 'first']);
});

test('saved Claude OAuth preview keeps the stored credential current and passes draft proxy settings', async () => {
  const baseURL = 'https://api.anthropic.com/v1';
  const scenario = setup({
    type: 'claudecode', baseURL, 'credentials.apiKey': '{"access_token":"stale-form-token"}',
  }, {
    authMode: 'official', isEdit: true, keepSavedClaudeOAuth: true,
    currentRow: { id: 'saved', baseURL, settings: { proxy: { disableConnectionReuse: true } } },
    proxyType: 'url', proxyConfig: { url: 'http://proxy.example:8080' },
  });
  await scenario.run();
  const input = scenario.calls[0];
  assert.equal(input.channelID, 'saved');
  assert.equal(input.apiKey, undefined);
  assert.equal(input.apiKeys, undefined);
  assert.equal(input.proxy, undefined);
  assert.equal(scenario.state.modelCatalog.provider, 'claudecode');
});

test('blank Claude OAuth draft does not borrow the saved third-party credential', async () => {
  const baseURL = 'https://api.anthropic.com/v1';
  const scenario = setup({ type: 'claudecode', baseURL, 'credentials.apiKey': '' }, {
    authMode: 'official', isEdit: true, currentRow: { id: 'old-channel', baseURL },
    availableModelFetchAPIKeys: ['old-plain-key'], modelFetchAPIKey: 'old-plain-key',
  });
  await scenario.run();
  assert.equal(scenario.calls[0].channelID, undefined);
  assert.equal(scenario.calls[0].apiKey, undefined);
  assert.equal(scenario.calls[0].apiKeys, undefined);
});

test('Claude third-party discovery prefers the selected key list to an old single key', async () => {
  const scenario = setup({
    type: 'claudecode', baseURL: 'https://relay.example/v1', 'credentials.apiKey': 'old-single-key',
  }, { availableModelFetchAPIKeys: ['first', 'selected'], modelFetchAPIKey: 'selected' });
  await scenario.run();
  assert.equal(scenario.calls[0].apiKey, undefined);
  assert.deepEqual(scenario.calls[0].apiKeys, ['selected', 'first']);
});

test('a superseded catalog response does not replace the current form state', async () => {
  const scenario = setup({ type: 'openai', baseURL: 'https://relay.example/v1' }, {}, async (_input, deps) => {
    deps.catalogGeneration.current++;
    return { models: [{ id: 'stale' }], fallback: false };
  });
  await scenario.run();
  assert.equal(scenario.calls.length, 1);
  assert.deepEqual(scenario.state, {});
});
