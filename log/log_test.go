package log

import (
	"testing"

	"github.com/dop251/goja"
)

// =============================================================================
// NewLogger 测试
// =============================================================================

func TestNewLogger(t *testing.T) {
	tests := []struct {
		name   string
		opts   []Option
		expect options
	}{
		{
			name: "no options",
			opts: nil,
			expect: options{
				Project: "",
				Module:  "",
				Group:   "",
				Key:     "",
			},
		},
		{
			name: "with project",
			opts: []Option{SetProject("test-project")},
			expect: options{
				Project: "test-project",
				Module:  "",
				Group:   "",
				Key:     "",
			},
		},
		{
			name: "with all options",
			opts: []Option{
				SetProject("test-project"),
				SetModule("test-module"),
				SetGroup("test-group"),
				SetKey("test-key"),
			},
			expect: options{
				Project: "test-project",
				Module:  "test-module",
				Group:   "test-group",
				Key:     "test-key",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger := NewLogger(tt.opts...)
			if logger == nil {
				t.Fatal("NewLogger returned nil")
			}
			if logger.o.Project != tt.expect.Project {
				t.Errorf("expected Project='%s', got '%s'", tt.expect.Project, logger.o.Project)
			}
			if logger.o.Module != tt.expect.Module {
				t.Errorf("expected Module='%s', got '%s'", tt.expect.Module, logger.o.Module)
			}
			if logger.o.Group != tt.expect.Group {
				t.Errorf("expected Group='%s', got '%s'", tt.expect.Group, logger.o.Group)
			}
			if logger.o.Key != tt.expect.Key {
				t.Errorf("expected Key='%s', got '%s'", tt.expect.Key, logger.o.Key)
			}
		})
	}
}

// =============================================================================
// Option 函数测试
// =============================================================================

func TestSetProject(t *testing.T) {
	opt := SetProject("my-project")
	var o options
	opt(&o)

	if o.Project != "my-project" {
		t.Errorf("expected Project='my-project', got '%s'", o.Project)
	}
}

func TestSetModule(t *testing.T) {
	opt := SetModule("my-module")
	var o options
	opt(&o)

	if o.Module != "my-module" {
		t.Errorf("expected Module='my-module', got '%s'", o.Module)
	}
}

func TestSetGroup(t *testing.T) {
	opt := SetGroup("my-group")
	var o options
	opt(&o)

	if o.Group != "my-group" {
		t.Errorf("expected Group='my-group', got '%s'", o.Group)
	}
}

func TestSetKey(t *testing.T) {
	opt := SetKey("my-key")
	var o options
	opt(&o)

	if o.Key != "my-key" {
		t.Errorf("expected Key='my-key', got '%s'", o.Key)
	}
}

// =============================================================================
// Log 方法测试
// =============================================================================

func TestLog_Debug(t *testing.T) {
	logger := NewLogger(SetProject("test"), SetModule("debug-test"))
	// This should not panic
	logger.Debug("debug message", 1, 2, 3)
}

func TestLog_Info(t *testing.T) {
	logger := NewLogger(SetProject("test"), SetModule("info-test"))
	// This should not panic
	logger.Info("info message", "key", "value")
}

func TestLog_Warn(t *testing.T) {
	logger := NewLogger(SetProject("test"), SetModule("warn-test"))
	// This should not panic
	logger.Warn("warn message")
}

func TestLog_Error(t *testing.T) {
	logger := NewLogger(SetProject("test"), SetModule("error-test"))
	// This should not panic
	logger.Error("error message")
}

func TestLog_AllLevels(t *testing.T) {
	logger := NewLogger(
		SetProject("test-project"),
		SetModule("test-module"),
		SetGroup("test-group"),
		SetKey("test-key"),
	)

	// Test all log levels
	logger.Debug("debug with all options")
	logger.Info("info with all options")
	logger.Warn("warn with all options")
	logger.Error("error with all options")
}

// =============================================================================
// SetVM 测试
// =============================================================================

func TestSetVM(t *testing.T) {
	vm := goja.New()
	err := SetVM(vm, SetProject("test"), SetModule("module"))
	if err != nil {
		t.Fatalf("SetVM failed: %v", err)
	}

	// Verify logger is set
	loggerVal := vm.Get(Key)
	if loggerVal == nil {
		t.Fatal("logger not set in VM")
	}

	// The logger is stored as a Go value in the VM, not as goja.Value
	exported := loggerVal.Export()
	logger, ok := exported.(*Log)
	if !ok {
		t.Fatal("logger is not of type *Log")
	}

	if logger.o.Project != "test" {
		t.Errorf("expected Project='test', got '%s'", logger.o.Project)
	}
}

// =============================================================================
// 常量测试
// =============================================================================

func TestKey(t *testing.T) {
	if Key != "logger" {
		t.Errorf("expected Key='logger', got '%s'", Key)
	}
}

// =============================================================================
// getCtx 测试
// =============================================================================

func TestLog_getCtx(t *testing.T) {
	tests := []struct {
		name   string
		logger *Log
	}{
		{
			name:   "empty options",
			logger: NewLogger(),
		},
		{
			name:   "with project only",
			logger: NewLogger(SetProject("project")),
		},
		{
			name:   "with all fields",
			logger: NewLogger(SetProject("project"), SetModule("module"), SetGroup("group"), SetKey("key")),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := tt.logger.getCtx()
			if ctx == nil {
				t.Error("getCtx returned nil")
			}
		})
	}
}

// =============================================================================
// 性能基准测试
// =============================================================================

func BenchmarkLog_Debug(b *testing.B) {
	logger := NewLogger(SetProject("bench"), SetModule("debug"))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		logger.Debug("benchmark debug message", i)
	}
}

func BenchmarkLog_Info(b *testing.B) {
	logger := NewLogger(SetProject("bench"), SetModule("info"))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		logger.Info("benchmark info message", i)
	}
}

func BenchmarkLog_Warn(b *testing.B) {
	logger := NewLogger(SetProject("bench"), SetModule("warn"))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		logger.Warn("benchmark warn message", i)
	}
}

func BenchmarkLog_Error(b *testing.B) {
	logger := NewLogger(SetProject("bench"), SetModule("error"))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		logger.Error("benchmark error message", i)
	}
}

func BenchmarkNewLogger(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		NewLogger(SetProject("bench"), SetModule("module"), SetGroup("group"), SetKey("key"))
	}
}

func BenchmarkGetCtx(b *testing.B) {
	logger := NewLogger(SetProject("bench"), SetModule("module"), SetGroup("group"), SetKey("key"))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		logger.getCtx()
	}
}

// =============================================================================
// 边界条件测试
// =============================================================================

func TestLog_EmptyMessages(t *testing.T) {
	logger := NewLogger()

	// Empty messages should not panic
	logger.Debug()
	logger.Info()
	logger.Warn()
	logger.Error()
}

func TestLog_NilValues(t *testing.T) {
	logger := NewLogger()

	// Nil values should not panic
	var nilVal interface{}
	logger.Debug(nilVal)
	logger.Info(nilVal)
	logger.Warn(nilVal)
	logger.Error(nilVal)
}

func TestLog_MixedTypes(t *testing.T) {
	logger := NewLogger()

	// Mixed types should not panic
	logger.Debug("string", 123, 45.67, true, nil, []int{1, 2, 3})
	logger.Info(map[string]int{"a": 1}, struct{ Name string }{"test"})
}

// =============================================================================
// 并发测试
// =============================================================================

func TestLog_Concurrency(t *testing.T) {
	logger := NewLogger(SetProject("concurrent"), SetModule("test"))

	done := make(chan bool)

	for i := 0; i < 10; i++ {
		go func(id int) {
			for j := 0; j < 10; j++ {
				logger.Debug("goroutine", id, "iteration", j)
				logger.Info("goroutine", id, "iteration", j)
				logger.Warn("goroutine", id, "iteration", j)
				logger.Error("goroutine", id, "iteration", j)
			}
			done <- true
		}(i)
	}

	// Wait for all goroutines to complete
	for i := 0; i < 10; i++ {
		<-done
	}
}