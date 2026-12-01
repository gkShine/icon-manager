import { describe, it, expect } from 'vitest';
import { readFileSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { processSvg } from '../src/jobs/svg-pipeline.js';
import { guardSvg } from '../src/security/svg-guard.js';
import { SecurityError } from '../src/security/limits.js';
import { resolveKey, PathGuardError } from '../src/security/path-guard.js';
import { deriveName, applyStrategy } from '../src/domain/naming.js';
import { canonicalHash } from '../src/domain/hash.js';
import { deriveLicenseStatus, buildLicenseSummary } from '../src/domain/license.js';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const fx = (name: string) => readFileSync(path.join(__dirname, 'fixtures', name), 'utf8');

describe('SVG color pipeline', () => {
  it('converts mono icon to currentColor', () => {
    const r = processSvg(fx('mono.svg'), 'currentColor');
    expect(r.body).toContain('currentColor');
    expect(r.warnings).toContain('converted-to-currentColor');
    expect(r.width).toBe(24);
    expect(r.height).toBe(24);
  });

  it('preserves multicolor in original mode', () => {
    const r = processSvg(fx('multicolor.svg'), 'original');
    expect(r.body).not.toContain('currentColor');
    expect(r.warnings).not.toContain('converted-to-currentColor');
  });

  it('never forces multicolor to currentColor', () => {
    const r = processSvg(fx('multicolor.svg'), 'currentColor');
    expect(r.warnings).toContain('multicolor-preserved');
    expect(r.body).not.toContain('currentColor');
  });
});

describe('SVG security guard', () => {
  it('rejects <script>', () => {
    expect(() => processSvg(fx('script.svg'), 'original')).toThrowError(SecurityError);
    try { processSvg(fx('script.svg'), 'original'); } catch (e) { expect((e as SecurityError).code).toBe('SVG_SCRIPT'); }
  });

  it('rejects <foreignObject>', () => {
    try { processSvg(fx('foreignobject.svg'), 'original'); expect.unreachable(); }
    catch (e) { expect((e as SecurityError).code).toBe('SVG_FOREIGN_OBJECT'); }
  });

  it('rejects DOCTYPE/entity (XXE)', () => {
    try { processSvg(fx('entity.svg'), 'original'); expect.unreachable(); }
    catch (e) { expect(['XML_ENTITY', 'XML_DOCTYPE']).toContain((e as SecurityError).code); }
  });

  it('strips event attributes and records warning', () => {
    const r = processSvg(fx('onload.svg'), 'original');
    expect(r.body).not.toContain('onload');
    expect(r.body).not.toContain('onclick');
    expect(r.warnings.some((w) => w.startsWith('removed-event-attribute'))).toBe(true);
  });

  it('rejects remote raster image references', () => {
    // guard flags the external reference; cleanupSVG rejects the <image> element.
    const g = guardSvg(fx('external-href.svg'));
    expect(g.warnings.some((w) => w.startsWith('removed-external-reference'))).toBe(true);
    try { processSvg(fx('external-href.svg'), 'original'); expect.unreachable(); }
    catch (e) { expect((e as SecurityError).code).toBe('SVG_CLEANUP_REJECTED'); }
  });

  it('rejects excessive XML depth', () => {
    let deep = '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24">';
    for (let i = 0; i < 100; i++) deep += '<g>';
    deep += '<path d="M0 0h24v24H0z"/>';
    for (let i = 0; i < 100; i++) deep += '</g>';
    deep += '</svg>';
    try { guardSvg(deep); expect.unreachable(); }
    catch (e) { expect((e as SecurityError).code).toBe('XML_TOO_DEEP'); }
  });

  it('rejects oversized SVG', () => {
    const huge = '<svg xmlns="http://www.w3.org/2000/svg"><path d="M0 0' + 'h1'.repeat(600000) + '"/></svg>';
    try { processSvg(huge, 'original'); expect.unreachable(); }
    catch (e) { expect((e as SecurityError).code).toBe('SVG_TOO_LARGE'); }
  });
});

describe('path guard', () => {
  it('rejects traversal keys', () => {
    expect(() => resolveKey('../../etc/passwd')).toThrowError(PathGuardError);
    expect(() => resolveKey('original/../../secret')).toThrowError(PathGuardError);
    expect(() => resolveKey('/etc/passwd')).toThrowError(PathGuardError);
    expect(() => resolveKey('evil/key.svg')).toThrowError(PathGuardError);
  });
  it('accepts valid keys', () => {
    expect(() => resolveKey('original/ab/test.svg')).not.toThrow();
    expect(() => resolveKey('exports/gokuai/1.0.0/gokuai.json')).not.toThrow();
  });
});

describe('naming + hash + license', () => {
  it('derives kebab names', () => {
    expect(deriveName('Arrow Left.svg')).toBe('arrow-left');
    expect(applyStrategy('home', 'prefix', 'gokuai', {})).toBe('gokuai-home');
    expect(applyStrategy('home', 'custom_map', '', { home: 'house' })).toBe('house');
  });
  it('canonical hash is stable and dimension-sensitive', () => {
    const a = canonicalHash('<path/>', 24, 24);
    expect(a).toBe(canonicalHash('<path/>', 24, 24));
    expect(a).not.toBe(canonicalHash('<path/>', 24, 25));
  });
  it('derives license status', () => {
    expect(deriveLicenseStatus('', '')).toBe('unknown');
    expect(deriveLicenseStatus('MIT', '')).toBe('needs_attribution');
    expect(deriveLicenseStatus('CC-BY-4.0', 'Credit X')).toBe('needs_attribution');
  });
  it('groups license summary with unknown warning', () => {
    const s = buildLicenseSummary([
      { icon_name: 'a', license: 'MIT', author: 'X', source_url: 'u', attribution: '' },
      { icon_name: 'b', license: '', author: '', source_url: '', attribution: '' },
    ]);
    expect(s.items.length).toBe(2);
    expect(s.warnings.find((w) => w.type === 'unknown-license')?.icons).toContain('b');
  });
});