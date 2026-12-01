import { SVG, cleanupSVG, runSVGO, parseColors, isEmptyColor } from '@iconify/tools';
import { guardSvg } from '../security/svg-guard.js';
import { assertSvgSize, SecurityError } from '../security/limits.js';
import { canonicalHash } from '../domain/hash.js';

export type ColorMode = 'currentColor' | 'original';

export interface ProcessedIcon {
  body: string;
  width: number;
  height: number;
  contentHash: string;
  warnings: string[];
}

// processSvg runs the security + normalization pipeline on untrusted SVG text.
export function processSvg(content: string, colorMode: ColorMode): ProcessedIcon {
  assertSvgSize(Buffer.byteLength(content, 'utf8'));
  const pre = guardSvg(content);
  const warnings = [...pre.warnings];

  let svg: SVG;
  try {
    svg = new SVG(content);
  } catch (err) {
    throw new SecurityError('SVG_PARSE_ERROR', `Cannot parse SVG: ${(err as Error).message}`);
  }

  try {
    cleanupSVG(svg);
  } catch (err) {
    throw new SecurityError('SVG_CLEANUP_REJECTED', `SVG rejected by cleanup: ${(err as Error).message}`);
  }

  // Detect distinct colors without mutating, to decide mono vs multicolor.
  const colors = new Set<string>();
  parseColors(svg, {
    callback: (_attr, colorStr, color) => {
      if (color && !isEmptyColor(color)) colors.add(colorStr);
      return colorStr;
    },
  });
  const isMono = colors.size <= 1;

  if (colorMode === 'currentColor') {
    if (isMono) {
      parseColors(svg, {
        defaultColor: 'currentColor',
        callback: (_attr, colorStr, color) => (!color || isEmptyColor(color) ? colorStr : 'currentColor'),
      });
      warnings.push('converted-to-currentColor');
    } else {
      // Never force multicolor icons to currentColor.
      warnings.push('multicolor-preserved');
    }
  }

  try {
    runSVGO(svg);
  } catch (err) {
    throw new SecurityError('SVG_SVGO_REJECTED', `SVG rejected by optimizer: ${(err as Error).message}`);
  }

  const icon = svg.getIcon();
  const body = icon.body || '';
  if (!body) {
    throw new SecurityError('SVG_EMPTY', 'SVG has no renderable content after cleanup');
  }
  const width = icon.width || 24;
  const height = icon.height || 24;

  // Re-validate the cleaned output (defense in depth).
  const post = guardSvg(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${width} ${height}">${body}</svg>`);
  warnings.push(...post.warnings);

  return {
    body,
    width,
    height,
    contentHash: canonicalHash(body, width, height),
    warnings: Array.from(new Set(warnings)),
  };
}