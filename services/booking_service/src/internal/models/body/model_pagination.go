package body

type Pagination struct {
	// Текущая страница (начиная с 1)
	Page int32 `json:"page"`
	// Размер страницы
	PageSize int32 `json:"pageSize"`
	// Общее количество записей
	Total int32 `json:"total"`
}
