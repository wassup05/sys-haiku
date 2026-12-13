//go:build haiku

package unix_test

import (
	"testing"

	"os"
	"golang.org/x/sys/unix"
)

func TestIsComputerOn(t *testing.T) {
    n, err := unix.IsComputerOn()

    if err != nil || n != 1 {
        t.Fatalf("Computer is not running?: %v\n", err)
    }
}

func TestShutdown(t *testing.T) {
 	t.Skip("SKIP")
    err := unix.Shutdown()

    if err != nil {
        t.Fatal(err)
    }
}

func TestIoctlGetWinSize(t *testing.T){
	ws, err := unix.IoctlGetWinsize(0, unix.TIOCGWINSZ)

	if err != nil {
		t.Fatal(err)
	}

	t.Log(ws.Row, ws.Col)
}

func TestKill(t *testing.T){
	t.Skip("SKIP")
	err := unix.Kill(41, unix.SIGKILL)

	if err != nil {
		t.Fatalf("Could not kill process: %v\n", err)
	}
}

func TestRead(t *testing.T){
	const fileName = "test.txt"
	f, err := os.Create("test.txt") 

	if err != nil {
		t.Fatalf("Could not open file: %s because %v\n", fileName, err)
	}

	const s = "Hello, World!"
	_, err = f.Write([]byte(s))

	if err != nil {
		t.Fatalf("Could not write %s to file %s\n because %v", s, fileName, err)
	}

	_, err = f.Seek(0, 0)

	if err != nil {
		t.Fatalf("Could not rewind the file %s because %v", fileName, err)
	}

	p := make([]byte, len(s) + 1)

	n, err := unix.Read(int(f.Fd()), p)

	if err != nil || n != len(s) {
		t.Fatalf("Could not read bytes from file: %s because %v, n = %d", fileName, err, n)
	}
}
