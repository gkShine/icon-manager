# 07 IconifyJSON 导出设计

## 1. 目标

将平台中选定的图标生成标准 IconifyJSON，供
`@iconify/vue`、`@iconify/react`、其他 Iconify 组件或自建 Iconify API
使用。

## 2. 导出模式

-   全库导出：导出目标企业图标库所有有效图标。
-   分类导出：导出一个或多个分类中的图标。
-   指定导出：导出用户勾选的图标。
-   后续扩展：导出 npm JSON package。

分类导出可以使用用户指定的 prefix，也可以使用单独
prefix。默认推荐沿用企业图标库 prefix，以避免引用名混乱。

## 3. 请求参数

``` json
{
  "library_id": 1,
  "prefix": "gokuai",
  "export_type": 1,
  "icon_ids": [],
  "category_ids": [],
  "include_info": true,
  "include_categories": true,
  "include_aliases": true,
  "version": "1.0.0",
  "format": "json"
}
```

字段说明： - `export_type`：1 全部、2 分类、3 指定图标。 -
`icon_ids`：指定导出时必填。 - `category_ids`：分类导出时必填。 -
`include_info`：是否输出图标集 info。 - `include_categories`：是否输出
Iconify categories 元数据。 - `include_aliases`：是否输出 aliases。 -
`version`：导出版本。

## 4. 构建规则

1.  创建导出快照，记录选中图标 ID、内容 Hash 和元数据版本。
2.  校验 prefix 和图标名称。
3.  校验每个图标 body、width、height。
4.  检查别名引用目标存在且无循环。
5.  生成许可证清单和警告。
6.  使用 `IconSet` 构建 Iconify 数据。
7.  写入 info、categories 和 aliases。
8.  调用 `iconSet.export()`。
9.  使用 `JSON.stringify()` 输出文件。
10. 使用 Iconify Utils 校验最终结果。
11. 计算 SHA-256，保存导出记录。

## 5. IconSet 代码示意

``` ts
import { IconSet, blankIconSet } from '@iconify/tools';
import { validateIconSet } from '@iconify/utils';

const iconSet = blankIconSet('gokuai');

// 逐个写入图标；body 必须是经过清理和验证的 SVG 内容。
iconSet.setIcon('home', {
  body: '<path d="..." />',
  width: 24,
  height: 24,
});

const output = iconSet.export();
const validated = validateIconSet(output);
const json = JSON.stringify(validated, null, 2);
```

实际实现应确认锁定版本的 `IconSet`
API、类型定义和校验函数返回行为；如校验函数返回清理后的对象，应使用其返回值。

## 6. 版本策略

-   采用 SemVer 或企业自定义版本号。
-   内容变更至少递增 patch。
-   图标名称、prefix 或兼容性变化应考虑 minor/major 规则。
-   每次导出保存不可变快照。
-   同版本但内容 Hash 不同应拒绝或提示版本冲突。

## 7. 差异比较

至少比较： - 新增图标。 - 删除图标。 - body 变化。 - width/height
变化。 - alias 变化。 - categories 变化。 - info / license 变化。

差异结果应可下载为 JSON 或 Markdown 报告。

## 8. 导出文件结构

简单 JSON：

``` text
exports/
  gokuai/
    1.0.0/
      gokuai.json
      licenses.json
      manifest.json
```

可选 npm 包：

``` text
@company/iconify-json-gokuai/
  package.json
  icons.json
  README.md
  LICENSES/
```

## 9. 前端使用

``` ts
import { addCollection } from '@iconify/vue';
import gokuai from './gokuai.json';

addCollection(gokuai);
```

``` vue
<template>
  <Icon icon="gokuai:home" />
</template>
```

注意：应用需要安装 `@iconify/vue`。自定义 JSON 不需要依赖公共
`@iconify/json` 包。

## 10. 导出验收

-   输出 JSON 可被 `validateIconSet()` 接受。
-   prefix 与图标名称符合规则。
-   每个导出图标可解析并渲染。
-   aliases 不存在悬空引用。
-   导出数量与选择范围一致。
-   同一快照重复导出内容 Hash 一致。
-   许可证清单与图标来源记录一致。
