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

package mtls_test

import (
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/tdrn-org/netscanner/internal/mtls"
)

func TestCertificateGeneration(t *testing.T) {
	caOptions := &mtls.CAOptions{
		CommonOptions: mtls.CommonOptions{
			ON:       t.Name(),
			CN:       "CA",
			Validity: time.Hour,
		},
	}
	caCredentials, err := caOptions.Generate()
	require.NoError(t, err)

	nodeOptions := &mtls.NodeOptions{
		CommonOptions: mtls.CommonOptions{
			ON:       t.Name(),
			CN:       "CA",
			Validity: time.Hour,
		},
		CA: caCredentials,
	}
	_, err = nodeOptions.Generate()
	require.NoError(t, err)
}

func TestInitNodeOptions(t *testing.T) {
	options := mtls.InitNodeOptions("", "", 0, (net.IP).IsPrivate)
	require.NotNil(t, options)
}
