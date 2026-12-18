package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	_ "time/tzdata"
)

type Config struct {
	LogLevel                      string
	PollingInterval               time.Duration
	BatteryDetailsPollingInterval time.Duration
	ParameterPollingInterval      time.Duration
	Growatt                       Growatt
	Mqtt                          Mqtt
	HomeAssistant                 HomeAssistant
}

type Growatt struct {
	APIMode      string
	ServerUrlWeb string
	ServerUrlApp string
	Username     string
	Password     string
	Location     *time.Location
}

type Mqtt struct {
	BrokerURL   string
	Host        string
	Port        int
	ClientId    string
	Username    string
	Password    string
	TopicPrefix string
}

type HomeAssistant struct {
	TopicPrefix    string
	SwitchAsSelect bool
}

var _config Config
var _once sync.Once

// errors from reading <NAME>_FILE variables, reported by Validate()
var _fileErrors []error

func Get() Config {
	_once.Do(func() {
		_config = Config{
			LogLevel:                      getEnv("LOG_LEVEL", "info"),
			PollingInterval:               time.Duration(s2i(getEnv("POLLING_INTERVAL", "30"))) * time.Second,
			BatteryDetailsPollingInterval: time.Duration(s2i(getEnv("BATTERY_DETAILS_POLLING_INTERVAL", "180"))) * time.Second,
			ParameterPollingInterval:      time.Duration(s2i(getEnv("PARAMETER_POLLING_INTERVAL", "180"))) * time.Second,
			Growatt: Growatt{
				APIMode:      getEnv("GROWATT_API_MODE", "web"),
				ServerUrlWeb: getEnv("GROWATT_SERVER_URL_WEB", "https://openapi.growatt.com"),
				ServerUrlApp: getEnv("GROWATT_SERVER_URL_APP", "https://server-api.growatt.com"),
				Username:     getEnv("GROWATT_USERNAME", ""),
				Password:     getEnv("GROWATT_PASSWORD", ""),
				Location:     getLocation(getEnv("GROWATT_TZ", "")),
			},
			Mqtt: Mqtt{
				BrokerURL:   getEnv("MQTT_BROKER_URL", ""),
				Host:        getEnv("MQTT_HOST", ""),
				Port:        s2i(getEnv("MQTT_PORT", "1883")),
				ClientId:    getEnv("MQTT_CLIENT_ID", "nexa-mqtt"),
				Username:    getEnv("MQTT_USERNAME", ""),
				Password:    getEnv("MQTT_PASSWORD", ""),
				TopicPrefix: getEnv("MQTT_TOPIC_PREFIX", "nexa2mqtt"),
			},
			HomeAssistant: HomeAssistant{
				TopicPrefix:    getEnv("HOMEASSISTANT_TOPIC_PREFIX", "homeassistant"),
				SwitchAsSelect: s2bool(getEnv("HOMEASSISTANT_SWITCH_AS_SELECT", "false"), false),
			},
		}
	})
	return _config
}

func Validate() error {
	config := Get()
	if err := errors.Join(_fileErrors...); err != nil {
		return err
	}
	if len(config.Mqtt.Host) == 0 && len(config.Mqtt.BrokerURL) == 0 {
		return errors.New("MQTT_HOST or MQTT_BROKER_URL is required")
	}
	if len(config.Growatt.Username) == 0 {
		return errors.New("GROWATT_USERNAME is required")
	}
	if len(config.Growatt.Password) == 0 {
		return errors.New("GROWATT_PASSWORD is required")
	}
	if config.Growatt.Location == nil {
		return fmt.Errorf("GROWATT_TZ '%s' is invalid", getEnv("GROWATT_TZ", ""))
	}
	return nil
}

// getEnv returns the value of the environment variable key. If key is not set
// but key + "_FILE" is, the value is read from that file (e.g. a Docker secret
// under /run/secrets/), with trailing line breaks removed. The plain variable
// takes precedence. A _FILE that can't be read is reported by Validate().
func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	if path, ok := os.LookupEnv(key + "_FILE"); ok {
		b, err := os.ReadFile(path)
		if err != nil {
			_fileErrors = append(_fileErrors, fmt.Errorf("couldn't read %s_FILE: %w", key, err))
			return fallback
		}
		return strings.TrimRight(string(b), "\r\n")
	}
	return fallback
}

func s2i(s string) int {
	i, err := strconv.Atoi(s)
	if err != nil {
		return 0
	}
	return i
}

func s2bool(s string, fallback bool) bool {
	if b, err := strconv.ParseBool(s); err == nil {
		return b
	}
	return fallback
}

func getLocation(s string) *time.Location {
	if s == "" {
		return time.Local
	}

	location, err := time.LoadLocation(s)
	if err != nil {
		return nil
	}

	return location
}
