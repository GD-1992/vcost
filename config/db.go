package config

type DataBase struct {
	Type         string
	User         string
	Password     string
	Host         string
	Port         string
	DbName       string
	Config       string
	MaxIdleConns int
	MaxOpenConns int
	LogMode      string
	LogZap       bool
}

var DataBaseConfig = &DataBase{}

func (m *DataBase) Dsn() string {
	return m.User + ":" + m.Password + "@tcp(" + m.Host + ":" + m.Port + ")/" + m.DbName + "?" + m.Config
}
