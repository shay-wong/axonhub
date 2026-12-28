import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { mkdtemp, readFile, rm } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import test from 'node:test';
import ts from 'typescript';

const source = await readFile(new URL('./external-urls.ts', import.meta.url), 'utf8');
const { outputText } = ts.transpileModule(source, {
  compilerOptions: {
    module: ts.ModuleKind.ESNext,
    target: ts.ScriptTarget.ES2022,
  },
});
const moduleURL = `data:text/javascript;base64,${Buffer.from(outputText).toString('base64')}`;
const { resolveExternalURLs } = await import(moduleURL);
const dockerPublishWorkflow = await readFile(new URL('../../../.github/workflows/docker-publish.yml', import.meta.url), 'utf8');
const sharedDockerWorkflow = await readFile(new URL('../../../.github/workflows/docker-build.yml', import.meta.url), 'utf8');
const dockerPRWorkflow = await readFile(new URL('../../../.github/workflows/docker-pr.yml', import.meta.url), 'utf8');
const helmWorkflow = await readFile(new URL('../../../.github/workflows/helm-chart.yml', import.meta.url), 'utf8');
const releaseWorkflow = await readFile(new URL('../../../.github/workflows/release.yml', import.meta.url), 'utf8');
const desktopWorkflow = await readFile(new URL('../../../.github/workflows/desktop-release.yml', import.meta.url), 'utf8');
const forkReleaseWorkflow = await readFile(new URL('../../../.github/workflows/stable-fork-release.yml', import.meta.url), 'utf8');
const desktopConfig = await readFile(new URL('../../../cmd/axonhub-desktop/mygo.config.ts', import.meta.url), 'utf8');

test('defaults repository-owned URLs to the fork', () => {
  const urls = resolveExternalURLs({});

  assert.equal(urls.repositoryURL, 'https://github.com/shay-wong/axonhub');
  assert.equal(urls.releasesURL, 'https://github.com/shay-wong/axonhub/releases');
});

test('derives repository URLs from the build repository', () => {
  const urls = resolveExternalURLs({
    VITE_GITHUB_REPOSITORY: 'https://github.com/example/axonhub-fork.git',
  });

  assert.equal(urls.repositoryURL, 'https://github.com/example/axonhub-fork');
});

test('only new fork tags can start release jobs, while PRs keep the non-publishing Docker test', () => {
  const triggers = (workflow) => workflow.match(/^on:\n((?: +.*\n)+)/m)?.[1].match(/^  \S.+/gm);
  assert.deepEqual(triggers(forkReleaseWorkflow), ['  push:']);
  assert.match(forkReleaseWorkflow, /^  push:\n    tags:\n      - 'v\*-fork\.\*'\n\n/m);
  assert.ok(forkReleaseWorkflow.includes('if: ${{ github.event.created && !github.event.deleted }}'));
  assert.doesNotMatch(forkReleaseWorkflow + releaseWorkflow, /git (push|tag|ls-remote)\b/);
  for (const workflow of [releaseWorkflow, desktopWorkflow, dockerPublishWorkflow, sharedDockerWorkflow, helmWorkflow]) {
    assert.deepEqual(triggers(workflow), ['  workflow_call:']);
  }
  for (const job of ['publish-docker', 'publish-binaries', 'publish-helm']) {
    assert.ok(forkReleaseWorkflow.includes(`  ${job}:\n    needs: validate-tag\n`));
  }
  assert.ok(forkReleaseWorkflow.includes('needs: [validate-tag, publish-docker, publish-release]'));
  assert.ok(forkReleaseWorkflow.includes('gh release edit "$RELEASE_NAME" --draft=false'));
  assert.ok(dockerPRWorkflow.includes('mode: test'));
  assert.ok(sharedDockerWorkflow.includes("push: ${{ inputs.mode != 'test' }}"));
});

test('the release guard accepts only fork versions and chooses the matching channel', { skip: process.platform === 'win32' }, async (t) => {
  const script = forkReleaseWorkflow.match(/Validate fork release tag[\s\S]*?run: \|\n((?: {10}.*\n|\n)+)/)?.[1];
  assert.ok(script);
  const dir = await mkdtemp(join(tmpdir(), 'axonhub-tags-'));
  t.after(() => rm(dir, { recursive: true, force: true }));
  for (const [tag, expected] of [
    ['v1.2.3-fork.12', 'stable'],
    ['v1.0.0-beta12-fork.1', 'beta'],
    ['v1.0.0-rc2-fork.1', 'beta'],
    ['v1.0.0-rc.6-fork.2', 'beta'],
    ['v1.0.0-rc.6', null],
    ['v1.0.0', null],
    ['v1.0.0-fork.0', null],
    ['v1.0.0-fork.1-extra', null],
    ['v1.0.0-dev-fork.1', null],
    ['vnext-fork.1', null],
  ]) {
    const output = join(dir, tag);
    const result = spawnSync('bash', ['-c', script], { env: { GITHUB_REF_NAME: tag, GITHUB_OUTPUT: output }, encoding: 'utf8' });
    assert.equal(result.status, expected ? 0 : 1, `${tag}: ${result.stderr}`);
    if (expected) assert.equal((await readFile(output, 'utf8')).trim(), `channel=${expected}`);
  }
});

test('release builds use the tag commit, full version and fork repository', () => {
  assert.ok(dockerPublishWorkflow.includes('uses: ./.github/workflows/docker-build.yml'));
  assert.ok(dockerPublishWorkflow.includes('mode: release'));
  for (const workflow of [dockerPublishWorkflow, releaseWorkflow, desktopWorkflow, helmWorkflow]) {
    const refs = workflow.match(/\bref: .+/g);
    assert.ok(refs?.every((ref) => ref === 'ref: ${{ github.sha }}'));
  }
  assert.ok(releaseWorkflow.includes('GORELEASER_CURRENT_TAG: ${{ github.ref_name }}'));
  assert.ok(releaseWorkflow.includes('AXONHUB_UPDATE_CHANNEL: ${{ inputs.channel }}'));
  assert.ok(releaseWorkflow.includes('--skip=validate,homebrew'));
  assert.ok(forkReleaseWorkflow.includes('group: fork-docker-${{ needs.validate-tag.outputs.channel }}\n      queue: max'));
  for (const workflow of [dockerPublishWorkflow, sharedDockerWorkflow]) {
    assert.ok(workflow.includes('TAG: ${{ github.ref_name }}'));
    assert.ok(workflow.includes("FLOATING_TAG: ${{ inputs.channel == 'stable' && 'latest' || 'beta' }}"));
  }
  assert.ok(sharedDockerWorkflow.includes('"$GITHUB_REF_NAME" > internal/build/VERSION'));
  assert.ok(sharedDockerWorkflow.includes('AXONHUB_UPDATE_REPOSITORY=${{ vars.UPDATE_REPOSITORY || github.repository }}'));
  assert.ok(sharedDockerWorkflow.includes("AXONHUB_UPDATE_CHANNEL=${{ inputs.channel || 'beta' }}"));
  assert.ok(sharedDockerWorkflow.includes('VITE_GITHUB_REPOSITORY=${{ github.repository }}'));
  assert.ok(dockerPublishWorkflow.includes('DEFAULT_DOCKERHUB_NAMESPACE: ${{ github.repository_owner }}'));
  assert.equal(dockerPublishWorkflow.includes('looplj/axonhub'), false);
  assert.equal(sharedDockerWorkflow.includes('looplj/axonhub'), false);
  assert.ok(releaseWorkflow.includes('AXONHUB_RELEASE_REPOSITORY: ${{ github.repository }}'));
  assert.ok(releaseWorkflow.includes('AXONHUB_UPDATE_REPOSITORY: ${{ vars.UPDATE_REPOSITORY || github.repository }}'));
});

test('shared frontend is built from the release tag with fork links and upload permission', () => {
  const frontendJob = releaseWorkflow.slice(releaseWorkflow.indexOf('\n  frontend:'), releaseWorkflow.indexOf('\n  goreleaser:'));
  const publishJob = forkReleaseWorkflow.slice(forkReleaseWorkflow.indexOf('\n  publish-binaries:'), forkReleaseWorkflow.indexOf('\n  publish-release:'));
  assert.ok(frontendJob.includes('ref: ${{ github.sha }}'));
  assert.ok(frontendJob.includes('VITE_GITHUB_REPOSITORY: ${{ github.repository }}'));
  assert.ok(frontendJob.includes('actions: write'));
  assert.ok(publishJob.includes('actions: write'));
});

test('download notes have one writer per release and work when desktop signing is unconfigured', () => {
  const notesJob = releaseWorkflow.slice(releaseWorkflow.indexOf('\n  notes:'));
  const condition = notesJob.match(/^\s+if: \$\{\{ (.+) \}\}$/m)?.[1];
  assert.ok(condition);
  const shouldWriteNotes = new Function('always', 'needs', `return (${condition});`);
  for (const [goreleaser, desktop, expected] of [
    ['success', 'skipped', true],
    ['success', 'success', true],
    ['skipped', 'skipped', false],
    ['failure', 'success', false],
    ['success', 'failure', false],
  ]) {
    assert.equal(shouldWriteNotes(() => true, { goreleaser: { result: goreleaser }, desktop: { result: desktop } }), expected);
  }
  assert.equal((releaseWorkflow + desktopWorkflow).match(/scripts\/release-download-notes\.py/g)?.length, 1);
  assert.ok(notesJob.includes('scripts/release-download-notes.py'));
  assert.ok(notesJob.includes('group: release-download-notes-${{ github.repository }}-${{ github.ref_name }}'));
  assert.ok(notesJob.includes('DOCKERHUB_IMAGE: ${{ vars.DOCKERHUB_IMAGE || vars.DOCKERHUB_NAME || vars.DOCKERHUB_NAMESPACE || secrets.DOCKERHUB_IMAGE || secrets.DOCKERHUB_NAME || secrets.DOCKERHUB_NAMESPACE }}'));
});

test('desktop releases receive the fork tag and require a configured signing key', () => {
  const desktopJob = releaseWorkflow.slice(releaseWorkflow.indexOf('\n  desktop:'));
  assert.ok(desktopJob.includes("if: ${{ vars.MYGO_UPDATER_PUBLIC_KEY != '' }}"));
  assert.ok(desktopJob.includes('frontend-artifact: frontend-dist'));
  assert.ok(desktopWorkflow.includes('RELEASE_TAG: ${{ github.ref_name }}'));
  assert.ok(desktopWorkflow.includes('AXONHUB_RELEASE_REPOSITORY: ${{ github.repository }}'));
  assert.ok(desktopWorkflow.includes('VITE_GITHUB_REPOSITORY: ${{ github.repository }}'));
  assert.ok(desktopWorkflow.includes('MYGO_UPDATER_PUBLIC_KEY: ${{ vars.MYGO_UPDATER_PUBLIC_KEY }}'));
  assert.ok(desktopWorkflow.includes('MYGO_UPDATER_PRIVATE_KEY: ${{ secrets.MYGO_UPDATER_PRIVATE_KEY }}'));
});

test('desktop config uses fork updates only with an explicit public key', () => {
  const { outputText } = ts.transpileModule(desktopConfig, { compilerOptions: { module: ts.ModuleKind.CommonJS } });
  const evaluate = (env) => {
    const exports = {};
    new Function('exports', 'require', 'process', outputText)(exports, (name) => {
      assert.equal(name, 'node:fs');
      return { readFileSync: () => 'v1.0.0-rc2-fork.1\n', mkdirSync() {}, writeFileSync() {} };
    }, { env });
    return exports.default;
  };
  assert.equal(evaluate({}).updates, undefined);
  assert.equal(evaluate({ MYGO_UPDATER_PUBLIC_KEY: '  ' }).updates, undefined);
  const config = evaluate({ MYGO_UPDATER_PUBLIC_KEY: ' test-public-key ' });
  assert.equal(config.version, '1.0.0-rc2-fork.1');
  assert.equal(config.updates.github, 'shay-wong/axonhub');
  assert.equal(config.updates.publicKey, 'test-public-key');
  assert.equal(config.updates.tagPrefix, 'v');
  assert.equal(evaluate({ AXONHUB_RELEASE_REPOSITORY: 'example/fork', MYGO_UPDATER_PUBLIC_KEY: 'key' }).updates.github, 'example/fork');
});
