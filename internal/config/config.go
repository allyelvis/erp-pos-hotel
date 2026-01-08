package config

import "os"

func Get(key, def string) string {
val := os.Getenv(key)
if val == "" {
return def
}
return val
}
