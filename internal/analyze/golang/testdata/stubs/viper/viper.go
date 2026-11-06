// Package viper is a stub of spf13/viper for tests.
package viper

func GetString(key string) string      { return "" }
func GetInt(key string) int            { return 0 }
func SetDefault(key string, value any) {}
func Unmarshal(rawVal any) error       { return nil }
