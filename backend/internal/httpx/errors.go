package httpx

import "net/http"

// AppError is a structured API error mapped to the unified error envelope.
type AppError struct {
	HTTPStatus int
	Code       string
	Message    string
	Details    map[string]any
}

func (e *AppError) Error() string { return e.Code + ": " + e.Message }

func (e *AppError) WithDetails(d map[string]any) *AppError {
	e.Details = d
	return e
}

func newErr(status int, code, message string) *AppError {
	return &AppError{HTTPStatus: status, Code: code, Message: message}
}

// Error catalog.
func ErrBadRequest(msg string) *AppError  { return newErr(http.StatusBadRequest, "BAD_REQUEST", msg) }
func ErrValidation(msg string) *AppError  { return newErr(http.StatusBadRequest, "VALIDATION_ERROR", msg) }
func ErrUnauthorized(msg string) *AppError {
	return newErr(http.StatusUnauthorized, "UNAUTHORIZED", msg)
}
func ErrForbidden(msg string) *AppError { return newErr(http.StatusForbidden, "FORBIDDEN", msg) }
func ErrNotFound(msg string) *AppError  { return newErr(http.StatusNotFound, "NOT_FOUND", msg) }
func ErrInternal(msg string) *AppError {
	return newErr(http.StatusInternalServerError, "INTERNAL_ERROR", msg)
}
func ErrNotImplemented(msg string) *AppError {
	return newErr(http.StatusNotImplemented, "NOT_IMPLEMENTED", msg)
}

func ErrPrefixInvalid() *AppError {
	return newErr(http.StatusBadRequest, "PREFIX_INVALID", "prefix 必须为 2-32 位小写字母、数字或连字符")
}
func ErrPrefixConflict(prefix string) *AppError {
	return newErr(http.StatusConflict, "PREFIX_CONFLICT", "prefix 已存在").WithDetails(map[string]any{"prefix": prefix})
}
func ErrNameInvalid() *AppError {
	return newErr(http.StatusBadRequest, "ICON_NAME_INVALID", "图标名称必须为小写 kebab-case")
}
func ErrNameConflict(name string) *AppError {
	return newErr(http.StatusConflict, "ICON_NAME_CONFLICT", "图标名称已存在").WithDetails(map[string]any{"name": name})
}
func ErrCategoryNotEmpty() *AppError {
	return newErr(http.StatusConflict, "CATEGORY_NOT_EMPTY", "分类下仍有图标或子分类，无法删除")
}
func ErrLibraryNotEmpty() *AppError {
	return newErr(http.StatusConflict, "LIBRARY_NOT_EMPTY", "图标库非空，无法删除")
}
func ErrCollectionNotCached(taskID uint64) *AppError {
	return newErr(http.StatusAccepted, "COLLECTION_NOT_CACHED", "图标集尚未缓存，已触发同步任务").WithDetails(map[string]any{"task_id": taskID})
}
func ErrExportVersionConflict(version string) *AppError {
	return newErr(http.StatusConflict, "EXPORT_VERSION_CONFLICT", "同版本但内容已变化，请递增版本号").WithDetails(map[string]any{"version": version})
}
func ErrUploadTooLarge() *AppError {
	return newErr(http.StatusRequestEntityTooLarge, "UPLOAD_TOO_LARGE", "文件超出大小限制")
}
func ErrInvalidSVG(reason string) *AppError {
	return newErr(http.StatusBadRequest, "INVALID_SVG", "无效的 SVG 文件").WithDetails(map[string]any{"reason": reason})
}