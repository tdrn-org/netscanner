/*
 * Copyright (c) 2025-2027 Holger de Carne
 * SPDX-License-Identifier: Apache-2.0
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package netscanner

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/tdrn-org/go-tlsconf/tlsserver"
	"github.com/tdrn-org/netscanner/sensor"
	"github.com/tdrn-org/netscanner/sensor/syslog"
)

type SyslogSensorConfig struct {
	Name            string        `toml:"name"`
	Network         SyslogNetwork `toml:"network"`
	Address         string        `toml:"address"`
	LogMatcherIndex string        `toml:"log_matcher_index"`
}

func (c *SyslogSensorConfig) String() string {
	return fmt.Sprintf(sensorStringFormatURL, syslog.Name, c.Name, c.Network, c.Address)
}

func (s *Server) addSyslogSensor(ctx context.Context, config *SyslogSensorConfig) (*sensor.Sensor, error) {
	s.logger.Info("adding sensor", slog.Any("sensor", config))
	index, err := s.resolveLogMatcherIndex(ctx, config.LogMatcherIndex)
	if err != nil {
		return nil, err
	}
	var source syslog.Sensor
	switch config.Network {
	case "tcp", "tcp4", "tcp6":
		source, err = syslog.ListenTCP(index, string(config.Network), config.Address)
	case "tcp+tls", "tcp4+tls", "tcp6+tls":
		source, err = syslog.ListenTLS(index, strings.TrimSuffix(string(config.Network), "+tls"), config.Address, tlsserver.GetConfig())
	case "udp", "udp4", "udp6":
		source, err = syslog.ListenUDP(index, string(config.Network), config.Address)
	default:
		err = fmt.Errorf("unrecognized syslog network '%s'", config.Network)
	}
	if err != nil {
		return nil, err
	}
	sensor := sensor.New(config.Name, source)
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.sensors[sensor.Name()] = sensor
	return sensor, nil
}
