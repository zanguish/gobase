package response

type PageResult struct {
	List  interface{} `json:"list"`
	Total int64       `json:"total"`
}

func NewPageResult(list interface{}, total int64) *PageResult {
	return &PageResult{
		List:  list,
		Total: total,
	}
}
