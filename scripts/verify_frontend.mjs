import assert from 'node:assert/strict';
import fs from 'node:fs';
import { execFileSync } from 'node:child_process';
import os from 'node:os';
import path from 'node:path';

const html = fs.readFileSync('src/index.html', 'utf8');

// 1. Verify all <script> blocks pass node --check
const scriptMatches = [...html.matchAll(/<script\b[^>]*>([\s\S]*?)<\/script>/gi)];
assert.ok(scriptMatches.length >= 1, 'Expected at least 1 <script> block');
for (let i = 0; i < scriptMatches.length; i++) {
  const code = scriptMatches[i][1].trim();
  if (!code) continue;
  const tmp = path.join(os.tmpdir(), `chronoglow_script_${i}.js`);
  fs.writeFileSync(tmp, code, 'utf8');
  execFileSync('node', ['--check', tmp], { stdio: 'inherit' });
  fs.unlinkSync(tmp);
}

// 2. Verify key security & isolation invariants in src/index.html
assert.ok(!html.includes('applyPreset(${p.minutes}'), 'inline onclick should use applyPresetById(id)');
assert.ok(html.includes('applyPresetById('), 'applyPresetById must exist');
assert.ok(html.includes('X-Chrono-Token'), 'HTTP requests must include X-Chrono-Token');
assert.ok(!html.includes('new Date().toISOString().slice(0, 10)'), 'Export filename must use local date');
assert.ok(html.includes('DEFAULT_PRESETS.map(p => ({ ...p, rules: cloneRules(DEFAULT_RULES) }))'), 'Restore defaults must deep-clone rules');

console.log('Frontend verification passed.');
