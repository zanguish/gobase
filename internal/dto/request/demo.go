package request

type DemoListReq struct {
	Name string `form:"name" json:"name"`
	Pagination
}
