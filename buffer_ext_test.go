package gojs

import (
	"testing"
)

// =============================================================================
// checkBufferOffsetAndLength 测试
// =============================================================================

func TestCheckBufferOffsetAndLength(t *testing.T) {
	tests := []struct {
		name    string
		buf     []byte
		offset  int
		length  int
		wantErr bool
	}{
		{"valid offset and length", []byte{1, 2, 3, 4, 5}, 0, 5, false},
		{"valid offset in middle", []byte{1, 2, 3, 4, 5}, 2, 2, false},
		{"valid offset at end", []byte{1, 2, 3, 4, 5}, 4, 1, false},
		{"negative offset", []byte{1, 2, 3}, -1, 1, true},
		{"negative length", []byte{1, 2, 3}, 0, -1, true},
		{"zero length", []byte{1, 2, 3}, 0, 0, true},
		{"offset out of range", []byte{1, 2, 3}, 10, 1, true},
		{"offset + length out of range", []byte{1, 2, 3}, 1, 5, true},
		{"empty buffer", []byte{}, 0, 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := checkBufferOffsetAndLength(tt.buf, tt.offset, tt.length)
			if tt.wantErr {
				if err == nil {
					t.Error("expected error, got nil")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
			}
		})
	}
}

// =============================================================================
// convertOffset 测试
// =============================================================================

func TestConvertOffset(t *testing.T) {
	vm, err := GetVm()
	if err != nil {
		t.Fatalf("GetVm failed: %v", err)
	}

	tests := []struct {
		name     string
		value    interface{}
		expected int
		wantErr  bool
	}{
		{"int value", 5, 5, false},
		{"int32 value", int32(10), 10, false},
		{"int64 value", int64(15), 15, false},
		{"zero value", 0, 0, false},
		{"negative int", -1, -1, true},
		{"string value", "abc", -1, true},
		{"float value", 1.5, -1, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := convertOffset(vm.ToValue(tt.value))
			if tt.wantErr {
				if err == nil {
					t.Error("expected error, got nil")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				if result != tt.expected {
					t.Errorf("expected %d, got %d", tt.expected, result)
				}
			}
		})
	}
}

// =============================================================================
// convertToUint64 测试
// =============================================================================

func TestConvertToUint64(t *testing.T) {
	vm, err := GetVm()
	if err != nil {
		t.Fatalf("GetVm failed: %v", err)
	}

	tests := []struct {
		name     string
		value    interface{}
		expected uint64
		wantErr  bool
	}{
		{"int value", 100, 100, false},
		{"int32 value", int32(200), 200, false},
		{"int64 value", int64(300), 300, false},
		{"uint64 value", uint64(400), 400, false},
		{"zero value", 0, 0, false},
		{"negative int", -1, 0, true},
		{"negative int32", int32(-1), 0, true},
		{"negative int64", int64(-1), 0, true},
		{"string value", "abc", 0, true},
		{"float value", 1.5, 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := convertToUint64(vm.ToValue(tt.value))
			if tt.wantErr {
				if err == nil {
					t.Error("expected error, got nil")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				if result != tt.expected {
					t.Errorf("expected %d, got %d", tt.expected, result)
				}
			}
		})
	}
}

// =============================================================================
// Buffer BigInt64 操作集成测试
// =============================================================================

func TestBufferBigInt64_Integration(t *testing.T) {
	tests := []struct {
		name     string
		script   string
		expected int64
	}{
		{
			name: "write and read positive BigInt64LE",
			script: `function handler() {
				const buffer = Buffer.alloc(8);
				buffer.writeBigInt64LE(123456789012345, 0);
				return buffer.readBigInt64LE(0);
			}`,
			expected: int64(123456789012345),
		},
		{
			name: "write and read negative BigInt64LE",
			script: `function handler() {
				const buffer = Buffer.alloc(8);
				buffer.writeBigInt64LE(-98765432109876, 0);
				return buffer.readBigInt64LE(0);
			}`,
			expected: int64(-98765432109876),
		},
		{
			name: "write and read zero BigInt64LE",
			script: `function handler() {
				const buffer = Buffer.alloc(8);
				buffer.writeBigInt64LE(0, 0);
				return buffer.readBigInt64LE(0);
			}`,
			expected: int64(0),
		},
		{
			name: "write and read positive BigInt64BE",
			script: `function handler() {
				const buffer = Buffer.alloc(8);
				buffer.writeBigInt64BE(123456789012345, 0);
				return buffer.readBigInt64BE(0);
			}`,
			expected: int64(123456789012345),
		},
		{
			name: "write and read negative BigInt64BE",
			script: `function handler() {
				const buffer = Buffer.alloc(8);
				buffer.writeBigInt64BE(-98765432109876, 0);
				return buffer.readBigInt64BE(0);
			}`,
			expected: int64(-98765432109876),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Run(tt.script)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if result.Export() != tt.expected {
				t.Errorf("expected %d, got %v", tt.expected, result.Export())
			}
		})
	}
}

func TestBufferBigUInt64_Integration(t *testing.T) {
	tests := []struct {
		name     string
		script   string
		expected int64
	}{
		{
			name: "write and read BigUInt64LE",
			script: `function handler() {
				const buffer = Buffer.alloc(8);
				buffer.writeBigUInt64LE(123456789012345, 0);
				return buffer.readBigUInt64LE(0);
			}`,
			expected: int64(123456789012345),
		},
		{
			name: "write and read BigUInt64BE",
			script: `function handler() {
				const buffer = Buffer.alloc(8);
				buffer.writeBigUInt64BE(123456789012345, 0);
				return buffer.readBigUInt64BE(0);
			}`,
			expected: int64(123456789012345),
		},
		{
			name: "write and read BigUInt64LE zero",
			script: `function handler() {
				const buffer = Buffer.alloc(8);
				buffer.writeBigUInt64LE(0, 0);
				return buffer.readBigUInt64LE(0);
			}`,
			expected: int64(0),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Run(tt.script)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if result.Export() != tt.expected {
				t.Errorf("expected %d, got %v", tt.expected, result.Export())
			}
		})
	}
}

// =============================================================================
// 错误处理测试
// =============================================================================

func TestBufferBigInt64_ErrorHandling(t *testing.T) {
	tests := []struct {
		name        string
		script      string
		wantErr     bool
	}{
		{
			name: "offset out of bounds",
			script: `function handler() {
				const buffer = Buffer.alloc(4);
				buffer.writeBigInt64LE(12345, 0);
				return buffer.readBigInt64LE(0);
			}`,
			wantErr: true,
		},
		{
			name: "negative offset",
			script: `function handler() {
				const buffer = Buffer.alloc(8);
				buffer.writeBigInt64LE(12345, -1);
				return buffer.readBigInt64LE(0);
			}`,
			wantErr: true,
		},
		{
			name: "read with no offset specified",
			script: `function handler() {
				const buffer = Buffer.alloc(8);
				return buffer.readBigInt64LE();
			}`,
			wantErr: true,
		},
		{
			name: "write with no value specified",
			script: `function handler() {
				const buffer = Buffer.alloc(8);
				buffer.writeBigInt64LE();
				return 0;
			}`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Run(tt.script)
			if tt.wantErr {
				if err == nil {
					t.Error("expected error, got nil")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
			}
		})
	}
}

// =============================================================================
// 性能基准测试
// =============================================================================

func BenchmarkBufferBigInt64LE(b *testing.B) {
	script := `function handler() {
		const buffer = Buffer.alloc(8);
		buffer.writeBigInt64LE(123456789000, 0);
		return buffer.readBigInt64LE(0);
	}`

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := Run(script)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkBufferBigInt64BE(b *testing.B) {
	script := `function handler() {
		const buffer = Buffer.alloc(8);
		buffer.writeBigInt64BE(123456789000, 0);
		return buffer.readBigInt64BE(0);
	}`

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := Run(script)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkBufferBigUInt64LE(b *testing.B) {
	script := `function handler() {
		const buffer = Buffer.alloc(8);
		buffer.writeBigUInt64LE(123456789000, 0);
		return buffer.readBigUInt64LE(0);
	}`

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := Run(script)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkBufferBigUInt64BE(b *testing.B) {
	script := `function handler() {
		const buffer = Buffer.alloc(8);
		buffer.writeBigUInt64BE(123456789000, 0);
		return buffer.readBigUInt64BE(0);
	}`

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := Run(script)
		if err != nil {
			b.Fatal(err)
		}
	}
}