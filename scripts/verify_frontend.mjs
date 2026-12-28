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
assert.ok(html.includes('data-preset-action'), 'preset lists must use event delegation via data-preset-action');
assert.ok(!html.includes('escapeJs('), 'escapeJs should be removed in favor of event delegation');
assert.ok(!html.includes('function arrayBufferToBase64'), 'dead helper arrayBufferToBase64 should stay removed');
assert.ok(html.includes('X-Chrono-Token'), 'HTTP requests must include X-Chrono-Token');
assert.ok(!html.includes('new Date().toISOString().slice(0, 10)'), 'Export filename must use local date');
assert.ok(!html.includes('.toISOString('), 'Avoid UTC toISOString for local dates');
assert.ok(html.includes('DEFAULT_PRESETS.map(p => ({ ...p, rules: cloneRules(DEFAULT_RULES) }))'), 'Restore defaults must deep-clone rules');

// 3. Verify v2.6.0 core feature hooks exist
for (const fn of ['toggleMute', 'onMasterVolumeChange', 'initGlobalKeyboardShortcuts', 'updateDocumentTitle', 'startBreakSession', 'exportHistoryCSV', 'exportFullBackupJSON', 'importFullBackupJSON', 'pruneOldHistory', 'renderHistoryStats']) {
  assert.ok(html.includes(`function ${fn}(`), `Missing expected function ${fn}`);
}

console.log('Frontend verification passed.');
