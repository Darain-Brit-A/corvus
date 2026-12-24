package main

import (
	"strings"
	"testing"
)

// CORVUS_REDIS_PORT: a whole number from 1 to 65535, empty for 6379; anything else stops startup.
func TestRedisPortSetting(t *testing.T) {
	for _, c := range []struct {
		raw  string
		port int
		ok   bool
	}{
		{"", 6379, true},
		{"6380", 6380, true},
		{" 6380 ", 6380, true},
		{"1", 1, true},
		{"65535", 65535, true},
		{"abc", 0, false},
		{"0", 0, false},
		{"65536", 0, false},
		{"6379/tcp", 0, false},
		{"-1", 0, false},
	} {
		port, err := redisPortSetting(c.raw)
		if (err == nil) != c.ok || port != c.port {
			t.Errorf("%q: %d %v, want %d ok=%v", c.raw, port, err, c.port, c.ok)
		}
	}
}

// The error is the only line the operator gets, so it names the setting and the value.
func TestRedisPortSettingError(t *testing.T) {
	_, err := redisPortSetting("6379/tcp")
	if err == nil || !strings.Contains(err.Error(), `CORVUS_REDIS_PORT "6379/tcp"`) {
		t.Errorf("error %v does not name the setting and the value", err)
	}
}
