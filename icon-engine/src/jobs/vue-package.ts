import { parse, compileScript } from '@vue/compiler-sfc';
import JSZip from 'jszip';
import type { LicenseSummary } from '../domain/license.js';
import { sha256Hex } from '../storage/adapter.js';

export interface VuePackageIcon {
  name: string;
  body: string;
  width: number;
  height: number;
}

export interface VuePackageInput {
  prefix: string;
  version: string;
  icons: VuePackageIcon[];
  aliases?: Record<string, string>;
  include_aliases?: boolean;
  info?: Record<string, unknown>;
}

function toPascal(name: string): string {
  const p = name
    .split('-')
    .filter(Boolean)
    .map((s) => s.charAt(0).toUpperCase() + s.slice(1))
    .join('');
  return /^[0-9]/.test(p) ? `Icon${p}` : p || 'Icon';
}

// Sanitized bodies are static SVG markup (no scripts / external refs). They are
// inlined as template children, never via v-html, so the compiled render fn is
// plain vnode creation. currentColor in the body resolves from the CSS `color`
// property, which works for both fill-based and stroke-based monochrome icons
// and leaves multicolor fills untouched.
function sfcSource(icon: VuePackageIcon): string {
  const body = icon.body.trim();
  return `<template>
  <svg
    xmlns="http://www.w3.org/2000/svg"
    :width="size"
    :height="size"
    viewBox="0 0 ${icon.width} ${icon.height}"
    :style="color ? { color } : undefined"
    v-bind="$attrs"
  >
    ${body}
  </svg>
</template>

<script setup>
defineOptions({ name: '${toPascal(icon.name)}', inheritAttrs: false })
defineProps({
  size: { type: [String, Number], default: '1em' },
  color: { type: String, default: undefined },
})
</script>
`;
}

function compileComponent(name: string, source: string): string {
  const id = `im-${name}`;
  const { descriptor, errors } = parse(source, { filename: `${name}.vue` });
  if (errors.length) {
    throw new Error(`vue SFC parse failed for ${name}: ${errors[0].message}`);
  }
  const script = compileScript(descriptor, { id, inlineTemplate: true, isProd: true });
  return script.content;
}

function readme(input: VuePackageInput, pkgName: string, exports: string[]): string {
  const sample = exports.slice(0, 3).join(', ') || 'Home';
  const libName = (input.info?.name as string) || input.prefix;
  return `# ${pkgName}

${libName} 图标库的 Vue 3 组件包，共 ${input.icons.length} 个图标。
组件已预编译为渲染函数，**无需任何额外构建配置**，可在任意 Vue 3 项目中直接按需导入，用法与 \`@element-plus/icons-vue\` 一致。

## 安装

\`\`\`bash
# 解压后将本目录作为本地依赖安装
pnpm add file:./${pkgName}
# 或 npm install ./${pkgName}
\`\`\`

## 按需导入（推荐，可 tree-shaking）

\`\`\`vue
<script setup lang="ts">
import { ${sample} } from '${pkgName}'
</script>

<template>
  <${exports[0] || 'Home'} />
  <${exports[0] || 'Home'} :size="24" color="#5d87ff" />
</template>
\`\`\`

每个组件接受以下 props：

| Prop   | 类型               | 默认值  | 说明                          |
| ------ | ------------------ | ------- | ----------------------------- |
| size   | string \\| number   | \`'1em'\` | 宽高，支持 \`24\` / \`'2em'\`     |
| color  | string             | —       | 单色图标颜色（多色图标保留原色） |

其余 attribute（如 \`class\`、\`style\`、\`aria-label\`）会透传到根 \`<svg>\`。
单色图标使用 \`currentColor\`，默认继承文字颜色。

## 配合 Element Plus

\`\`\`vue
<el-icon :size="20"><${exports[0] || 'Home'} /></el-icon>
\`\`\`

## 全局注册（可选）

\`\`\`ts
import { createApp } from 'vue'
import Icons from '${pkgName}'
import App from './App.vue'

createApp(App).use(Icons).mount('#app')
\`\`\`

## 许可证

见 \`licenses.json\`。使用图标时请遵守对应来源的许可证与署名要求。
`;
}

export async function buildVuePackage(
  input: VuePackageInput,
  licenseSummary: LicenseSummary,
): Promise<{ zip: Buffer; componentCount: number; exportNames: string[]; contentHash: string }> {
  const pkgName = `${input.prefix}-icons-vue`;
  const used = new Set<string>();
  const components: Array<{ name: string; pascal: string; icon: VuePackageIcon }> = [];

  for (const icon of input.icons) {
    let pascal = toPascal(icon.name);
    let candidate = pascal;
    let n = 2;
    while (used.has(candidate)) candidate = `${pascal}${n++}`;
    pascal = candidate;
    used.add(pascal);
    components.push({ name: icon.name, pascal, icon });
  }

  // Alias named exports reuse the target component (no extra files).
  const aliasExports: Array<{ pascal: string; targetPascal: string }> = [];
  if (input.include_aliases !== false && input.aliases) {
    const byName = new Map(components.map((c) => [c.name, c.pascal]));
    for (const [alias, target] of Object.entries(input.aliases)) {
      const targetPascal = byName.get(target);
      if (!targetPascal) continue;
      let pascal = toPascal(alias);
      let candidate = pascal;
      let n = 2;
      while (used.has(candidate)) candidate = `${pascal}${n++}`;
      pascal = candidate;
      used.add(pascal);
      aliasExports.push({ pascal, targetPascal });
    }
  }

  const exportNames = [...components.map((c) => c.pascal), ...aliasExports.map((a) => a.pascal)];
  const zip = new JSZip();
  const entries = new Map<string, string>();
  const rawFile = zip.file.bind(zip);
  const add = (path: string, content: string) => {
    rawFile(path, content);
    entries.set(path, content);
  };

  // Source SFCs + source barrel (for consumers who prefer source distribution).
  const srcIndex: string[] = [];
  for (const c of components) {
    const source = sfcSource(c.icon);
    add(`src/components/${c.pascal}.vue`, source);
    add(`dist/components/${c.pascal}.mjs`, compileComponent(c.pascal, source));
    srcIndex.push(`export { default as ${c.pascal} } from './components/${c.pascal}.vue'`);
  }
  for (const a of aliasExports) {
    srcIndex.push(`export { ${a.targetPascal} as ${a.pascal} } from './components/${a.targetPascal}.vue'`);
  }
  add('src/index.ts', srcIndex.join('\n') + '\n');
  add(
    'src/shims-vue.d.ts',
    "declare module '*.vue' {\n  import type { DefineComponent } from 'vue'\n  const component: DefineComponent<{}, {}, any>\n  export default component\n}\n",
  );

  // Compiled barrel: named exports + optional global-install plugin.
  const distIndex: string[] = [];
  for (const c of components) {
    distIndex.push(`import ${c.pascal} from './components/${c.pascal}.mjs'`);
  }
  distIndex.push('');
  for (const c of components) {
    distIndex.push(`export { ${c.pascal} }`);
  }
  for (const a of aliasExports) {
    distIndex.push(`export { ${a.targetPascal} as ${a.pascal} }`);
  }
  distIndex.push('');
  distIndex.push(`export const icons = { ${exportNames.join(', ')} }`);
  distIndex.push('export default {');
  distIndex.push('  install(app) {');
  distIndex.push('    for (const name in icons) app.component(name, icons[name])');
  distIndex.push('  },');
  distIndex.push('}');
  add('dist/index.mjs', distIndex.join('\n') + '\n');

  // Type declarations for the compiled barrel.
  const dts: string[] = [
    "import type { App, DefineComponent } from 'vue'",
    'export interface IconProps { size?: string | number; color?: string }',
    'type IconComponent = DefineComponent<IconProps>',
  ];
  for (const name of exportNames) {
    dts.push(`export declare const ${name}: IconComponent`);
  }
  dts.push('export declare const icons: Record<string, IconComponent>');
  dts.push('declare const _default: { install(app: App): void }');
  dts.push('export default _default');
  add('dist/index.d.ts', dts.join('\n') + '\n');

  const packageJson = {
    name: pkgName,
    version: input.version,
    description: `${(input.info?.name as string) || input.prefix} Vue 3 icon components`,
    type: 'module',
    main: 'dist/index.mjs',
    module: 'dist/index.mjs',
    types: 'dist/index.d.ts',
    exports: {
      '.': { types: './dist/index.d.ts', import: './dist/index.mjs' },
      './src/*': './src/*',
    },
    files: ['dist', 'src', 'README.md', 'licenses.json'],
    sideEffects: false,
    peerDependencies: { vue: '^3.0.0' },
    keywords: ['icons', 'vue', 'svg', input.prefix],
    license: 'SEE LICENSE IN licenses.json',
  };
  add('package.json', JSON.stringify(packageJson, null, 2) + '\n');
  add('README.md', readme(input, pkgName, exportNames));
  add('licenses.json', JSON.stringify(licenseSummary, null, 2) + '\n');

  const zipBuf = await zip.generateAsync({
    type: 'nodebuffer',
    compression: 'DEFLATE',
    compressionOptions: { level: 9 },
  });
  // Determinism: hash the generated file contents, excluding licenses.json
  // (which carries a generated_at timestamp) and the zip container metadata.
  const canonical = [...entries.keys()]
    .filter((p) => p !== 'licenses.json')
    .sort()
    .map((p) => `${p}\u0000${entries.get(p)}`)
    .join('\u0001');
  const contentHash = sha256Hex(canonical);
  return { zip: zipBuf, componentCount: components.length, exportNames, contentHash };
}