package gojs

import (
	"strings"
	"testing"

	"github.com/dop251/goja"
)

// =============================================================================
// Parser 测试
// =============================================================================

func TestNewParser(t *testing.T) {
	parser := NewParser()

	if parser == nil {
		t.Fatal("NewParser returned nil")
	}

	if parser.IDKey != "id" {
		t.Errorf("expected IDKey='id', got '%s'", parser.IDKey)
	}
	if parser.TableKey != "table" {
		t.Errorf("expected TableKey='table', got '%s'", parser.TableKey)
	}
	if parser.CIDKey != "cid" {
		t.Errorf("expected CIDKey='cid', got '%s'", parser.CIDKey)
	}
	if parser.TimeKey != "time" {
		t.Errorf("expected TimeKey='time', got '%s'", parser.TimeKey)
	}
	if parser.ValuesKey != "values" {
		t.Errorf("expected ValuesKey='values', got '%s'", parser.ValuesKey)
	}
}

func TestParser_Parse(t *testing.T) {
	parser := NewParser()

	tests := []struct {
		name        string
		script      string
		wantErr     bool
		errContains string
		validate    func(t *testing.T, results []ParseResult)
	}{
		{
			name: "parse single result with all fields",
			script: `function handler() {
				return [{
					id: "device1",
					table: "sensor",
					cid: "child1",
					time: 1704067200000,
					values: { temperature: 25.5, humidity: 60 }
				}];
			}`,
			wantErr: false,
			validate: func(t *testing.T, results []ParseResult) {
				if len(results) != 1 {
					t.Fatalf("expected 1 result, got %d", len(results))
				}
				r := results[0]
				if r.ID != "device1" {
					t.Errorf("expected ID='device1', got '%s'", r.ID)
				}
				if r.Table != "sensor" {
					t.Errorf("expected Table='sensor', got '%s'", r.Table)
				}
				if r.CID != "child1" {
					t.Errorf("expected CID='child1', got '%s'", r.CID)
				}
				if r.Time != int64(1704067200000) {
					t.Errorf("expected Time=1704067200000, got %d", r.Time)
				}
				if r.Values["temperature"] != 25.5 {
					t.Errorf("expected temperature=25.5, got %v", r.Values["temperature"])
				}
				if r.Values["humidity"] != int64(60) {
					t.Errorf("expected humidity=60, got %v", r.Values["humidity"])
				}
			},
		},
		{
			name: "parse result without optional fields",
			script: `function handler() {
				return [{
					id: "device1",
					values: { value: 100 }
				}];
			}`,
			wantErr: false,
			validate: func(t *testing.T, results []ParseResult) {
				if len(results) != 1 {
					t.Fatalf("expected 1 result, got %d", len(results))
				}
				r := results[0]
				if r.ID != "device1" {
					t.Errorf("expected ID='device1', got '%s'", r.ID)
				}
				if r.Table != "" {
					t.Errorf("expected Table='', got '%s'", r.Table)
				}
				if r.CID != "" {
					t.Errorf("expected CID='', got '%s'", r.CID)
				}
				if r.Time != int64(0) {
					t.Errorf("expected Time=0, got %d", r.Time)
				}
			},
		},
		{
			name: "parse multiple results",
			script: `function handler() {
				return [
					{ id: "d1", values: { v: 1 } },
					{ id: "d2", values: { v: 2 } },
					{ id: "d3", values: { v: 3 } }
				];
			}`,
			wantErr: false,
			validate: func(t *testing.T, results []ParseResult) {
				if len(results) != 3 {
					t.Fatalf("expected 3 results, got %d", len(results))
				}
				expectedIDs := []string{"d1", "d2", "d3"}
				for i, r := range results {
					if r.ID != expectedIDs[i] {
						t.Errorf("result[%d]: expected ID='%s', got '%s'", i, expectedIDs[i], r.ID)
					}
				}
			},
		},
		{
			name: "parse with buffer value",
			script: `function handler() {
				return [{
					id: "device1",
					values: {
						data: Buffer.from([1, 2, 3, 4]),
						text: "hello"
					}
				}];
			}`,
			wantErr: false,
			validate: func(t *testing.T, results []ParseResult) {
				if len(results) != 1 {
					t.Fatalf("expected 1 result, got %d", len(results))
				}
				data, ok := results[0].Values["data"].([]byte)
				if !ok {
					t.Fatal("expected data to be []byte")
				}
				if len(data) != 4 {
					t.Errorf("expected 4 bytes, got %d", len(data))
				}
				if results[0].Values["text"] != "hello" {
					t.Errorf("expected text='hello', got '%v'", results[0].Values["text"])
				}
			},
		},
		{
			name: "time as float64",
			script: `function handler() {
				return [{
					id: "device1",
					time: 1704067200000.5,
					values: { v: 1 }
				}];
			}`,
			wantErr: false,
			validate: func(t *testing.T, results []ParseResult) {
				if results[0].Time != int64(1704067200000) {
					t.Errorf("expected Time=1704067200000, got %d", results[0].Time)
				}
			},
		},
		{
			name: "missing id field",
			script: `function handler() {
				return [{ values: { v: 1 } }];
			}`,
			wantErr:     true,
			errContains: "缺少 id 字段",
		},
		{
			name: "missing values field",
			script: `function handler() {
				return [{ id: "d1" }];
			}`,
			wantErr:     true,
			errContains: "缺少 values 字段",
		},
		{
			name: "id is not string",
			script: `function handler() {
				return [{ id: 123, values: { v: 1 } }];
			}`,
			wantErr:     true,
			errContains: "不是有效的字符串",
		},
		{
			name: "table is not string",
			script: `function handler() {
				return [{ id: "d1", table: 123, values: { v: 1 } }];
			}`,
			wantErr:     true,
			errContains: "不是有效的字符串",
		},
		{
			name: "cid is not string",
			script: `function handler() {
				return [{ id: "d1", cid: 123, values: { v: 1 } }];
			}`,
			wantErr:     true,
			errContains: "不是有效的字符串",
		},
		{
			name: "time is not valid type",
			script: `function handler() {
				return [{ id: "d1", time: "invalid", values: { v: 1 } }];
			}`,
			wantErr:     true,
			errContains: "不是有效的时间戳",
		},
		{
			name: "values is not object",
			script: `function handler() {
				return [{ id: "d1", values: "not an object" }];
			}`,
			wantErr:     true,
			errContains: "不是有效的对象",
		},
		{
			name: "return non-array",
			script: `function handler() {
				return { id: "d1", values: {} };
			}`,
			wantErr:     true,
			errContains: "不是有效的数组",
		},
		{
			name: "array element is not object",
			script: `function handler() {
				return ["not an object"];
			}`,
			wantErr:     true,
			errContains: "不是有效的对象",
		},
		{
			name: "return undefined",
			script: `function handler() {
				return undefined;
			}`,
			wantErr: false,
			validate: func(t *testing.T, results []ParseResult) {
				if results != nil {
					t.Errorf("expected nil results, got %v", results)
				}
			},
		},
		{
			name: "return null",
			script: `function handler() {
				return null;
			}`,
			wantErr: false,
			validate: func(t *testing.T, results []ParseResult) {
				if results != nil {
					t.Errorf("expected nil results, got %v", results)
				}
			},
		},
		{
			name: "empty values object",
			script: `function handler() {
				return [{ id: "d1", values: {} }];
			}`,
			wantErr: false,
			validate: func(t *testing.T, results []ParseResult) {
				if len(results[0].Values) != 0 {
					t.Errorf("expected empty values, got %v", results[0].Values)
				}
			},
		},
		{
			name: "null values in values object",
			script: `function handler() {
				return [{ id: "d1", values: { v1: 1, v2: null, v3: undefined } }];
			}`,
			wantErr: false,
			validate: func(t *testing.T, results []ParseResult) {
				if len(results[0].Values) != 1 {
					t.Errorf("expected 1 value (null/undefined should be skipped), got %d", len(results[0].Values))
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Run(tt.script)
			if err != nil {
				t.Fatalf("script execution failed: %v", err)
			}

			results, err := parser.Parse(result)
			if tt.wantErr {
				if err == nil {
					t.Error("expected error, got nil")
				}
				if tt.errContains != "" && !strings.Contains(err.Error(), tt.errContains) {
					t.Errorf("error should contain %q, got %v", tt.errContains, err)
				}
				return
			}
			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}
			if tt.validate != nil {
				tt.validate(t, results)
			}
		})
	}
}

// =============================================================================
// ParseResult 测试
// =============================================================================

func TestParseResult(t *testing.T) {
	result := ParseResult{
		ID:     "test-device",
		Table:  "test-table",
		CID:    "test-child",
		Time:   1234567890,
		Values: map[string]interface{}{"key": "value"},
	}

	if result.ID != "test-device" {
		t.Errorf("expected ID='test-device', got '%s'", result.ID)
	}
	if result.Table != "test-table" {
		t.Errorf("expected Table='test-table', got '%s'", result.Table)
	}
	if result.CID != "test-child" {
		t.Errorf("expected CID='test-child', got '%s'", result.CID)
	}
	if result.Time != int64(1234567890) {
		t.Errorf("expected Time=1234567890, got %d", result.Time)
	}
	if result.Values["key"] != "value" {
		t.Errorf("expected Values['key']='value', got '%v'", result.Values["key"])
	}
}

// =============================================================================
// Parser 自定义键名测试
// =============================================================================

func TestParser_CustomKeys(t *testing.T) {
	parser := &Parser{
		IDKey:     "device_id",
		TableKey:  "table_name",
		CIDKey:    "child_id",
		TimeKey:   "timestamp",
		ValuesKey: "data",
	}

	script := `function handler() {
		return [{
			device_id: "d1",
			table_name: "t1",
			child_id: "c1",
			timestamp: 1234567890,
			data: { value: 100 }
		}];
	}`

	result, err := Run(script)
	if err != nil {
		t.Fatalf("script execution failed: %v", err)
	}

	results, err := parser.Parse(result)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}

	if results[0].ID != "d1" {
		t.Errorf("expected ID='d1', got '%s'", results[0].ID)
	}
	if results[0].Table != "t1" {
		t.Errorf("expected Table='t1', got '%s'", results[0].Table)
	}
	if results[0].CID != "c1" {
		t.Errorf("expected CID='c1', got '%s'", results[0].CID)
	}
	if results[0].Time != int64(1234567890) {
		t.Errorf("expected Time=1234567890, got %d", results[0].Time)
	}
}

// =============================================================================
// 性能基准测试
// =============================================================================

func BenchmarkParser_Parse(b *testing.B) {
	parser := NewParser()
	script := `function handler() {
		return [{
			id: "device1",
			table: "sensor",
			time: 1704067200000,
			values: { temperature: 25.5, humidity: 60 }
		}];
	}`

	result, err := Run(script)
	if err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := parser.Parse(result)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkParser_ParseLargeArray(b *testing.B) {
	parser := NewParser()

	// Create script that returns 100 items
	script := `function handler() {
		var results = [];
		for (var i = 0; i < 100; i++) {
			results.push({
				id: "device" + i,
				table: "sensor",
				time: Date.now(),
				values: { temperature: 25.5 + i * 0.1, humidity: 60 + i }
			});
		}
		return results;
	}`

	result, err := Run(script)
	if err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := parser.Parse(result)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// Copy goja import usage to satisfy linter
var _ = goja.Undefined()