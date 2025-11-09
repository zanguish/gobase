package resp

var (
	OK           = Resp{Code: 200, Msg: "OK"}
	FAIL         = Resp{Code: 10001, Msg: "操作失败"}
	InvalidParam = Resp{Code: 10002, Msg: "参数错误"}
	Unauthorized = Resp{Code: 10003, Msg: "认证失败"}
	ForBidden    = Resp{Code: 10004, Msg: "没有权限"}
	NotFound     = Resp{Code: 10005, Msg: "未找到资源"}
)
