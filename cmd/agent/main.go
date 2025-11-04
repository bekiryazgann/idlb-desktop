//go:build windows

package main

import (
	"log"
	"os"
	"os/exec"
	"sync/atomic"
	"time"

	intsvc "github.com/bekiryazgann/idlb/internal/service"
	"github.com/bekiryazgann/idlb/internal/wallpaper"

	"github.com/bekiryazgann/idlb/internal/db"
	"github.com/bekiryazgann/idlb/internal/license"
	"golang.org/x/sys/windows/svc"
)

const (
	svcName        = "IDLBAgentService"
	svcDisplay     = "IDLB Agent License Service"
	svcDescription = "Periodically validates license and maintains state."
)

func lifeLoop() {
	license.Control()
	wallpaper.Control()
}

type idlbService struct{}

var running atomic.Bool

func (s *idlbService) Execute(args []string, r <-chan svc.ChangeRequest, ch chan<- svc.Status) (bool, uint32) {
	const accepts = svc.AcceptStop | svc.AcceptShutdown
	ch <- svc.Status{State: svc.StartPending}

	if _, err := db.Open(); err != nil {
		log.Printf("db open error: %v", err)
		return false, 1
	}
	defer db.Close()

	running.Store(true)

	exec.Command("C:\\Program Files\\IDLB\\idlb-tray.exe")

	done := make(chan struct{})
	go func() {
		defer close(done)
		for running.Load() {
			lifeLoop()
		}
	}()

	ch <- svc.Status{State: svc.Running, Accepts: accepts}

	// Stop/Shutdown bekle
	for {
		select {
		case c := <-r:
			switch c.Cmd {
			case svc.Interrogate:
				ch <- svc.Status{State: svc.Running, Accepts: accepts}
			case svc.Stop, svc.Shutdown:
				ch <- svc.Status{State: svc.StopPending}
				running.Store(false)

				select {
				case <-done:
				case <-time.After(2 * time.Second):
				}
				return false, 0
			}
		}
	}
}

func main() {
	// CLI: install/uninstall/start/stop
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "install":
			exe, _ := os.Executable()
			if err := intsvc.Install(svcName, svcDisplay, svcDescription, exe, true /* delayed-auto */); err != nil {
				log.Fatal(err)
			}
			log.Println("installed")
			return
		case "uninstall":
			if err := intsvc.Uninstall(svcName); err != nil {
				log.Fatal(err)
			}
			log.Println("uninstalled")
			return
		case "start":
			if err := intsvc.Start(svcName); err != nil {
				log.Fatal(err)
			}
			log.Println("started")
			return
		case "stop":
			if err := intsvc.Stop(svcName); err != nil {
				log.Fatal(err)
			}
			log.Println("stopped")
			return
		case "recovery":
			if err := intsvc.EnsureRecoveryDefaults(svcName); err != nil {
				log.Fatal(err)
			}
			log.Println("recovery updated")
			return
		}
	}

	if err := intsvc.Run(svcName, &idlbService{}); err != nil {
		log.Fatal(err)
	}
}
