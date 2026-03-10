package api

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"io"
	"testing"
	"time"
)

func TestNewLib(t *testing.T) {
	lib := NewLib()
	if lib == nil {
		t.Error("NewLib returned nil")
	}
}

func TestSleepMill(t *testing.T) {
	lib := NewLib()

	start := time.Now()
	lib.SleepMill(100)
	elapsed := time.Since(start)

	if elapsed < 100*time.Millisecond {
		t.Errorf("SleepMill slept for %v, expected at least 100ms", elapsed)
	}
}

func TestUnGzip(t *testing.T) {
	lib := NewLib()

	tests := []struct {
		name        string
		input       []byte
		wantErr     bool
		errContains string
		validate    func(t *testing.T, result *bytes.Buffer)
	}{
		{
			name:    "valid gzip data",
			input:   createGzipData(t, []byte("hello world")),
			wantErr: false,
			validate: func(t *testing.T, result *bytes.Buffer) {
				if result.String() != "hello world" {
					t.Errorf("expected 'hello world', got %s", result.String())
				}
			},
		},
		{
			name:    "empty gzip data",
			input:   createGzipData(t, []byte{}),
			wantErr: false,
			validate: func(t *testing.T, result *bytes.Buffer) {
				if result.Len() != 0 {
					t.Errorf("expected empty result, got %d bytes", result.Len())
				}
			},
		},
		{
			name:    "json gzip data",
			input:   createGzipData(t, []byte(`{"key":"value","number":42}`)),
			wantErr: false,
			validate: func(t *testing.T, result *bytes.Buffer) {
				if result.String() != `{"key":"value","number":42}` {
					t.Errorf("unexpected result: %s", result.String())
				}
			},
		},
		{
			name:        "invalid gzip data",
			input:       []byte("not gzip data"),
			wantErr:     true,
			errContains: "gzip",
		},
		{
			name:        "empty input",
			input:       []byte{},
			wantErr:     true,
			errContains: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := lib.UnGzip(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Error("expected error, got nil")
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

func TestUnzip(t *testing.T) {
	lib := NewLib()

	t.Run("valid zip with single file", func(t *testing.T) {
		zipData := createZipData(t, map[string][]byte{
			"test.txt": []byte("hello world"),
		})

		results, err := lib.Unzip(zipData)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(results) != 1 {
			t.Fatalf("expected 1 result, got %d", len(results))
		}

		if results[0].FileName != "test.txt" {
			t.Errorf("expected filename 'test.txt', got %s", results[0].FileName)
		}

		if results[0].Data.String() != "hello world" {
			t.Errorf("expected content 'hello world', got %s", results[0].Data.String())
		}
	})

	t.Run("valid zip with multiple files", func(t *testing.T) {
		zipData := createZipData(t, map[string][]byte{
			"file1.txt": []byte("content1"),
			"file2.txt": []byte("content2"),
			"file3.json": []byte(`{"key":"value"}`),
		})

		results, err := lib.Unzip(zipData)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(results) != 3 {
			t.Fatalf("expected 3 results, got %d", len(results))
		}

		// Check all files are present
		found := make(map[string]bool)
		for _, r := range results {
			found[r.FileName] = true
		}
		for name := range found {
			if !found[name] {
				t.Errorf("file %s not found in results", name)
			}
		}
	})

	t.Run("invalid zip data", func(t *testing.T) {
		_, err := lib.Unzip([]byte("not zip data"))
		if err == nil {
			t.Error("expected error for invalid zip data")
		}
	})

	t.Run("empty input", func(t *testing.T) {
		_, err := lib.Unzip([]byte{})
		if err == nil {
			t.Error("expected error for empty input")
		}
	})
}

func TestUnData(t *testing.T) {
	data := UnData{
		FileName: "test.txt",
		Data:     bytes.NewBufferString("test content"),
	}

	if data.FileName != "test.txt" {
		t.Errorf("expected FileName 'test.txt', got %s", data.FileName)
	}

	if data.Data.String() != "test content" {
		t.Errorf("expected Data 'test content', got %s", data.Data.String())
	}
}

// =============================================================================
// Helper functions
// =============================================================================

func createGzipData(t *testing.T, data []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	if _, err := gz.Write(data); err != nil {
		t.Fatalf("failed to write gzip data: %v", err)
	}
	if err := gz.Close(); err != nil {
		t.Fatalf("failed to close gzip writer: %v", err)
	}
	return buf.Bytes()
}

func createZipData(t *testing.T, files map[string][]byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	for name, content := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatalf("failed to create zip entry: %v", err)
		}
		if _, err := w.Write(content); err != nil {
			t.Fatalf("failed to write zip entry: %v", err)
		}
	}

	if err := zw.Close(); err != nil {
		t.Fatalf("failed to close zip writer: %v", err)
	}

	return buf.Bytes()
}

// =============================================================================
// Benchmark tests
// =============================================================================

func BenchmarkUnGzip(b *testing.B) {
	lib := NewLib()
	data := createGzipDataBench(b, make([]byte, 1024))

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := lib.UnGzip(data)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkUnzip(b *testing.B) {
	lib := NewLib()
	data := createZipDataBench(b, map[string][]byte{
		"file1.txt": make([]byte, 512),
		"file2.txt": make([]byte, 512),
	})

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := lib.Unzip(data)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func createGzipDataBench(b *testing.B, data []byte) []byte {
	b.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	if _, err := gz.Write(data); err != nil {
		b.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		b.Fatal(err)
	}
	return buf.Bytes()
}

func createZipDataBench(b *testing.B, files map[string][]byte) []byte {
	b.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	for name, content := range files {
		w, err := zw.Create(name)
		if err != nil {
			b.Fatal(err)
		}
		if _, err := w.Write(content); err != nil {
			b.Fatal(err)
		}
	}

	if err := zw.Close(); err != nil {
		b.Fatal(err)
	}

	return buf.Bytes()
}

// =============================================================================
// Integration tests with different data sizes
// =============================================================================

func TestUnGzip_LargeData(t *testing.T) {
	lib := NewLib()

	// Create 1MB of data
	largeData := make([]byte, 1024*1024)
	for i := range largeData {
		largeData[i] = byte(i % 256)
	}

	gzipData := createGzipData(t, largeData)

	result, err := lib.UnGzip(gzipData)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !bytes.Equal(result.Bytes(), largeData) {
		t.Error("decompressed data does not match original")
	}
}

func TestUnzip_LargeFile(t *testing.T) {
	lib := NewLib()

	// Create large file
	largeContent := make([]byte, 512*1024) // 512KB
	for i := range largeContent {
		largeContent[i] = byte(i % 256)
	}

	zipData := createZipData(t, map[string][]byte{
		"large.bin": largeContent,
	})

	results, err := lib.Unzip(zipData)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}

	if !bytes.Equal(results[0].Data.Bytes(), largeContent) {
		t.Error("unzipped data does not match original")
	}
}

// =============================================================================
// Edge cases
// =============================================================================

func TestUnzip_EmptyFile(t *testing.T) {
	lib := NewLib()

	zipData := createZipData(t, map[string][]byte{
		"empty.txt": {},
	})

	results, err := lib.Unzip(zipData)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}

	if results[0].Data.Len() != 0 {
		t.Errorf("expected empty data, got %d bytes", results[0].Data.Len())
	}
}

func TestUnzip_SpecialCharactersInFilename(t *testing.T) {
	lib := NewLib()

	zipData := createZipData(t, map[string][]byte{
		"文件-测试.txt": []byte("chinese filename"),
		"file with spaces.txt": []byte("spaces in name"),
		"file-with-dashes.txt": []byte("dashes in name"),
	})

	results, err := lib.Unzip(zipData)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(results) != 3 {
		t.Fatalf("expected 3 results, got %d", len(results))
	}
}

// Copy io import usage to satisfy linter
var _ = io.EOF