package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	port int
}

func (c *Config) Port() int {
	return c.port
}

func NewConfig() *Config {
	config := &Config{}

	err := godotenv.Load("../.env")
	if err != nil {
		log.Fatal("error parse to config: ", err)
	}
	p := os.Getenv("port")
	port, err := strconv.Atoi(p)
	if err != nil {
		log.Fatal("Error parse port", err)
	}
	config.port = port

	return config
}
