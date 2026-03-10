package gojs

import (
	"testing"

	"github.com/dop251/goja"
)

// =============================================================================
// IsValid 测试
// =============================================================================

func TestIsValid(t *testing.T) {
	vm, err := GetVm()
	if err != nil {
		t.Fatalf("GetVm failed: %v", err)
	}

	tests := []struct {
		name     string
		value    goja.Value
		expected bool
	}{
		{"nil value", nil, false},
		{"undefined", goja.Undefined(), false},
		{"null", goja.Null(), false},
		{"valid number", vm.ToValue(42), true},
		{"valid string", vm.ToValue("hello"), true},
		{"valid boolean true", vm.ToValue(true), true},
		{"valid boolean false", vm.ToValue(false), true},
		{"valid object", vm.NewObject(), true},
		{"valid array", vm.NewArray(), true},
		{"zero number", vm.ToValue(0), true},
		{"empty string", vm.ToValue(""), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsValid(tt.value)
			if result != tt.expected {
				t.Errorf("IsValid(%v) = %v, expected %v", tt.value, result, tt.expected)
			}
		})
	}
}

// =============================================================================
// IsBuffer 测试
// =============================================================================

func TestIsBuffer(t *testing.T) {
	t.Run("valid buffer", func(t *testing.T) {
		script := `function handler() {
			return Buffer.from("test");
		}`
		result, err := Run(script)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if !IsBuffer(result) {
			t.Error("expected result to be a buffer")
		}
	})

	t.Run("nil value", func(t *testing.T) {
		if IsBuffer(nil) {
			t.Error("nil should not be a buffer")
		}
	})

	t.Run("undefined value", func(t *testing.T) {
		if IsBuffer(goja.Undefined()) {
			t.Error("undefined should not be a buffer")
		}
	})

	t.Run("null value", func(t *testing.T) {
		if IsBuffer(goja.Null()) {
			t.Error("null should not be a buffer")
		}
	})

	t.Run("non-buffer object", func(t *testing.T) {
		vm, err := GetVm()
		if err != nil {
			t.Fatalf("GetVm failed: %v", err)
		}

		obj := vm.NewObject()
		if IsBuffer(obj) {
			t.Error("plain object should not be a buffer")
		}
	})

	t.Run("string value", func(t *testing.T) {
		vm, err := GetVm()
		if err != nil {
			t.Fatalf("GetVm failed: %v", err)
		}

		val := vm.ToValue("string")
		if IsBuffer(val) {
			t.Error("string should not be a buffer")
		}
	})

	t.Run("number value", func(t *testing.T) {
		vm, err := GetVm()
		if err != nil {
			t.Fatalf("GetVm failed: %v", err)
		}

		val := vm.ToValue(42)
		if IsBuffer(val) {
			t.Error("number should not be a buffer")
		}
	})
}

// =============================================================================
// 边界条件测试
// =============================================================================

func TestIsBuffer_EdgeCases(t *testing.T) {
	t.Run("buffer with empty content", func(t *testing.T) {
		script := `function handler() {
			return Buffer.from([]);
		}`
		result, err := Run(script)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if !IsBuffer(result) {
			t.Error("empty buffer should be a buffer")
		}
	})

	t.Run("buffer with large content", func(t *testing.T) {
		script := `function handler() {
			return Buffer.alloc(1024);
		}`
		result, err := Run(script)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if !IsBuffer(result) {
			t.Error("large buffer should be a buffer")
		}
	})
}

// =============================================================================
// 性能基准测试
// =============================================================================

func BenchmarkIsValid(b *testing.B) {
	vm, err := GetVm()
	if err != nil {
		b.Fatal(err)
	}

	values := []goja.Value{
		nil,
		goja.Undefined(),
		goja.Null(),
		vm.ToValue(42),
		vm.ToValue("string"),
		vm.NewObject(),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, v := range values {
			IsValid(v)
		}
	}
}

func BenchmarkIsBuffer(b *testing.B) {
	script := `function handler() {
		return Buffer.from("test");
	}`

	result, err := Run(script)
	if err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		IsBuffer(result)
	}
}