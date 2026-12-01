# Iconify 私有图标管理平台开发文档

> 项目代号：Icon Manager\
> 文档版本：1.0\
> 技术栈：Vue 3 + Element Plus、Go、MySQL、Node.js + `@iconify/tools`

## 文档目录

1.  [项目总体设计](01-项目总体设计.md)
2.  [数据库设计](02-数据库设计.md)
3.  [后端 API 设计](03-后端API设计.md)
4.  [前端页面设计](04-前端页面设计.md)
5.  [SVG 处理引擎设计](05-SVG处理引擎设计.md)
6.  [公共图标库同步设计](06-公共图标库同步设计.md)
7.  [IconifyJSON 导出设计](07-IconifyJSON导出设计.md)
8.  [许可证管理设计](08-许可证管理设计.md)
9.  [部署方案](09-部署方案.md)
10. [测试验收方案](10-测试验收方案.md)

## 项目目标

建设一个可私有化部署的图标资产管理平台，统一管理自定义 SVG
和公共图标集，支持搜索、分类、标签、收藏、来源追踪、许可证检查以及标准
IconifyJSON 导出。

## 核心业务闭环

公共图标搜索 / SVG 上传 → 预览和安全处理 → 导入企业图标库 →
分类与标签管理 → 选择导出范围 → 生成 IconifyJSON → Vue 项目通过
`@iconify/vue` 使用。

## 重要设计决策

-   图标库 `prefix` 与业务分类分离。分类调整不得改变已发布的图标名称。
-   公共图标采用按需导入，不默认复制全部上游图标。
-   原始 SVG 与处理后的 SVG 分开保存。
-   每个公共图标必须追踪到具体来源、版本和许可证。
-   Go 负责业务 API；Node.js 处理服务负责 Iconify Tools 操作。
-   JSON 导出以 Iconify Tools `IconSet` 为核心，不手工拼接最终数据结构。
-   上传的 SVG 一律视为不可信输入，必须经过安全检查和清理。

## 参考资料

-   Iconify Tools: https://iconify.design/docs/libraries/tools/
-   Iconify IconSet:
    https://iconify.design/docs/libraries/tools/icon-set/
-   Iconify JSON export:
    https://iconify.design/docs/libraries/tools/export/json.html
-   Iconify custom icon sets:
    https://iconify.design/docs/icons/custom.html
-   Iconify icon sets: https://github.com/iconify/icon-sets
