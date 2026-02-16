package main

import (
	"fmt"
	"net/http"
	"strconv"
	"syscall"
	"time"

	"vcost/config"
	"vcost/docs"
	"vcost/global"
	"vcost/router"

	"github.com/fvbock/endless"
	"go.uber.org/zap"
)

func main() {
	// 确保docs包被初始化，用于swagger文档
	_ = docs.SwaggerInfo
	initServer()
}

func initServer() {
	if config.ServerConfig.EnableHttps {
		// 启动HTTPS服务器
		endPoint := fmt.Sprintf(":%d", config.ServerConfig.HttpsPort)
		s := &http.Server{
			Addr:           endPoint,
			Handler:        router.InitRouter(),
			ReadTimeout:    20 * time.Second,
			WriteTimeout:   20 * time.Second,
			MaxHeaderBytes: 1 << 20,
		}
		fmt.Printf("HTTPS server starting on port %d...\n", config.ServerConfig.HttpsPort)
		err := s.ListenAndServeTLS(config.ServerConfig.CertFile, config.ServerConfig.KeyFile)
		if err != nil {
			fmt.Printf("HTTPS server error: %v\n", err)
		}
	} else {
		// 启动HTTP服务器
		endPoint := fmt.Sprintf(":%d", config.ServerConfig.HttpPort)
		s := &http.Server{
			Addr:           endPoint,
			Handler:        router.InitRouter(),
			ReadTimeout:    20 * time.Second,
			WriteTimeout:   20 * time.Second,
			MaxHeaderBytes: 1 << 20,
		}
		fmt.Printf("HTTP server starting on port %d...\n", config.ServerConfig.HttpPort)
		err := s.ListenAndServe()
		if err != nil {
			fmt.Printf("HTTP server error: %v\n", err)
		}
	}
}

func runServer() {
	endless.DefaultReadTimeOut = config.ServerConfig.ReadTimeout
	endless.DefaultWriteTimeOut = config.ServerConfig.WriteTimeout
	endless.DefaultMaxHeaderBytes = 1 << 20

	if config.ServerConfig.EnableHttps {
		endPoint := fmt.Sprintf(":%d", config.ServerConfig.HttpsPort)
		s := endless.NewServer(endPoint, router.InitRouter())

		s.BeforeBegin = func(add string) {
			global.ZapLog.Info("Actual pid : ", zap.String("pid", strconv.Itoa(syscall.Getpid())))
		}
		global.ZapLog.Info("HTTPS server starting on port %d...", zap.Int("port", config.ServerConfig.HttpsPort))
		err := s.ListenAndServeTLS(config.ServerConfig.CertFile, config.ServerConfig.KeyFile)
		global.ZapLog.Error("start error", zap.Error(err))
	} else {
		endPoint := fmt.Sprintf(":%d", config.ServerConfig.HttpPort)
		s := endless.NewServer(endPoint, router.InitRouter())

		s.BeforeBegin = func(add string) {
			global.ZapLog.Info("Actual pid : ", zap.String("pid", strconv.Itoa(syscall.Getpid())))
		}
		global.ZapLog.Info("HTTP server starting on port %d...", zap.Int("port", config.ServerConfig.HttpPort))
		err := s.ListenAndServe()
		global.ZapLog.Error("start error", zap.Error(err))
	}
}
