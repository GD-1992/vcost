package global

import (
	"go.uber.org/zap"
	"gorm.io/gorm"
)

var (
	ZapLog *zap.Logger
	GormDb *gorm.DB
)
