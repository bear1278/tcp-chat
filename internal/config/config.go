package config

import (
	"flag"
	"fmt"
)

type ServerConfig struct {
	Port               string
	MaxConnections     int
	LogLevel           string
	MessageHistorySize int
}

func ParseCommandLineArgs() ServerConfig {
	port := flag.String("port", "8080", "server port")
	maxConnections := flag.Int("max-connections", 0, "maximum number of concurrent connections")
	LogLevel := flag.String("log-level", "info", "log level")
	MessageHistorySize := flag.Int("message-history-size", 50, "message history size")
	flag.Parse()
	return ServerConfig{
		Port:               *port,
		MaxConnections:     *maxConnections,
		LogLevel:           *LogLevel,
		MessageHistorySize: *MessageHistorySize,
	}
}

func PrintStartupBanner(config ServerConfig) {
	fmt.Println("╔══════════════════════════════════════╗\n║         TCP Chat Server              ║\n╚══════════════════════════════════════╝")
	fmt.Println(fmt.Sprintf("Port:\t%s", config.Port))
	fmt.Println(fmt.Sprintf("Max Connections:\t%d", config.MaxConnections))
	fmt.Println(fmt.Sprintf("Log Level:\t%s", config.LogLevel))
	fmt.Println("Connect using: telnet localhost 9090")
}
