package main

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"urca/internal/autostart"
)

func (a app) autostart(args []string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	switch {
	case len(args) == 1 && args[0] == "on":
		return a.enableAutostart(home)
	case len(args) == 1 && args[0] == "off":
		if err := autostart.Disable(home); err != nil {
			return err
		}
		fmt.Println("Urca is stopped and will not start at login. Sessions keep running.")
		return nil
	}
	return errors.New("use: urca autostart on|off")
}

func (a app) enableAutostart(home string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	shell := cmp.Or(os.Getenv("SHELL"), "/bin/zsh")
	path, err := autostart.LoginPath(home, os.Getenv("USER"), shell)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(a.paths.State, 0o700); err != nil {
		return err
	}
	service := autostart.Service{
		Program: exe,
		Args:    []string{"serve"},
		LogFile: filepath.Join(a.paths.State, "server.log"),
		// Without a UTF-8 language tmux replaces every special character.
		Env: map[string]string{"PATH": path, "SHELL": shell, "LANG": cmp.Or(os.Getenv("LANG"), "en_US.UTF-8")},
	}
	if err := autostart.Enable(home, service); err != nil {
		return err
	}
	fmt.Println("Urca is running and will start at login. Turn it off with: urca autostart off")
	return nil
}
