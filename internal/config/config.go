package config

import (
	"flag"
	"fmt"
)

type ServerConfig struct {
	Port               string
	MaxConnections     int
	MessageHistorySize int
	MonitorPort        string
}

func ParseCommandLineArgs() ServerConfig {
	port := flag.String("port", "8080", "server port")
	monitorPort := flag.String("monitor-port", "8081", "port of monitoring server")
	maxConnections := flag.Int("max-connections", 0, "maximum number of concurrent connections")
	MessageHistorySize := flag.Int("message-history-size", 50, "message history size")
	flag.Parse()
	if *maxConnections < 0 {
		*maxConnections = 0
	}
	if *MessageHistorySize < 1 {
		*MessageHistorySize = 50
	}
	return ServerConfig{
		Port:               *port,
		MaxConnections:     *maxConnections,
		MessageHistorySize: *MessageHistorySize,
		MonitorPort:        *monitorPort,
	}
}

func PrintStartupBanner(config ServerConfig) {
	fmt.Println("╔══════════════════════════════════════╗\n║         TCP Chat Server              ║\n╚══════════════════════════════════════╝")
	fmt.Println(fmt.Sprintf("Port:\t%s", config.Port))
	fmt.Println(fmt.Sprintf("Max Connections:\t%d", config.MaxConnections))
	fmt.Printf("Connect using: telnet localhost %s\n", config.Port)
}
