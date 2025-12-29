package config

import (
	"os"
)

func EnvVar(envVar, defaultVal string) string {
	val, ok := os.LookupEnv(envVar)
	if !ok {
		return defaultVal
	}

	return val
}
