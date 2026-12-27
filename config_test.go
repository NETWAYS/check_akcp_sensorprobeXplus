package main

import (
	"strings"
	"testing"

	"github.com/NETWAYS/check_akcp_sensorprobeXplus/internal/akcp"
	"github.com/NETWAYS/check_akcp_sensorprobeXplus/internal/akcp/sensorProbePlus"
	"github.com/NETWAYS/go-check"
	"github.com/NETWAYS/go-check/result"
	"github.com/gosnmp/gosnmp"
)

func TestSensorStatus(t *testing.T) {

	testcases := map[string]struct {
		sensor   akcp.SensorDetails
		expected string
	}{
		"normal": {
			sensor: akcp.SensorDetails{
				Unit:   "C",
				Status: akcp.Normal,
			},
			expected: "states: ok=1\n\\_ [OK] : 0.0",
		},
		"HighWarning": {
			sensor: akcp.SensorDetails{
				Unit:   "Foo",
				Status: akcp.HighWarning,
			},
			expected: "[WARNING] : 0.0Foo",
		},
		"LowCritical": {
			sensor: akcp.SensorDetails{
				SensorType: sensorProbePlus.Motion,
				Unit:       "Bar",
				Value:      1,
				Warning: akcp.MayThreshold{
					Present: true,
					Val:     check.Threshold{Lower: 10},
				},
				Status: akcp.LowCritical,
			},
			expected: "[CRITICAL] : Bar",
		},
		"Error": {
			sensor: akcp.SensorDetails{
				Unit:   "Error",
				Status: akcp.SensorError,
			},
			expected: "[CRITICAL]  ERROR!",
		},
	}

	for name, tc := range testcases {
		t.Run(name, func(t *testing.T) {
			overall := &result.Overall{}

			err := mapSensorStatus(tc.sensor, overall)

			if err != nil {
				t.Error("Expected no error, got %w", err)
			}

			actual := overall.GetOutput()

			if !strings.Contains(actual, tc.expected) {
				t.Error("\nActual: ", actual, "\nExpected: ", tc.expected)
			}
		})
	}
}

func TestDeviceSummary(t *testing.T) {
	name := gosnmp.SnmpPDU{Value: []byte("probe")}
	location := gosnmp.SnmpPDU{Value: []byte("rack")}
	devType := gosnmp.SnmpPDU{Value: []byte("SPX+")}

	actual, err := deviceSummary(&gosnmp.SnmpPacket{Variables: []gosnmp.SnmpPDU{name, location, devType}})
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	expected := "Device probe at location rack (SPX+)"
	if actual != expected {
		t.Errorf("\nActual: %s\nExpected: %s", actual, expected)
	}

	for _, variables := range [][]gosnmp.SnmpPDU{nil, {name}, {name, location}} {
		_, err := deviceSummary(&gosnmp.SnmpPacket{Error: gosnmp.NoSuchName, Variables: variables})
		if err == nil {
			t.Fatalf("Expected an error for %d variables", len(variables))
		}

		if !strings.Contains(err.Error(), "NoSuchName") {
			t.Errorf("Expected the SNMP status in the error, got %v", err)
		}
	}
}
