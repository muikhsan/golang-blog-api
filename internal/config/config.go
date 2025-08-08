package config

import "github.com/zeromicro/go-zero/rest"

type Config struct {
	rest.RestConf
	Mongo MongoConfig
}

type MongoConfig struct {
	Url        string
	DB         string
	Collection string
}
