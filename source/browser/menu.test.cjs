const { test } = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');

const html = fs.readFileSync(path.join(__dirname, 'index.html'), 'utf8');
const menu = html.match(/<select id="tapes"[\s\S]*?<\/select>/)[0];
const [plain, plus] = menu.split('<optgroup').map(part =>
  [...part.matchAll(/<option value="([^"]+)">([^<]+)</g)].map(m => ({ file: m[1], name: m[2] })));

test('every tape in the menu is included', () => {
  for (const { file } of [...plain, ...plus])
    for (const dir of ['browser', 'docs']) assert.ok(fs.existsSync(path.join(__dirname, '..', '..', dir, file)), `${dir}/${file}`);
});
test('both groups are in alphabetical order', () => {
  for (const group of [plain, plus]) {
    const names = group.map(t => t.name.replace(/ Plus$/, '').toLowerCase());
    assert.deepEqual(names, [...names].sort());
  }
});
test('the Plus tapes are named so that the page selects the Plus', () => {
  for (const { file, name } of plus) { assert.match(file, / Plus\.gtp$/); assert.match(name, / Plus$/); }
});
