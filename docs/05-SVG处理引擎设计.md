# 05 SVG 处理引擎设计

## 1. 目标与边界

Node.js Engine 使用 `@iconify/tools` 处理 SVG 和 IconifyJSON。Go
后端不自行实现 SVG XML 解析、颜色解析或 IconifyJSON 序列化。

Iconify Tools 具备 SVG
导入、清理、优化、颜色处理、校验和导出能力。其设计会移除脚本、事件监听器、远程资源、栅格图像、文本及未允许的元素和属性。具体行为以锁定版本的官方文档和测试为准。

## 2. 模块结构

``` text
icon-engine/
  src/
    worker.ts
    jobs/
      sanitize-svg.ts
      import-iconify-json.ts
      export-iconify-json.ts
      validate-iconify-json.ts
    security/
      limits.ts
      path-guard.ts
    storage/
      adapter.ts
    domain/
      icon-record.ts
  package.json
```

## 3. SVG 导入流程

``` mermaid
flowchart TD
 A[接收文件] --> B[大小和数量限制]
 B --> C[解析 XML / SVG]
 C --> D[安全策略检查]
 D --> E[cleanupSVG]
 E --> F[颜色策略]
 F --> G[runSVGO]
 G --> H[生成标准化 Iconify 图标]
 H --> I[预览与确认]
 I --> J[保存原始和处理文件]
```

### 3.1 文件限制

初始建议： - 单个 SVG 最大 1 MiB，可配置。 - ZIP 解压后总量最大 50
MiB，可配置。 - ZIP 文件数量最大 2,000。 - 限制 XML
深度、元素数量和处理时间。 - 任务运行在受限容器或低权限账号下。

这些是产品初始阈值，应根据实际图标复杂度和部署资源调整。

### 3.2 安全策略

必须拒绝或移除： - `<script>`。 - `onload`、`onclick` 等事件属性。 -
外部 `href`、远程图片、远程字体和 CSS URL。 - `<foreignObject>`
等不需要的 HTML 嵌入内容。 - 未允许的 XML 命名空间和未知元素。 -
超大或异常复杂的 Path 数据。 - 可能触发解析器实体扩展的 XML 声明。

不得仅通过正则表达式清洗
SVG。应使用成熟解析和清理库，并对处理结果再次验证。

### 3.3 颜色策略

提供： - `currentColor`：适合单色 UI 图标。 -
`original`：保留多色和原始调色板。

不能把所有图标都强制转换成
`currentColor`。多色图标必须保留颜色或明确提示用户选择转换。

### 3.4 原始文件与处理文件

至少保存： - 原始上传文件。 - 清理优化后的 SVG。 - 处理器版本。 -
处理参数。 - 输入和输出 Hash。 - 处理结果和警告。

重新处理时不得覆盖原始文件。

## 4. IconifyJSON 导入

流程： 1. 限制 JSON 文件大小。 2. 解析 JSON。 3. 使用
`validateIconSet()` 等官方工具校验。 4. 检查
prefix、图标名称、aliases、宽高和内容。 5. 映射到平台内部记录。 6.
保存来源元数据。 7. 处理重复名称策略。

导入未知 JSON 时，不能因为它是 IconifyJSON 就跳过安全检查。

## 5. IconSet 使用原则

推荐： - 从已有 JSON 创建 `IconSet`。 - 对图标使用
`list()`、`forEach()`、`toSVG()`、`fromSVG()`、`setIcon()` 等能力。 -
导出时使用 `iconSet.export()`。 - 使用 `validateIconSet()`
校验外部数据。

不要直接修改内部 entries 后假设数据一定有效；完成修改后应进行校验。

## 6. 处理接口示例

以下为伪代码，具体导入路径和异步方法以项目锁定的 `@iconify/tools`
版本为准：

``` ts
import {
  importDirectory,
  cleanupSVG,
  runSVGO,
  parseColors,
  isEmptyColor,
} from '@iconify/tools';

const iconSet = await importDirectory(inputDir, { prefix: 'custom' });

await iconSet.forEach(async (name, type) => {
  if (type !== 'icon') return;

  const svg = iconSet.toSVG(name);
  if (!svg) {
    iconSet.remove(name);
    return;
  }

  cleanupSVG(svg);

  // 仅在用户选择单色模式时应用颜色转换。
  parseColors(svg, {
    defaultColor: 'currentColor',
    callback: (attr, colorStr, color) =>
      !color || isEmptyColor(color) ? colorStr : 'currentColor',
  });

  runSVGO(svg);
  iconSet.fromSVG(name, svg);
});

const json = iconSet.export();
```

生产代码必须根据 `colorMode`
条件执行颜色转换，并对每个图标捕获错误，形成逐项处理报告。

## 7. 任务与资源控制

-   Engine 不接受任意文件系统绝对路径。
-   输入输出使用受控存储 key。
-   限制并发数，避免批量 SVG 任务耗尽内存。
-   每个任务设置超时和最大输出大小。
-   worker 崩溃后任务可重新领取。
-   重试必须幂等。
-   临时目录在成功或失败后清理。

## 8. 监控指标

记录任务耗时、成功数、失败数、输入字节数、输出字节数、超时数、清理警告数、队列长度和
Engine 版本。日志不要输出完整 SVG 内容。
