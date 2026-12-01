export type LicenseStatus = 'verified' | 'needs_attribution' | 'restricted' | 'unknown' | 'review_required';

const RESTRICTED = new Set<string>([]); // configurable internal blocklist (post-MVP admin)
const ATTRIBUTION_LICENSES = /^(cc-by|cc by|by-|apache|mit|bsd)/i;

export function deriveLicenseStatus(license: string, attribution: string): LicenseStatus {
  const lic = (license || '').trim();
  if (!lic || lic.toLowerCase() === 'unknown') return 'unknown';
  if (RESTRICTED.has(lic.toLowerCase())) return 'restricted';
  if (attribution && attribution.trim()) return 'needs_attribution';
  if (ATTRIBUTION_LICENSES.test(lic)) return 'needs_attribution';
  return 'verified';
}

export interface LicenseSourceItem {
  icon_name: string;
  license: string;
  author: string;
  source_url: string;
  attribution: string;
  collection_prefix?: string;
}

export interface LicenseSummary {
  generated_at: string;
  items: Array<{
    license: string;
    source: string;
    author: string;
    icons: string[];
    attribution: string;
  }>;
  warnings: Array<{ type: string; icons: string[] }>;
}

export function buildLicenseSummary(sources: LicenseSourceItem[]): LicenseSummary {
  const groups = new Map<string, LicenseSummary['items'][number]>();
  const unknown: string[] = [];
  const restricted: string[] = [];
  for (const s of sources) {
    const lic = (s.license || '').trim() || 'unknown';
    if (lic === 'unknown') unknown.push(s.icon_name);
    if (RESTRICTED.has(lic.toLowerCase())) restricted.push(s.icon_name);
    const key = `${lic}|${s.source_url}|${s.author}`;
    let g = groups.get(key);
    if (!g) {
      g = { license: lic, source: s.source_url, author: s.author, icons: [], attribution: s.attribution };
      groups.set(key, g);
    }
    g.icons.push(s.icon_name);
  }
  const warnings: LicenseSummary['warnings'] = [];
  if (unknown.length) warnings.push({ type: 'unknown-license', icons: unknown });
  if (restricted.length) warnings.push({ type: 'restricted-license', icons: restricted });
  return {
    generated_at: new Date().toISOString(),
    items: Array.from(groups.values()),
    warnings,
  };
}