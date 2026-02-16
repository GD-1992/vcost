package config

import (
	"log"

	"vcost/global"

	"gopkg.in/ini.v1"
)

func init() {
	config := initConfig()
	MapToStruct("zap", config, ZapConfig)
	MapToStruct("database", config, DataBaseConfig)
	MapToStruct("server", config, ServerConfig)

	global.ZapLog = InitZap()
	global.GormDb = InitGorm()
}

func initConfig() *ini.File {
	cfg, err := ini.Load("config.ini")
	if err != nil {
		log.Fatalf("Fail to parse 'config.ini': %v", err)
	}
	return cfg
}

func MapToStruct(name string, cfg *ini.File, v interface{}) {
	err := cfg.Section(name).MapTo(v)
	if err != nil {
		log.Fatalf("Cfg.MapTo err: %v", err)
	}
}
