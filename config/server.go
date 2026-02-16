package config

import "time"

type Server struct {
	RunMode      string
	HttpPort     int
	HttpsPort    int
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	EnableHttps  bool
	CertFile     string
	KeyFile      string
}

var ServerConfig = &Server{}
