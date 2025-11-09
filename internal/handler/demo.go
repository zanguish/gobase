package handler

import (
	"gobase/internal/dto/request"
	"gobase/internal/dto/response"
	"gobase/internal/service"
	"gobase/pkg/resp"

	"github.com/gin-gonic/gin"
)

type DemoHandler struct {
	demoSvc *service.DemoSvc
}

func NewDemoHandler() *DemoHandler {
	return &DemoHandler{
		demoSvc: service.NewDemoSvc(),
	}
}

func (h *DemoHandler) List(c *gin.Context) {
	var req request.DemoListReq
	if err := c.ShouldBind(&req); err != nil {
		resp.Json(c, resp.InvalidParam.WithErr(err))
		return
	}
	list, total, err := h.demoSvc.List(req)
	if err != nil {
		resp.Json(c, resp.FAIL.WithErr(err))
		return
	}
	resp.Json(c, resp.OK.WithData(response.NewPageResult(list, total)))
}
