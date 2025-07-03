package mhz19b

import (
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/tarm/serial"
)

type Sensor struct {
	port *serial.Port
	sync.Mutex
}

func New(device string) (*Sensor, error) {
	config := &serial.Config{
		Name:        device,
		Baud:        9600,
		ReadTimeout: time.Second,
		Size:        8,
		Parity:      serial.ParityNone,
		StopBits:    serial.Stop1,
	}

	port, err := serial.OpenPort(config)
	if err != nil {
		return nil, errors.Join(err, errors.New("serial.OpenPort"))
	}

	return &Sensor{
		port,
		sync.Mutex{},
	}, nil
}

func (s *Sensor) ReadCO2() (uint16, error) {
	s.Mutex.Lock()
	defer s.Mutex.Unlock()
	_, err := s.port.Write([]byte{0xFF, 0x01, 0x86, 0x00, 0x00, 0x00, 0x00, 0x00, 0x79})
	if err != nil {
		return 0, err
	}

	buf := make([]byte, 9)
	_, err = s.port.Read(buf)
	if err != nil {
		return 0, err
	}

	crc := checksum(buf)
	if buf[8] != crc {
		return 0, errors.New("CRC error")
	}

	return uint16(buf[2])*256 + uint16(buf[3]), nil
}

// ZERO POINT is 400PPM, PLS MAKE SURE THE SENSOR HAD BEEN WORKED UNDER 400PPM FOR OVER 20MINUTES
func (s *Sensor) ZeroPointCalibration() error {
	s.Mutex.Lock()
	defer s.Mutex.Unlock()
	_, err := s.port.Write([]byte{0xFF, 0x01, 0x86, 0x00, 0x00, 0x00, 0x00, 0x00, 0x78})
	return err
}

// Please make sure the sensor worked under a certain level co2 for over 20 minutes.
// Suggest using 2000ppm as span, at least 1000ppm
func (s *Sensor) SpanPointCalibration(span uint16) error {
	spanLow := span % 256
	spanHigh := span / 256
	command := []byte{0xFF, 0x01, 0x88, byte(spanHigh), byte(spanLow), 0x00, 0x00, 0x00, 0x00}
	command[len(command)-1] = checksum(command)
	s.Mutex.Lock()
	defer s.Mutex.Unlock()
	_, err := s.port.Write(command)
	return err
}

// All Winsen sensor with ABC logic on before delivery if no special request.
// This function is usually suitable for indoor air quality monitor such as offices, schools and homes, not suitable for
// greenhouse, farm and refrigeratory where this function should be off. Please do zero calibration timely, such as
// manual or commend calibration
func (s *Sensor) ABCLogic(enabled bool) error {
	var enabledValue byte
	if enabled {
		enabledValue = 0xa0
	} else {
		enabledValue = 0x00
	}
	command := []byte{0xFF, 0x01, 0x89, enabledValue, 0x00, 0x00, 0x00, 0x00, 0x00}
	command[len(command)-1] = checksum(command)
	s.Mutex.Lock()
	defer s.Mutex.Unlock()
	_, err := s.port.Write(command)
	return err
}

// Note: Detection range is 2000 or 5000ppm
func (s *Sensor) DetectionRange(value uint16) error {
	rangeLow := value % 256
	rangeHigh := value / 256
	command := []byte{0xFF, 0x01, 0x99, byte(rangeHigh), byte(rangeLow), 0x00, 0x00, 0x00, 0x00}
	command[len(command)-1] = checksum(command)
	s.Mutex.Lock()
	defer s.Mutex.Unlock()
	_, err := s.port.Write(command)
	return err
}

func (s *Sensor) Start(channel chan uint16, interval time.Duration) {
	ticker := time.NewTicker(interval)

	for {
		<-ticker.C
		co2Level, err := s.ReadCO2()
		if err != nil {
			slog.Error("error reading co2 value", err)
			continue
		}
		channel <- co2Level
	}
}

func checksum(packet []byte) byte {
	var checksum byte = 0
	for i := 1; i < 8; i++ {
		checksum += packet[i]
	}
	checksum = 255 - checksum
	checksum += 1
	return checksum
}
