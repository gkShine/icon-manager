import { validateIconSet } from '@iconify/utils';
import { IconSet } from '@iconify/tools';
import { readKey } from '../storage/adapter.js';
import { assertJsonSize } from '../security/limits.js';
import type { JobContext, JobResult } from './types.js';

export async function runValidateIconifyJson(payload: { json_key: string }, _ctx: JobContext): Promise<JobResult> {
  const buf = await readKey(payload.json_key);
  assertJsonSize(buf.length);
  const errors: string[] = [];
  const warnings: string[] = [];
  let data: any;
  try {
    data = JSON.parse(buf.toString('utf8'));
  } catch (err) {
    return { valid: false, prefix: '', icon_count: 0, errors: [`JSON parse error: ${(err as Error).message}`], warnings };
  }
  let validated: any;
  try {
    validated = validateIconSet(data);
  } catch (err) {
    return { valid: false, prefix: data?.prefix || '', icon_count: 0, errors: [`validateIconSet: ${(err as Error).message}`], warnings };
  }
  const set = new IconSet(validated);
  const names = set.list();
  for (const name of names) {
    if (!set.toSVG(name)) {
      errors.push(`Icon cannot be rendered: ${name}`);
    }
  }
  if (!validated.info?.license) warnings.push('missing-license-info');
  return {
    valid: errors.length === 0,
    prefix: validated.prefix || '',
    icon_count: names.length,
    errors,
    warnings,
  };
}