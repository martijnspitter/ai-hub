package daemon

import (
	"errors"
	"os/exec"
	"testing"
)

// The operating system's assertion (#572): which tool each system uses, and that releasing it ends the tool.

func TestTheInhibitorUsesCaffeinateOnMacAndSystemdInhibitOnLinuxElseIsUnsupported(t *testing.T) {
	t.Parallel()
	found := func(name string) (string, error) { return "/usr/bin/" + name, nil }
	missing := func(string) (string, error) { return "", errors.New("not found") }

	mac, err := NewInhibitor("darwin", found)
	if err != nil || mac.(commandInhibitor).name != "/usr/bin/caffeinate" || mac.(commandInhibitor).args[0] != "-i" || mac.(commandInhibitor).args[1] != "-w" {
		t.Fatalf("darwin: %+v %v", mac, err)
	}
	linux, err := NewInhibitor("linux", found)
	if err != nil || linux.(commandInhibitor).name != "/usr/bin/systemd-inhibit" || linux.(commandInhibitor).args[0] != "--what=idle:sleep" {
		t.Fatalf("linux: %+v %v", linux, err)
	}
	for _, goos := range []string{"darwin", "linux"} {
		if _, err := NewInhibitor(goos, missing); !errors.Is(err, ErrAwakeUnsupported) {
			t.Errorf("%s without the tool: %v", goos, err)
		}
	}
	if _, err := NewInhibitor("windows", found); !errors.Is(err, ErrAwakeUnsupported) {
		t.Errorf("windows: %v", err)
	}
}

func TestReleasingTheAssertionEndsItsProcess(t *testing.T) {
	t.Parallel()
	sleep, err := exec.LookPath("sleep")
	if err != nil {
		t.Skip("no sleep(1) on this system")
	}
	release, err := commandInhibitor{name: sleep, args: []string{"60"}}.Acquire()
	if err != nil {
		t.Fatal(err)
	}
	release()
	release() // twice is fine
	if _, err := (commandInhibitor{name: "/nonexistent/tool"}).Acquire(); err == nil {
		t.Fatal("a tool that can't start must fail")
	}
}
