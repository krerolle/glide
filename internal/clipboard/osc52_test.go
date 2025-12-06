//go:build tests

package clipboard

import (
	"bytes"
	"encoding/base64"
	"testing"
)

func TestOSC52Copy(t *testing.T) {
	var buf bytes.Buffer
	writer := NewOSC52Writer(&buf)

	text := "Hello, World!"
	err := writer.Copy(text)
	if err != nil {
		t.Fatalf("Copy failed: %v", err)
	}

	expected := "\x1b]52;c;" + base64.StdEncoding.EncodeToString([]byte(text)) + "\x1b\\"
	if buf.String() != expected {
		t.Errorf("Unexpected output:\ngot:  %q\nwant: %q", buf.String(), expected)
	}
}

func TestOSC52CopyPrimary(t *testing.T) {
	var buf bytes.Buffer
	writer := NewOSC52Writer(&buf)

	text := "Test Primary"
	err := writer.CopyPrimary(text)
	if err != nil {
		t.Fatalf("CopyPrimary failed: %v", err)
	}

	expected := "\x1b]52;p;" + base64.StdEncoding.EncodeToString([]byte(text)) + "\x1b\\"
	if buf.String() != expected {
		t.Errorf("Unexpected output:\ngot:  %q\nwant: %q", buf.String(), expected)
	}
}

func TestOSC52CopyBoth(t *testing.T) {
	var buf bytes.Buffer
	writer := NewOSC52Writer(&buf)

	text := "Both selections"
	err := writer.CopyBoth(text)
	if err != nil {
		t.Fatalf("CopyBoth failed: %v", err)
	}

	expected := "\x1b]52;pc;" + base64.StdEncoding.EncodeToString([]byte(text)) + "\x1b\\"
	if buf.String() != expected {
		t.Errorf("Unexpected output:\ngot:  %q\nwant: %q", buf.String(), expected)
	}
}

func TestOSC52Clear(t *testing.T) {
	var buf bytes.Buffer
	writer := NewOSC52Writer(&buf)

	err := writer.Clear()
	if err != nil {
		t.Fatalf("Clear failed: %v", err)
	}

	expected := "\x1b]52;c;\x1b\\"
	if buf.String() != expected {
		t.Errorf("Unexpected output:\ngot:  %q\nwant: %q", buf.String(), expected)
	}
}

func TestOSC52EmptyText(t *testing.T) {
	var buf bytes.Buffer
	writer := NewOSC52Writer(&buf)

	err := writer.Copy("")
	if err != nil {
		t.Fatalf("Copy empty failed: %v", err)
	}

	expected := "\x1b]52;c;" + base64.StdEncoding.EncodeToString([]byte("")) + "\x1b\\"
	if buf.String() != expected {
		t.Errorf("Unexpected output:\ngot:  %q\nwant: %q", buf.String(), expected)
	}
}

func TestOSC52Unicode(t *testing.T) {
	var buf bytes.Buffer
	writer := NewOSC52Writer(&buf)

	text := "你好世界 🌍"
	err := writer.Copy(text)
	if err != nil {
		t.Fatalf("Copy unicode failed: %v", err)
	}

	expected := "\x1b]52;c;" + base64.StdEncoding.EncodeToString([]byte(text)) + "\x1b\\"
	if buf.String() != expected {
		t.Errorf("Unexpected output:\ngot:  %q\nwant: %q", buf.String(), expected)
	}
}
