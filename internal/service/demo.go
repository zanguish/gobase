package service

import (
	"gobase/internal/dto/request"

	"gobase/internal/conn"
	"gobase/internal/entity"
)

type DemoSvc struct{}

func NewDemoSvc() *DemoSvc {
	return &DemoSvc{}
}

func (d *DemoSvc) List(req request.DemoListReq) (list []entity.Demo, total int64, err error) {
	list = make([]entity.Demo, 0)
	db := conn.GetDB()
	query := db.Model(&entity.Demo{})
	if req.Name != "" {
		query = query.Where("name LIKE ?", "%"+req.Name+"%")
	}

	if err = query.Count(&total).Error; err != nil {
		return
	}
	if err = query.Limit(req.GetPageSize()).Offset(req.GetOffset()).Find(&list).Error; err != nil {
		return
	}
	return
}
