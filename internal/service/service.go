//go:build windows

package svc

import (
	"errors"
	"fmt"
	"os"
	"os/exec"

	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

// Handler, svc.Execute imzası ile uyumlu olmalı.
type Handler interface {
	Execute(args []string, r <-chan svc.ChangeRequest, s chan<- svc.Status) (bool, uint32)
}

// Run: Servis olarak ya da konsolda (debug) çalıştır.
func Run(name string, h Handler) error {
	isSvc, err := svc.IsWindowsService()
	if err != nil {
		return err
	}
	if isSvc {
		return svc.Run(name, h)
	}
	// Konsol debug: basitçe handler'ı çalıştır (CTRL+C ile kesersin; basitlik için sinyal dinlemedik)
	_, code := h.Execute(os.Args, make(chan svc.ChangeRequest), make(chan svc.Status))
	if code != 0 {
		return fmt.Errorf("handler exited with code=%d", code)
	}
	return nil
}

func Install(name, display, description, exePath string, automaticDelayed bool, args ...string) error {
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()

	if s, err := m.OpenService(name); err == nil {
		s.Close()
		return fmt.Errorf("service %q already exists", name)
	}

	cfg := mgr.Config{
		DisplayName: display,
		StartType:   mgr.StartAutomatic,
		Description: description,
	}
	s, err := m.CreateService(name, exePath, cfg, args...)
	if err != nil {
		return err
	}
	defer s.Close()

	// Kurtarma (çökünce yeniden başlat)
	if err := EnsureRecoveryDefaults(name); err != nil {
		return fmt.Errorf("set recovery failed: %w", err)
	}
	// Delayed-auto istenirse
	if automaticDelayed {
		if err := setDelayedAuto(name, true); err != nil {
			return fmt.Errorf("set delayed-auto failed: %w", err)
		}
	}
	return nil
}

// Uninstall: servisi kaldırır.
func Uninstall(name string) error {
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()

	s, err := m.OpenService(name)
	if err != nil {
		return fmt.Errorf("service %q not found", name)
	}
	defer s.Close()
	return s.Delete()
}

// Start: servisi başlatır.
func Start(name string) error {
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()
	s, err := m.OpenService(name)
	if err != nil {
		return err
	}
	defer s.Close()
	return s.Start()
}

// Stop: servisi durdurur.
func Stop(name string) error {
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()
	s, err := m.OpenService(name)
	if err != nil {
		return err
	}
	defer s.Close()
	_, err = s.Control(svc.Stop)
	return err
}

// EnsureRecoveryDefaults: 1 gün reset, 3 hata için 5 sn sonra restart.
func EnsureRecoveryDefaults(name string) error {
	// sc.exe syntax’ındaki boşluklara dikkat: "start=" ve değer arasında boşluk istenir.
	cmds := [][]string{
		{"sc.exe", "failure", name, "reset=", "86400", "actions=", "restart/5000/restart/5000/restart/5000"},
		{"sc.exe", "failureflag", name, "1"},
	}
	for _, c := range cmds {
		if len(c) == 0 {
			continue
		}
		if err := runCmd(c[0], c[1:]...); err != nil {
			return err
		}
	}
	return nil
}

func runCmd(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return errors.New(err.Error())
	}
	return nil
}

func setDelayedAuto(name string, delayed bool) error {
	mode := "auto"
	if delayed {
		mode = "delayed-auto"
	}
	return runCmd("sc.exe", "config", name, "start=", mode)
}

func run(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		// ExitError ise zaten stderr’e yazılmıştır
		return errors.New(err.Error())
	}
	return nil
}
