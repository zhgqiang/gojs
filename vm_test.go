package gojs

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"math"
	"strings"
	"sync"
	"testing"

	"github.com/dop251/goja"
	"github.com/felix-186/errors"
	"github.com/felix-186/gojs/log"
)

// =============================================================================
// Run 函数测试
// =============================================================================

func TestRun(t *testing.T) {
	tests := []struct {
		name        string
		script      string
		values      []interface{}
		wantErr     bool
		errContains string
		validate    func(t *testing.T, result goja.Value)
	}{
		{
			name: "basic return value",
			script: `function handler(j) {
				return j;
			}`,
			values:  []interface{}{42},
			wantErr: false,
			validate: func(t *testing.T, result goja.Value) {
				if result.Export() != int64(42) {
					t.Errorf("expected 42, got %v", result.Export())
				}
			},
		},
		{
			name: "lodash operations",
			script: `function handler(arr) {
				return _.max(arr);
			}`,
			values:  []interface{}{[]interface{}{1, 5, 3, 9, 2}},
			wantErr: false,
			validate: func(t *testing.T, result goja.Value) {
				if result.Export() != int64(9) {
					t.Errorf("expected 9, got %v", result.Export())
				}
			},
		},
		{
			name: "moment.js date operations",
			script: `function handler() {
				return moment("2024-01-15").format("YYYY-MM-DD");
			}`,
			values:  nil,
			wantErr: false,
			validate: func(t *testing.T, result goja.Value) {
				if result.String() != "2024-01-15" {
					t.Errorf("expected 2024-01-15, got %v", result.String())
				}
			},
		},
		{
			name: "CryptoJS SHA256",
			script: `function handler(text) {
				return CryptoJS.SHA256(text).toString();
			}`,
			values:  []interface{}{"hello"},
			wantErr: false,
			validate: func(t *testing.T, result goja.Value) {
				expected := "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824"
				if result.String() != expected {
					t.Errorf("SHA256 mismatch, got %v", result.String())
				}
			},
		},
		{
			name: "formulajs SUM",
			script: `function handler(arr) {
				return formulajs.SUM(arr);
			}`,
			values:  []interface{}{[]interface{}{1, 2, 3, 4, 5}},
			wantErr: false,
			validate: func(t *testing.T, result goja.Value) {
				// formulajs returns float64
				val := result.Export()
				if val != float64(15) && val != int64(15) {
					t.Errorf("expected 15, got %v (type: %T)", val, val)
				}
			},
		},
		{
			name: "xml-js conversion",
			script: `function handler(xml) {
				return xmlJs.xml2json(xml, {compact: true});
			}`,
			values:  []interface{}{`<root><name>test</name></root>`},
			wantErr: false,
			validate: func(t *testing.T, result goja.Value) {
				if result.Export() == nil {
					t.Error("xml conversion returned nil")
				}
			},
		},
		{
			name: "Buffer operations",
			script: `function handler() {
				return new Buffer("hello").toString("hex");
			}`,
			values:  nil,
			wantErr: false,
			validate: func(t *testing.T, result goja.Value) {
				expected := "68656c6c6f"
				if result.String() != expected {
					t.Errorf("expected %s, got %v", expected, result.String())
				}
			},
		},
		{
			name: "object return",
			script: `function handler() {
				return {"type":"query","data":{"all":true}};
			}`,
			values:  nil,
			wantErr: false,
			validate: func(t *testing.T, result goja.Value) {
				obj := result.Export().(map[string]interface{})
				if obj["type"] != "query" {
					t.Errorf("expected type=query, got %v", obj["type"])
				}
			},
		},
		{
			name: "array reduce",
			script: `function handler(){
				let arr = [{"name":"temperature","value":26.3},{"name":"humidity","value":65}];
				return arr.reduce((acc, cur) => {
					acc[cur.name] = cur.value;
					return acc;
				}, {});
			}`,
			values:  nil,
			wantErr: false,
			validate: func(t *testing.T, result goja.Value) {
				obj := result.Export().(map[string]interface{})
				if obj["temperature"] != 26.3 {
					t.Errorf("expected temperature=26.3, got %v", obj["temperature"])
				}
			},
		},
		{
			name: "exception handling",
			script: `function handler() {
				try {
					let a = JSON.parse('{"a":1}')
					if (a.a === 1) {
						throw new Error(1)
					}
					return a.a * 2;
				} catch (err) {
					return 1
				}
			}`,
			values:  nil,
			wantErr: false,
			validate: func(t *testing.T, result goja.Value) {
				if result.Export() != int64(1) {
					t.Errorf("expected 1, got %v", result.Export())
				}
			},
		},
		{
			name:        "missing handler function",
			script:      `function notHandler() { return 1; }`,
			values:      nil,
			wantErr:     true,
			errContains: "handler",
		},
		{
			name:        "syntax error",
			script:      `function handler() { invalid syntax }`,
			values:      nil,
			wantErr:     true,
			errContains: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Run(tt.script, tt.values...)
			if tt.wantErr {
				if err == nil {
					t.Errorf("expected error, got nil")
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
				tt.validate(t, result)
			}
		})
	}
}

// =============================================================================
// RunByIdAndScript 测试
// =============================================================================

func TestRunByIdAndScript(t *testing.T) {
	tests := []struct {
		name        string
		id          string
		script      string
		values      []interface{}
		wantErr     bool
		errContains string
		validate    func(t *testing.T, result goja.Value)
	}{
		{
			name: "basic execution with id",
			id:   "test-basic",
			script: `function handler(j) {
				return j * 2;
			}`,
			values:  []interface{}{21},
			wantErr: false,
			validate: func(t *testing.T, result goja.Value) {
				if result.Export() != int64(42) {
					t.Errorf("expected 42, got %v", result.Export())
				}
			},
		},
		{
			name: "state persistence",
			id:   "test-state",
			script: `function handler(j) {
				_state["counter"] = (_state["counter"] || 0) + j;
				return _state["counter"];
			}`,
			values:  []interface{}{10},
			wantErr: false,
			validate: func(t *testing.T, result goja.Value) {
				if result.Export() != int64(10) {
					t.Errorf("expected 10, got %v", result.Export())
				}
			},
		},
		{
			name: "script update with same id",
			id:   "test-update",
			script: `function handler() {
				return "version1";
			}`,
			values:  nil,
			wantErr: false,
			validate: func(t *testing.T, result goja.Value) {
				if result.String() != "version1" {
					t.Errorf("expected version1, got %v", result.String())
				}
			},
		},
		{
			name:    "empty id",
			id:      "",
			script:  `function handler() { return 1; }`,
			values:  nil,
			wantErr: false,
			validate: func(t *testing.T, result goja.Value) {
				if result.Export() != int64(1) {
					t.Errorf("expected 1, got %v", result.Export())
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := RunByIdAndScript(tt.id, tt.script, tt.values...)
			if tt.wantErr {
				if err == nil {
					t.Errorf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}
			if tt.validate != nil {
				tt.validate(t, result)
			}
		})
	}
}

// =============================================================================
// RunById 测试
// =============================================================================

func TestRunById(t *testing.T) {
	// 先注册脚本
	script := `function handler(j) { return j + 1; }`
	_, err := GetJsVm("test-runbyid", script)
	if err != nil {
		t.Fatalf("failed to register script: %v", err)
	}

	tests := []struct {
		name        string
		id          string
		values      []interface{}
		wantErr     bool
		errContains string
		validate    func(t *testing.T, result goja.Value)
	}{
		{
			name:    "execute cached script",
			id:      "test-runbyid",
			values:  []interface{}{99},
			wantErr: false,
			validate: func(t *testing.T, result goja.Value) {
				if result.Export() != int64(100) {
					t.Errorf("expected 100, got %v", result.Export())
				}
			},
		},
		{
			name:        "non-existent id",
			id:          "non-existent-id",
			values:      nil,
			wantErr:     true,
			errContains: "未找到vm",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := RunById(tt.id, tt.values...)
			if tt.wantErr {
				if err == nil {
					t.Errorf("expected error, got nil")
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
				tt.validate(t, result)
			}
		})
	}
}

// =============================================================================
// Buffer 测试
// =============================================================================

func TestBufferOperations(t *testing.T) {
	t.Run("BufferToBytes", func(t *testing.T) {
		script := `function handler() {
			return Buffer.from('hello world');
		}`
		result, err := Run(script)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		bs, err := BufferToBytes(result)
		if err != nil {
			t.Fatalf("BufferToBytes failed: %v", err)
		}

		if string(bs) != "hello world" {
			t.Errorf("expected 'hello world', got %s", string(bs))
		}
	})

	t.Run("BytesToBuffer", func(t *testing.T) {
		script := `function handler(buf) {
			return buf.toString('utf8');
		}`

		vm, err := GetVm()
		if err != nil {
			t.Fatalf("GetVm failed: %v", err)
		}

		originalBytes := []byte("test data")
		bufVal, err := BytesToBuffer(vm, originalBytes)
		if err != nil {
			t.Fatalf("BytesToBuffer failed: %v", err)
		}

		if _, err := vm.RunString(script); err != nil {
			t.Fatalf("run script failed: %v", err)
		}

		handler, ok := goja.AssertFunction(vm.Get("handler"))
		if !ok {
			t.Fatalf("handler not found")
		}

		result, err := handler(goja.Undefined(), bufVal)
		if err != nil {
			t.Fatalf("handler call failed: %v", err)
		}

		if result.String() != "test data" {
			t.Errorf("expected 'test data', got %s", result.String())
		}
	})

	t.Run("BufferToBytes invalid input", func(t *testing.T) {
		_, err := BufferToBytes(goja.Undefined())
		if err == nil {
			t.Error("expected error for undefined input")
		}
	})
}

func TestBufferInt64(t *testing.T) {
	tests := []struct {
		name     string
		script   string
		expected interface{}
	}{
		{
			name: "write and read BigInt64LE positive",
			script: `function handler() {
				const buffer = Buffer.alloc(8);
				buffer.writeBigInt64LE(123456789000, 0);
				return buffer.readBigInt64LE(0);
			}`,
			expected: int64(123456789000),
		},
		{
			name: "write and read BigInt64LE negative",
			script: `function handler() {
				const buffer = Buffer.alloc(8);
				buffer.writeBigInt64LE(-123456789000, 0);
				return buffer.readBigInt64LE(0);
			}`,
			expected: int64(-123456789000),
		},
		{
			name: "write and read BigInt64BE positive",
			script: `function handler() {
				const buffer = Buffer.alloc(8);
				buffer.writeBigInt64BE(123456789000, 0);
				return buffer.readBigInt64BE(0);
			}`,
			expected: int64(123456789000),
		},
		{
			name: "write and read BigInt64BE negative",
			script: `function handler() {
				const buffer = Buffer.alloc(8);
				buffer.writeBigInt64BE(-123456789000, 0);
				return buffer.readBigInt64BE(0);
			}`,
			expected: int64(-123456789000),
		},
		{
			name: "write and read BigUInt64LE",
			script: `function handler() {
				const buffer = Buffer.alloc(8);
				buffer.writeBigUInt64LE(123456789000, 0);
				return buffer.readBigUInt64LE(0);
			}`,
			expected: int64(123456789000),
		},
		{
			name: "write and read BigUInt64BE",
			script: `function handler() {
				const buffer = Buffer.alloc(8);
				buffer.writeBigUInt64BE(123456789000, 0);
				return buffer.readBigUInt64BE(0);
			}`,
			expected: int64(123456789000),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Run(tt.script)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if result.Export() != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result.Export())
			}
		})
	}
}

// =============================================================================
// CRC 测试
// =============================================================================

func TestCrc(t *testing.T) {
	tests := []struct {
		name   string
		script string
	}{
		{
			name: "Modbus CRC",
			script: `function handler(){
				const buf = Buffer.from([0x01, 0x03, 0x00, 0x12, 0x00, 0x10]);
				return crc.checksumModbus(buf);
			}`,
		},
		{
			name: "CRC16",
			script: `function handler(){
				const buf = Buffer.from([0x01, 0x02, 0x03, 0x04]);
				return crc.checksum16(buf, 0x1021);
			}`,
		},
		{
			name: "CRC32",
			script: `function handler(){
				const buf = Buffer.from("hello");
				return crc.checksum32(buf, 0x04C11DB7);
			}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Run(tt.script)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			t.Logf("%s result: %v", tt.name, result.Export())
		})
	}
}

// =============================================================================
// Iconv 测试
// =============================================================================

func TestIconv(t *testing.T) {
	script := `function handler() {
		const buffer = iconv.encode("123.ntp", "UTF-16LE");
		return iconv.decode(buffer, "UTF-16LE");
	}`

	result, err := Run(script)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.String() != "123.ntp" {
		t.Errorf("expected '123.ntp', got %s", result.String())
	}
}

// =============================================================================
// API 库测试
// =============================================================================

func TestApiLib(t *testing.T) {
	t.Run("UnGzip", func(t *testing.T) {
		data := []byte(`{"a":1}`)
		var buf bytes.Buffer
		gz := gzip.NewWriter(&buf)
		if _, err := gz.Write(data); err != nil {
			t.Fatalf("gzip write failed: %v", err)
		}
		if err := gz.Close(); err != nil {
			t.Fatalf("gzip close failed: %v", err)
		}
		compressed := buf.Bytes()

		script := `function handler(data) {
			let d = apilib.UnGzip(data);
			return JSON.parse(d.toString());
		}`

		result, err := Run(script, compressed)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		obj := result.Export().(map[string]interface{})
		if obj["a"] != int64(1) {
			t.Errorf("expected a=1, got %v", obj["a"])
		}
	})

	t.Run("SleepMill", func(t *testing.T) {
		script := `function handler() {
			var start = Date.now();
			apilib.SleepMill(100);
			var end = Date.now();
			return end - start >= 100;
		}`

		result, err := Run(script)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if result.Export() != true {
			t.Error("SleepMill did not sleep for expected duration")
		}
	})
}

// =============================================================================
// 日志测试
// =============================================================================

func TestLog(t *testing.T) {
	script := `function handler(i) {
		logger.Info("test message", i);
		return i;
	}`

	vm, err := GetVmCallback(func(vm *goja.Runtime) error {
		return vm.Set(log.Key, log.NewLogger(log.SetModule("test"), log.SetGroup("group")))
	})
	if err != nil {
		t.Fatalf("GetVmCallback failed: %v", err)
	}

	if _, err := vm.RunString(script); err != nil {
		t.Fatalf("run script failed: %v", err)
	}

	handler, ok := goja.AssertFunction(vm.Get("handler"))
	if !ok {
		t.Fatal("handler not found")
	}

	result, err := handler(goja.Undefined(), vm.ToValue("test"))
	if err != nil {
		t.Fatalf("handler call failed: %v", err)
	}

	if result.String() != "test" {
		t.Errorf("expected 'test', got %v", result.String())
	}
}

// =============================================================================
// 并发测试
// =============================================================================

func TestConcurrency(t *testing.T) {
	script := `function handler(n) {
		return n * 2;
	}`

	_, err := GetJsVm("concurrent-test", script)
	if err != nil {
		t.Fatalf("GetJsVm failed: %v", err)
	}

	var wg sync.WaitGroup
	errChan := make(chan error, 100)

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			result, err := RunById("concurrent-test", idx)
			if err != nil {
				errChan <- err
				return
			}
			expected := int64(idx * 2)
			if result.Export() != expected {
				errChan <- fmt.Errorf("expected %d, got %v", expected, result.Export())
			}
		}(i)
	}

	wg.Wait()
	close(errChan)

	for err := range errChan {
		t.Errorf("concurrent execution error: %v", err)
	}
}

// =============================================================================
// Parser 测试
// =============================================================================

func TestParser(t *testing.T) {
	parser := NewParser()

	tests := []struct {
		name        string
		script      string
		wantErr     bool
		errContains string
		validate    func(t *testing.T, results []ParseResult)
	}{
		{
			name: "parse single result",
			script: `function handler() {
				return [{
					id: "device1",
					table: "sensor",
					time: 1704067200000,
					values: { temperature: 25.5, humidity: 60 }
				}];
			}`,
			wantErr: false,
			validate: func(t *testing.T, results []ParseResult) {
				if len(results) != 1 {
					t.Fatalf("expected 1 result, got %d", len(results))
				}
				if results[0].ID != "device1" {
					t.Errorf("expected ID=device1, got %s", results[0].ID)
				}
				if results[0].Values["temperature"] != 25.5 {
					t.Errorf("expected temperature=25.5, got %v", results[0].Values["temperature"])
				}
			},
		},
		{
			name: "parse multiple results",
			script: `function handler() {
				return [
					{ id: "d1", values: { v: 1 } },
					{ id: "d2", values: { v: 2 } }
				];
			}`,
			wantErr: false,
			validate: func(t *testing.T, results []ParseResult) {
				if len(results) != 2 {
					t.Fatalf("expected 2 results, got %d", len(results))
				}
			},
		},
		{
			name: "parse with buffer value",
			script: `function handler() {
				return [{
					id: "device1",
					values: { data: Buffer.from([1, 2, 3, 4]) }
				}];
			}`,
			wantErr: false,
			validate: func(t *testing.T, results []ParseResult) {
				data, ok := results[0].Values["data"].([]byte)
				if !ok {
					t.Fatal("expected data to be []byte")
				}
				if len(data) != 4 {
					t.Errorf("expected 4 bytes, got %d", len(data))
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
			name: "return non-array",
			script: `function handler() {
				return { id: "d1", values: {} };
			}`,
			wantErr:     true,
			errContains: "不是有效的数组",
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
// JSvm 测试
// =============================================================================

func TestJSvm_SetObj(t *testing.T) {
	script := `function handler() {
		return customObj.value;
	}`

	jsVM, err := GetJsVm("setobj-test", script)
	if err != nil {
		t.Fatalf("GetJsVm failed: %v", err)
	}

	if err := jsVM.SetObj("customObj", map[string]interface{}{"value": 123}); err != nil {
		t.Fatalf("SetObj failed: %v", err)
	}

	jsVM.lock.Lock()
	defer jsVM.lock.Unlock()
	result, err := jsVM.Handler(goja.Undefined())
	if err != nil {
		t.Fatalf("handler call failed: %v", err)
	}

	if result.Export() != int64(123) {
		t.Errorf("expected 123, got %v", result.Export())
	}
}

// =============================================================================
// 错误处理测试
// =============================================================================

func TestHandlerError(t *testing.T) {
	err := HandlerError
	if err == nil {
		t.Fatal("HandlerError should not be nil")
	}

	if !errors.Is(err, HandlerError) {
		t.Error("HandlerError should match itself")
	}
}

// =============================================================================
// 性能基准测试
// =============================================================================

func BenchmarkRun(b *testing.B) {
	script := `function handler(j) {
		return _.max([1, 20, j]);
	}`

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := Run(script, i)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkRunByIdAndScript(b *testing.B) {
	script := `function handler(j) {
		return _.max([1, 20, j]);
	}`

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := RunByIdAndScript("bench-1", script, i)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkRunById_Cached(b *testing.B) {
	script := `function handler(j) {
		return _.max([1, 20, j]);
	}`

	_, err := GetJsVm("bench-cached", script)
	if err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := RunById("bench-cached", i)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkNativeGo(b *testing.B) {
	f := func(j int) float64 {
		return math.Max(10, float64(j))
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		f(i)
	}
}

func BenchmarkConcurrency(b *testing.B) {
	script := `function handler(n) {
		return n * 2;
	}`

	_, err := GetJsVm("bench-concurrent", script)
	if err != nil {
		b.Fatal(err)
	}

	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			_, err := RunById("bench-concurrent", i)
			if err != nil {
				b.Fatal(err)
			}
			i++
		}
	})
}

func BenchmarkBufferOperations(b *testing.B) {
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

func BenchmarkCrcModbus(b *testing.B) {
	script := `function handler(){
		const buf = Buffer.from([0x01, 0x03, 0x00, 0x12, 0x00, 0x10]);
		return crc.checksumModbus(buf);
	}`

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := Run(script)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkParser(b *testing.B) {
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

// =============================================================================
// 示例测试
// =============================================================================

func ExampleRun() {
	script := `
	function handler(input) {
		return _.map(input, function(x) { return x * 2; });
	}
	`

	result, err := Run(script, []interface{}{1, 2, 3, 4, 5}...)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	// Output varies based on goja's internal representation
	fmt.Printf("%v\n", result.Export())
}

func ExampleRunByIdAndScript() {
	script := `
	function handler(data) {
		return {
			processed: true,
			count: data.length
		};
	}
	`

	result, err := RunByIdAndScript("example-script", script, []interface{}{1, 2, 3})
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Printf("%v\n", result.Export())
}
