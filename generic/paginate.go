package generic

// Paginate 泛型分页工具：适用于所有平台的分页请求
// list: 原始数据列表
// pageNum: 页码（从1开始）
// pageSize: 每页大小
// 返回分页后的数据和总条数
func Paginate[T any](list []T, pageNum, pageSize int64) ([]T, int64) {
	total := int64(len(list))

	// 计算起始索引
	start := (pageNum - 1) * pageSize
	if start >= total {
		return []T{}, total
	}

	// 计算结束索引
	end := start + pageSize
	if end > total {
		end = total
	}

	return list[start:end], total
}
