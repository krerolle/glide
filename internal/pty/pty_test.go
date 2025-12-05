//go:build tests

package pty

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSpawner_Spawn(t *testing.T) {
	if os.Getenv("CI") != "" {
		t.Skip("Skipping PTY test in CI environment")
	}

	spawner := NewSpawner()
	cwd, err := os.Getwd()
	require.NoError(t, err)

	ptmx, closer, err := spawner.Spawn("/bin/sh", cwd)
	require.NoError(t, err)
	require.NotNil(t, ptmx)
	require.NotNil(t, closer)

	defer closer.Close()

	assert.NotNil(t, ptmx.Fd())
}

func TestSpawner_Resize(t *testing.T) {
	if os.Getenv("CI") != "" {
		t.Skip("Skipping PTY test in CI environment")
	}

	spawner := NewSpawner()
	cwd, err := os.Getwd()
	require.NoError(t, err)

	ptmx, closer, err := spawner.Spawn("/bin/sh", cwd)
	require.NoError(t, err)
	defer closer.Close()

	err = spawner.Resize(ptmx, 120, 40)
	assert.NoError(t, err)
}

func TestSpawner_Spawn_InvalidShell(t *testing.T) {
	spawner := NewSpawner()
	cwd, err := os.Getwd()
	require.NoError(t, err)

	_, _, err = spawner.Spawn("/nonexistent/shell", cwd)
	assert.Error(t, err)
}

func TestShell_WriteRead(t *testing.T) {
	if os.Getenv("CI") != "" {
		t.Skip("Skipping PTY test in CI environment")
	}

	spawner := NewSpawner()
	cwd, err := os.Getwd()
	require.NoError(t, err)

	shell, err := NewShell(spawner, "/bin/sh", cwd)
	require.NoError(t, err)
	defer shell.Close()

	_, err = shell.Write([]byte("echo hello\n"))
	assert.NoError(t, err)

	time.Sleep(100 * time.Millisecond)

	assert.True(t, shell.Running())
}

func TestShell_Close(t *testing.T) {
	if os.Getenv("CI") != "" {
		t.Skip("Skipping PTY test in CI environment")
	}

	spawner := NewSpawner()
	cwd, err := os.Getwd()
	require.NoError(t, err)

	shell, err := NewShell(spawner, "/bin/sh", cwd)
	require.NoError(t, err)

	err = shell.Close()
	assert.NoError(t, err)

	assert.False(t, shell.Running())
}

func TestShell_Resize(t *testing.T) {
	if os.Getenv("CI") != "" {
		t.Skip("Skipping PTY test in CI environment")
	}

	spawner := NewSpawner()
	cwd, err := os.Getwd()
	require.NoError(t, err)

	shell, err := NewShell(spawner, "/bin/sh", cwd)
	require.NoError(t, err)
	defer shell.Close()

	err = shell.Resize(100, 50)
	assert.NoError(t, err)
}

func TestShell_PTY(t *testing.T) {
	if os.Getenv("CI") != "" {
		t.Skip("Skipping PTY test in CI environment")
	}

	spawner := NewSpawner()
	cwd, err := os.Getwd()
	require.NoError(t, err)

	shell, err := NewShell(spawner, "/bin/sh", cwd)
	require.NoError(t, err)
	defer shell.Close()

	assert.NotNil(t, shell.PTY())
}
