# 03 后端 API 设计

## 1. 约定

-   Base URL：`/api/v1`
-   数据格式：JSON；文件上传使用 `multipart/form-data`。
-   时间：ISO 8601 UTC。
-   分页：`page` 从 1 开始，默认 `page_size=50`，最大 200。
-   所有接口必须执行身份认证和资源级权限检查。
-   错误结构统一：

``` json
{
  "code": "ICON_NAME_CONFLICT",
  "message": "图标名称已存在",
  "details": {
    "name": "home"
  },
  "request_id": "..."
}
```

成功响应建议：

``` json
{
  "data": {},
  "meta": {
    "request_id": "..."
  }
}
```

## 2. 图标库

  Method   Path                      说明
  -------- ------------------------- ----------------
  GET      `/libraries`              分页查询图标库
  POST     `/libraries`              创建图标库
  GET      `/libraries/{id}`         图标库详情
  PUT      `/libraries/{id}`         修改图标库
  DELETE   `/libraries/{id}`         删除图标库
  GET      `/libraries/{id}/stats`   统计信息

创建示例：

``` json
{
  "name": "Gokuai Icons",
  "prefix": "gokuai",
  "description": "企业通用图标",
  "library_type": 3
}
```

## 3. 图标

  Method   Path                      说明
  -------- ------------------------- ----------------------
  GET      `/icons`                  搜索和分页
  POST     `/icons`                  创建图标
  GET      `/icons/{id}`             图标详情
  PUT      `/icons/{id}`             更新元数据或内容
  DELETE   `/icons/{id}`             删除图标
  GET      `/icons/{id}/svg`         获取安全处理后的 SVG
  POST     `/icons/upload`           单个 SVG 上传
  POST     `/icons/batch-upload`     多文件上传
  POST     `/icons/batch-delete`     批量删除
  POST     `/icons/batch-move`       批量调整分类
  POST     `/icons/{id}/duplicate`   复制图标

列表查询参数：
`library_id`、`keyword`、`category_id`、`tag_id`、`source_type`、`favorite`、`page`、`page_size`、`sort`。

上传接口必须限制文件大小、文件数量、请求超时和解压后总大小。服务端不能仅相信扩展名和浏览器
MIME。

## 4. 分类与标签

  Method   Path                 说明
  -------- -------------------- ------------
  GET      `/categories`        获取分类树
  POST     `/categories`        创建分类
  PUT      `/categories/{id}`   修改分类
  DELETE   `/categories/{id}`   删除分类
  PUT      `/categories/sort`   批量排序
  GET      `/tags`              标签列表
  POST     `/tags`              创建标签
  PUT      `/tags/{id}`         修改标签
  DELETE   `/tags/{id}`         删除标签

## 5. 收藏与最近使用

  Method   Path                     说明
  -------- ------------------------ --------------------
  GET      `/favorites`             当前用户收藏
  POST     `/favorites`             收藏图标
  DELETE   `/favorites/{icon_id}`   取消收藏
  GET      `/recent-icons`          最近查看或复制记录

最近使用可在第一期简化为异步埋点，不应阻塞复制或预览操作。

## 6. 公共图标源

  Method   Path                                    说明
  -------- --------------------------------------- --------------------
  GET      `/sources/collections`                  公共图标集目录
  GET      `/sources/collections/{prefix}`         图标集信息
  GET      `/sources/collections/{prefix}/icons`   图标名称分页
  GET      `/sources/icons/{prefix}/{name}`        图标详情
  POST     `/sources/import`                       导入单个或多个图标
  POST     `/sources/sync`                         创建同步任务
  GET      `/sources/tasks/{task_id}`              同步任务状态

导入请求：

``` json
{
  "source_prefix": "lucide",
  "names": ["home", "user", "settings"],
  "target_library_id": 1,
  "name_strategy": "keep",
  "category_ids": [10]
}
```

`name_strategy` 可选
`keep`、`prefix`、`custom_map`。导入前必须检测目标库重名。

## 7. 导入与处理任务

  Method   Path                        说明
  -------- --------------------------- ---------------------------
  POST     `/imports/svg`              创建 SVG 导入任务
  POST     `/imports/iconify-json`     创建 IconifyJSON 导入任务
  GET      `/tasks/{task_id}`          查询任务
  POST     `/tasks/{task_id}/cancel`   取消可取消任务

任务状态：`queued`、`running`、`succeeded`、`failed`、`cancelled`。任务结果应包含成功数量、失败文件和逐项错误。

## 8. 导出

  Method   Path                       说明
  -------- -------------------------- ---------------------
  POST     `/exports`                 创建导出任务
  POST     `/exports/preview`         预览导出统计和校验
  POST     `/exports/validate`        校验导入或导出 JSON
  GET      `/exports`                 导出历史
  GET      `/exports/{id}`            导出详情
  GET      `/exports/{id}/download`   下载文件
  GET      `/exports/{id}/diff`       与历史版本比较

导出请求：

``` json
{
  "library_id": 1,
  "prefix": "gokuai",
  "export_type": 1,
  "icon_ids": [],
  "category_ids": [],
  "include_info": true,
  "include_categories": true,
  "version": "1.0.0",
  "format": "json"
}
```

`export_type`：1 全部、2 指定分类、3
指定图标。服务端应根据类型验证必需字段，不能仅依赖前端校验。

## 9. Node Engine 内部接口

内部服务不对公网开放。建议使用内网 HTTP + 服务间鉴权，或 worker
从任务表领取任务。

建议内部任务类型： - `sanitize_svg` - `import_iconify_json` -
`build_iconify_json` - `validate_iconify_json` - `sync_collection`

请求需包含 `task_id`、输入文件路径或受控对象存储
key、处理选项。不要接受任意本地路径，防止路径穿越。

## 10. 幂等与并发

-   创建导入任务支持 `Idempotency-Key`。
-   同一图标库同一名称由唯一索引兜底。
-   批量导入采用逐项结果，避免单个失败导致整批不可追踪。
-   导出时创建快照或记录数据版本，避免导出过程中数据变化。
-   下载 URL 应短时有效，或通过鉴权接口流式下载。
