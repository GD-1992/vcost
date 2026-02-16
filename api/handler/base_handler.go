package handler

import (
	"vcost/utils"

	"gorm.io/gorm"
)

// BaseHandler 基础Handler
type BaseHandler struct {
	db       *gorm.DB
	dbHelper *utils.DBHelper
}

// NewBaseHandler 创建基础Handler
func NewBaseHandler(db *gorm.DB) *BaseHandler {
	return &BaseHandler{
		db:       db,
		dbHelper: utils.NewDBHelper(db),
	}
}
