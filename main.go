package main

import (
	"fmt"
	"hash/fnv"
	"log/slog"
	"math/rand"
	"os"
	"time"

	"github.com/hsmade/esphome-go/pkg/server"
	"github.com/hsmade/esphome-go/pkg/server/conf"
	"github.com/mguentner/mhz19b-esphome/mhz19b"
	flag "github.com/spf13/pflag"
)

func main() {
	var (
		serialDevice  string
		password      string
		uniqueId      string
		listenAddress string
	)
	randomId := fmt.Sprintf("mhz19b-%d", rand.Uint32())
	env_password := os.Getenv("MHZ19B_ESPHOME_PASSWORD")

	flag.StringVar(&serialDevice, "serialDevice", "/dev/ttyUSB0", "where the MHZ-19b sensor is connected to")
	flag.StringVar(&password, "password", env_password, "HomeAssistant password")
	flag.StringVar(&uniqueId, "uniqueId", randomId, "uniqueId")
	flag.StringVar(&listenAddress, "listenAddress", "127.0.0.1", "where to listen on")
	flag.Parse()

	var programLevel = new(slog.LevelVar)
	h := slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: programLevel})
	slog.SetDefault(slog.New(h))
	programLevel.Set(slog.LevelDebug)

	// define a generic sensor https://www.home-assistant.io/integrations/sensor/
	// we need a key for our sensor
	key := fnv.New32()
	_, _ = key.Write([]byte("co2Sensor")) // name of sensor, should be camelcase
	genericKey := key.Sum32()
	SensorExampleUpdates := make(chan conf.SensorUpdate, 1)

	sensor := conf.Sensor{
		Definition: conf.GenericSensorDefinition{
			BaseSensorDefinition: conf.BaseSensorDefinition{
				ObjectId: "esphome_go_test_sensor",
				Key:      genericKey,
				Name:     "CO2 Sensor",
				UniqueId: fmt.Sprintf("%s.co2sensor", uniqueId),
			},
			DisabledByDefault: false,
			UnitOfMeasurement: "ppm",
			AccuracyDecimals:  2,
			DeviceClass:       "carbon_dioxide",
		},
	}

	S := server.Server{
		Address: listenAddress,
		Port:    6053,
		Config: conf.Config{
			DeviceInfo: conf.DeviceInfo{
				Name:         "CO2 Sensor",
				Model:        "MHZ-19b",
				Manufacturer: "sourcediver.org",
				UsesPassword: true,
			},
			Updates: SensorExampleUpdates,
			VerifyPasswordCallback: func(s string) bool {
				if password == "" {
					return true
				}
				return s == password
			},
			Sensors: []conf.Sensor{
				sensor,
			},
		},
	}

	go func() {
		err := S.Listen()
		if err != nil {
			slog.Error("main: server exited %v", err)
		}
	}()

	valueChan := make(chan uint16)
	mhz19bSensor, err := mhz19b.New(serialDevice)
	if err != nil {
		slog.Error("could not setup sensor", err)
		os.Exit(1)
	}
	go mhz19bSensor.Start(valueChan, 10*time.Second)
	for {
		value := <-valueChan
		slog.Info("main: sending update for CO2 sensor")
		SensorExampleUpdates <- conf.GenericSensorState{
			BaseSensorState: conf.BaseSensorState{
				Key:          genericKey,
				MissingState: false,
			},
			State: float32(value),
		}
	}
}
