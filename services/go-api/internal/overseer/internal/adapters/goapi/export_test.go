package goapi

import "reflect"

func WireType(name string) reflect.Type {
	return map[string]reflect.Type{
		"operatorHealth":     reflect.TypeOf(operatorHealthDTO{}),
		"liveMetrics":        reflect.TypeOf(liveMetricsDTO{}),
		"providerUsage":      reflect.TypeOf(providerUsageEnvelope{}),
		"evalStatus":         reflect.TypeOf(evalStatusDTO{}),
		"acquisitionStatus":  reflect.TypeOf(acquisitionStatusDTO{}),
		"discographyQuality": reflect.TypeOf(discographyQualityDTO{}),
		"clientSLI":          reflect.TypeOf(clientSLIDTO{}),
		"event":              reflect.TypeOf(eventDTO{}),
		"logRecord":          reflect.TypeOf(logRecordDTO{}),
	}[name]
}
