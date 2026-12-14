import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { spawnSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const REPO_ROOT = path.resolve(__dirname, '..');
const PREVIEW_GIFS = ['jelly.gif', 'fireflies.gif', 'boats.gif', 'snow.gif'];

test('agy plugin validate --strict passes with zero errors and warnings', (t) => {
  const probe = spawnSync('agy', ['--version'], { encoding: 'utf8' });
  if (probe.error || probe.status !== 0) {
    t.skip('agy CLI binary not available in PATH');
    return;
  }

  const res = spawnSync('agy', ['plugin', 'validate', REPO_ROOT, '--strict', '--json'], {
    encoding: 'utf8',
  });

  assert.equal(res.status, 0, `agy plugin validate failed:\n${res.stdout}\n${res.stderr}`);
  const parsed = JSON.parse(res.stdout);
  assert.equal(parsed.name, 'agy-theme');
  assert.deepEqual(parsed.findings, []);
  assert.equal(parsed.components.hooks, 1);
  assert.equal(parsed.components.skills, 1);
  assert.equal(parsed.components.rules, 1);
});

test('plugin.json and package.json declare 4npg/agy-theme public metadata', () => {
  const plugin = JSON.parse(fs.readFileSync(path.join(REPO_ROOT, 'plugin.json'), 'utf8'));
  const pkg = JSON.parse(fs.readFileSync(path.join(REPO_ROOT, 'package.json'), 'utf8'));

  assert.equal(plugin.name, 'agy-theme');
  assert.equal(plugin.author, '4npg');
  assert.equal(plugin.repository, 'https://github.com/4npg/agy-theme');
  assert.equal(plugin.homepage, 'https://github.com/4npg/agy-theme#readme');

  assert.equal(pkg.name, 'agy-theme');
  assert.equal(pkg.repository, 'https://github.com/4npg/agy-theme');
  assert.equal(pkg.homepage, 'https://github.com/4npg/agy-theme#readme');
  assert.ok(pkg.scripts.build.includes('-trimpath'), 'package.json build script must use -trimpath');
});

test('bin/agy-theme.exe contains no leaked local user paths', () => {
  const binBuf = fs.readFileSync(path.join(REPO_ROOT, 'bin', 'agy-theme.exe'));
  const match = binBuf.toString('latin1').match(/Users[/\\]Admin/i);
  assert.equal(
    match,
    null,
    'bin/agy-theme.exe must be compiled with -trimpath (no Users/Admin paths)',
  );
});

test('.gitignore excludes internal docs/superpowers and backup .old binaries', () => {
  const lines = fs
    .readFileSync(path.join(REPO_ROOT, '.gitignore'), 'utf8')
    .split(/\r?\n/)
    .map((line) => line.trim());

  assert.ok(lines.includes('docs/superpowers/'), '.gitignore must exclude docs/superpowers/');
  assert.ok(lines.includes('bin/*.old'), '.gitignore must exclude bin/*.old');
});

test('preview GIF assets exist and are valid compact GIF89a files', () => {
  for (const file of PREVIEW_GIFS) {
    const fullPath = path.join(REPO_ROOT, 'assets', 'previews', file);
    assert.ok(fs.existsSync(fullPath), `Missing preview GIF: assets/previews/${file}`);
    const buf = fs.readFileSync(fullPath);
    assert.equal(buf.subarray(0, 6).toString('ascii'), 'GIF89a', `${file} must start with GIF89a`);
    assert.ok(buf.length > 10_000, `${file} is unexpectedly tiny (${buf.length} bytes)`);
    assert.ok(buf.length <= 2_600_000, `${file} exceeds 2.6 MB (${buf.length} bytes)`);
  }
});

test('README.md and README.vi.md satisfy bilingual public release contracts', () => {
  const catalog = JSON.parse(
    fs.readFileSync(path.join(REPO_ROOT, 'engine', 'themes-catalog.json'), 'utf8'),
  );
  assert.equal(catalog.length, 53);

  const checks = [
    { file: 'README.md', otherLink: 'README.vi.md' },
    { file: 'README.vi.md', otherLink: 'README.md' },
  ];

  for (const { file, otherLink } of checks) {
    const fullPath = path.join(REPO_ROOT, file);
    assert.ok(fs.existsSync(fullPath), `Missing ${file}`);
    const content = fs.readFileSync(fullPath, 'utf8');

    assert.ok(content.includes(otherLink), `${file} must link to ${otherLink}`);
    assert.ok(
      content.includes('https://github.com/4npg/agy-theme.git'),
      `${file} must include git clone URL for 4npg/agy-theme`,
    );
    assert.ok(content.includes('agy plugin install'), `${file} must document agy plugin install`);
    assert.ok(content.includes('/agy-theme:theme'), `${file} must use /agy-theme:theme commands`);
    assert.ok(content.includes('agy-theme pick'), `${file} must document agy-theme pick`);
    assert.ok(content.includes('`Tab`'), `${file} must document Tab polarity cycling in picker`);
    assert.ok(content.includes('Go 1.26+'), `${file} must match go.mod Go 1.26+ requirement`);
    assert.ok(content.includes('go build -trimpath'), `${file} must include -trimpath in go build`);
    assert.doesNotMatch(
      content,
      /Go 1\.22\+/,
      `${file} must not list outdated Go 1.22+ requirement`,
    );
    assert.doesNotMatch(
      content,
      /(?:display name, or `dark`\/`light`|tên hiển thị hoặc `dark`\/`light`)/i,
      `${file} must not claim letter typing filters by dark/light (Tab handles polarity)`,
    );
    assert.ok(
      content.includes('erlttt0/antigravity-ascii-wallpapers'),
      `${file} must credit erlttt0/antigravity-ascii-wallpapers`,
    );

    assert.doesNotMatch(
      content,
      /agy plugin install\s+https?:\/\//i,
      `${file} must not document broken URL-based agy plugin install`,
    );
    assert.doesNotMatch(
      content,
      /antigravity-cli-ascii-themes/i,
      `${file} must not reference legacy antigravity-cli-ascii-themes repo`,
    );
    assert.doesNotMatch(
      content,
      /C:\\Users\\Admin/i,
      `${file} must not leak local machine paths`,
    );

    for (const gif of PREVIEW_GIFS) {
      assert.ok(
        content.includes(`assets/previews/${gif}`),
        `${file} must embed assets/previews/${gif}`,
      );
    }

    for (const theme of catalog) {
      assert.ok(
        content.includes(`\`${theme.id}\``),
        `${file} is missing theme ID \`${theme.id}\``,
      );
    }
  }
});
