import { readFileSync } from 'node:fs';
import crypto from 'node:crypto';
import { validateIconSet } from '@iconify/utils';
import { IconSet } from '@iconify/tools';

// Standalone export validator (docs 10 §5): parse → validateIconSet → IconSet →
// every icon must render. Prints sha256 and icon count.
const file = process.argv[2];
if (!file) {
  console.error('usage: verify-export <path-to-icons.json>');
  process.exit(2);
}
const text = readFileSync(file, 'utf8');
const data = JSON.parse(text);
const validated = validateIconSet(data);
const set = new IconSet(validated);
const names = set.list();
let rendered = 0;
for (const name of names) {
  if (!set.toSVG(name)) {
    console.error(`Icon cannot be rendered: ${name}`);
    process.exit(1);
  }
  rendered++;
}
const hash = crypto.createHash('sha256').update(text).digest('hex');
console.log(JSON.stringify({
  valid: true,
  prefix: validated.prefix,
  icon_count: names.length,
  rendered,
  sha256: hash,
}, null, 2));