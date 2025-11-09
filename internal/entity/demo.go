package entity

import (
	"gobase/pkg/jsontime"
)

type Demo struct {
	ID        int               `gorm:"primaryKey" json:"id"`
	Name      string            `gorm:"type:varchar(100);not null" json:"name"`
	CreatedAt jsontime.JSONTime `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt jsontime.JSONTime `gorm:"autoUpdateTime" json:"updated_at"`
}

func (d *Demo) TableName() string {
	return "demo"
}
