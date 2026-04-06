package tools

import (
	"testing"
)

func TestGetInt(t *testing.T) {
	args := map[string]interface{}{
		"limit":  float64(25),
		"offset": float64(0),
	}

	if v := getInt(args, "limit", 50); v != 25 {
		t.Errorf("expected 25, got %d", v)
	}
	if v := getInt(args, "missing", 50); v != 50 {
		t.Errorf("expected default 50, got %d", v)
	}
	if v := getInt(args, "offset", 10); v != 0 {
		t.Errorf("expected 0, got %d", v)
	}
}

func TestGetInt64(t *testing.T) {
	args := map[string]interface{}{
		"chat_id": float64(123456789),
	}

	v, ok := getInt64(args, "chat_id")
	if !ok || v != 123456789 {
		t.Errorf("expected (123456789, true), got (%d, %v)", v, ok)
	}

	_, ok = getInt64(args, "missing")
	if ok {
		t.Error("expected ok=false for missing key")
	}
}

func TestGetString(t *testing.T) {
	args := map[string]interface{}{
		"query": "hello",
		"empty": "",
	}

	if v := getString(args, "query"); v != "hello" {
		t.Errorf("expected 'hello', got %q", v)
	}
	if v := getString(args, "empty"); v != "" {
		t.Errorf("expected empty string, got %q", v)
	}
	if v := getString(args, "missing"); v != "" {
		t.Errorf("expected empty for missing key, got %q", v)
	}
}

func TestGetBool(t *testing.T) {
	args := map[string]interface{}{
		"flag":  true,
		"off":   false,
	}

	if v := getBool(args, "flag"); !v {
		t.Error("expected true")
	}
	if v := getBool(args, "off"); v {
		t.Error("expected false")
	}
	if v := getBool(args, "missing"); v {
		t.Error("expected false for missing key")
	}
}

func TestGetInt_NilArgs(t *testing.T) {
	if v := getInt(nil, "key", 42); v != 42 {
		t.Errorf("expected default 42, got %d", v)
	}
}

func TestGetString_NilArgs(t *testing.T) {
	if v := getString(nil, "key"); v != "" {
		t.Errorf("expected empty string, got %q", v)
	}
}

func TestToMap_InvalidType(t *testing.T) {
	m := toMap("not a map")
	if len(m) != 0 {
		t.Errorf("expected empty map, got %v", m)
	}
}
