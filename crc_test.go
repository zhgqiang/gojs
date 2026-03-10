package gojs

import (
	"testing"
)

// =============================================================================
// Crc16 测试
// =============================================================================

func TestCrc16_Checksum(t *testing.T) {
	crc := Crc16{}

	tests := []struct {
		name string
		data []byte
		poly uint16
	}{
		{
			name: "empty data",
			data: []byte{},
			poly: 0x1021,
		},
		{
			name: "single byte",
			data: []byte{0x01},
			poly: 0x1021,
		},
		{
			name: "multiple bytes",
			data: []byte{0x01, 0x02, 0x03, 0x04},
			poly: 0x1021,
		},
		{
			name: "standard test data",
			data: []byte("123456789"),
			poly: 0x1021,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := crc.Checksum(tt.data, tt.poly)
			t.Logf("CRC16 data=%v poly=0x%04x result=0x%04x", tt.data, tt.poly, result)
		})
	}
}

func TestCrc16_MakeTable(t *testing.T) {
	crc := Crc16{}
	table := crc.makeTable(0x1021)

	if len(table) != 256 {
		t.Errorf("expected table length 256, got %d", len(table))
	}

	// Verify table values are not all zeros
	allZero := true
	for _, v := range table {
		if v != 0 {
			allZero = false
			break
		}
	}
	if allZero {
		t.Error("table should not be all zeros")
	}
}

func TestCrc16_ComputeIfAbsent(t *testing.T) {
	crc := Crc16{}

	// First call should create table
	table1 := crc.computeIfAbsent(0x1021)
	if table1[0] == 0 && table1[1] == 0 {
		t.Error("table should have non-zero values")
	}

	// Second call should return cached table
	table2 := crc.computeIfAbsent(0x1021)

	// Verify same table is returned
	for i := range table1 {
		if table1[i] != table2[i] {
			t.Error("cached table should be the same")
			break
		}
	}

	// Different poly should create different table
	table3 := crc.computeIfAbsent(0x8005)
	if table3[1] == table1[1] {
		t.Error("different poly should create different table")
	}
}

// =============================================================================
// Crc32 测试
// =============================================================================

func TestCrc32_Checksum(t *testing.T) {
	crc := Crc32{}

	tests := []struct {
		name string
		data []byte
		poly uint32
	}{
		{
			name: "empty data",
			data: []byte{},
			poly: 0x04C11DB7,
		},
		{
			name: "single byte",
			data: []byte{0x01},
			poly: 0x04C11DB7,
		},
		{
			name: "hello",
			data: []byte("hello"),
			poly: 0x04C11DB7,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := crc.Checksum(tt.data, tt.poly)
			t.Logf("CRC32 data=%v poly=0x%08x result=0x%08x", tt.data, tt.poly, result)
		})
	}
}

func TestCrc32_ComputeIfAbsent(t *testing.T) {
	crc := Crc32{}

	// First call should create table
	table1 := crc.computeIfAbsent(0x04C11DB7)
	if table1 == nil {
		t.Error("table should not be nil")
	}

	// Second call should return cached table
	table2 := crc.computeIfAbsent(0x04C11DB7)
	if table1 != table2 {
		t.Error("should return cached table")
	}
}

// =============================================================================
// Crc64 测试
// =============================================================================

func TestCrc64_Checksum(t *testing.T) {
	crc := Crc64{}

	tests := []struct {
		name string
		data []byte
		poly uint64
	}{
		{
			name: "empty data",
			data: []byte{},
			poly: 0x42F0E1EBA9EA3693,
		},
		{
			name: "single byte",
			data: []byte{0x01},
			poly: 0x42F0E1EBA9EA3693,
		},
		{
			name: "test data",
			data: []byte("test"),
			poly: 0x42F0E1EBA9EA3693,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := crc.Checksum(tt.data, tt.poly)
			t.Logf("CRC64 data=%v poly=0x%016x result=0x%016x", tt.data, tt.poly, result)
		})
	}
}

func TestCrc64_ComputeIfAbsent(t *testing.T) {
	crc := Crc64{}

	// First call should create table
	table1 := crc.computeIfAbsent(0x42F0E1EBA9EA3693)
	if table1 == nil {
		t.Error("table should not be nil")
	}

	// Second call should return cached table
	table2 := crc.computeIfAbsent(0x42F0E1EBA9EA3693)
	if table1 != table2 {
		t.Error("should return cached table")
	}
}

// =============================================================================
// CrcModbus 测试
// =============================================================================

func TestCrcModbus_Checksum(t *testing.T) {
	crc := CrcModbus{}

	tests := []struct {
		name string
		data []byte
	}{
		{
			name: "empty data",
			data: []byte{},
		},
		{
			name: "single byte 0x01",
			data: []byte{0x01},
		},
		{
			name: "modbus request",
			data: []byte{0x01, 0x03, 0x00, 0x12, 0x00, 0x10},
		},
		{
			name: "modbus response",
			data: []byte{0x01, 0x03, 0x20, 0x00, 0x00},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := crc.Checksum(tt.data)
			t.Logf("Modbus CRC data=%v result=0x%04x", tt.data, result)
		})
	}
}

// =============================================================================
// AttachCrc 测试
// =============================================================================

func TestAttachCrc(t *testing.T) {
	// Test CRC functions through JavaScript
	tests := []struct {
		name   string
		script string
	}{
		{
			name: "checksumModbus",
			script: `function handler() {
				const buf = Buffer.from([0x01, 0x03, 0x00, 0x12, 0x00, 0x10]);
				return crc.checksumModbus(buf);
			}`,
		},
		{
			name: "checksum16",
			script: `function handler() {
				const buf = Buffer.from([0x01, 0x02, 0x03, 0x04]);
				return crc.checksum16(buf, 0x1021);
			}`,
		},
		{
			name: "checksum32",
			script: `function handler() {
				const buf = Buffer.from("hello");
				return crc.checksum32(buf, 0x04C11DB7);
			}`,
		},
		{
			name: "checksum64",
			script: `function handler() {
				const buf = Buffer.from("test");
				return crc.checksum64(buf, 0x42F0E1EBA9EA3693);
			}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Run(tt.script)
			if err != nil {
				t.Fatalf("script execution failed: %v", err)
			}
			t.Logf("%s result: %v", tt.name, result.Export())
		})
	}
}

func TestAttachCrc_ErrorHandling(t *testing.T) {
	tests := []struct {
		name    string
		script  string
		wantErr bool
	}{
		{
			name: "non-buffer data for checksumModbus",
			script: `function handler() {
				return crc.checksumModbus("not a buffer");
			}`,
			wantErr: true,
		},
		{
			name: "non-buffer data for checksum16",
			script: `function handler() {
				return crc.checksum16("not a buffer", 0x1021);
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

func BenchmarkCrc16_Checksum(b *testing.B) {
	crc := Crc16{}
	data := make([]byte, 1024)
	for i := range data {
		data[i] = byte(i % 256)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		crc.Checksum(data, 0x1021)
	}
}

func BenchmarkCrc32_Checksum(b *testing.B) {
	crc := Crc32{}
	data := make([]byte, 1024)
	for i := range data {
		data[i] = byte(i % 256)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		crc.Checksum(data, 0x04C11DB7)
	}
}

func BenchmarkCrc64_Checksum(b *testing.B) {
	crc := Crc64{}
	data := make([]byte, 1024)
	for i := range data {
		data[i] = byte(i % 256)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		crc.Checksum(data, 0x42F0E1EBA9EA3693)
	}
}

func BenchmarkCrcModbus_Checksum(b *testing.B) {
	crc := CrcModbus{}
	data := make([]byte, 1024)
	for i := range data {
		data[i] = byte(i % 256)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		crc.Checksum(data)
	}
}

func BenchmarkCrc16_MakeTable(b *testing.B) {
	crc := Crc16{}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		crc.makeTable(0x1021)
	}
}

// =============================================================================
// crcModbusTab 验证测试
// =============================================================================

func TestCrcModbusTab(t *testing.T) {
	if len(crcModbusTab) != 256 {
		t.Errorf("expected table length 256, got %d", len(crcModbusTab))
	}

	// Verify first few values
	if crcModbusTab[0] != 0x0000 {
		t.Errorf("crcModbusTab[0] = %04x, expected 0x0000", crcModbusTab[0])
	}
	if crcModbusTab[1] != 0xC0C1 {
		t.Errorf("crcModbusTab[1] = %04x, expected 0xC0C1", crcModbusTab[1])
	}
}