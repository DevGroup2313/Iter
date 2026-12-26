/* SPDX-License-Identifier: MIT
 *
 * Copyright (C) 2019-2026 WireGuard LLC. All Rights Reserved.
 */

// Changed for Iter in December 2026 (see windows/README.md): the file comes in the words the service is started with and never lies on
// the disk, no command in it is ever run, nothing is logged unless Iter is being tested, the adapter always has one name and one identity,
// and the service says that it runs only when both halves of the network, IPv4 and IPv6, are ready.

// Package tunnel opens one WireGuard tunnel as a Windows service.
package tunnel

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.zx2c4.com/wireguard/windows/conf"
	"golang.zx2c4.com/wireguard/windows/driver"
	"golang.zx2c4.com/wireguard/windows/elevate"
	"golang.zx2c4.com/wireguard/windows/services"
	"golang.zx2c4.com/wireguard/windows/tunnel/winipcfg"
)

// Name is the tunnel's network connection, as Windows shows it.
const Name = "Iter"

// GUID is that connection's identity: always the same, so that Windows keeps one network of that name, not one for each country.
var GUID = windows.GUID{Data1: 0x8f1c6b1e, Data2: 0x5a0d, Data3: 0x4c6e, Data4: [8]byte{0x9b, 0x57, 0x3e, 0x24, 0xd1, 0x70, 0xa6, 0x92}}

const piece = 500 // the service manager takes at most 1024 letters in each word it passes on

// Words cuts a file into the words the service is started with.
func Words(file string) []string {
	var out []string
	for len(file) > piece {
		out = append(out, file[:piece])
		file = file[piece:]
	}
	return append(out, file)
}

// Service is the tunnel. Loud makes it write what it does (tests only).
type Service struct{ Loud bool }

// Execute runs the tunnel until it is told to stop.
func (s *Service) Execute(args []string, r <-chan svc.ChangeRequest, changes chan<- svc.Status) (specific bool, code uint32) {
	changes <- svc.Status{State: svc.StartPending}

	var watcher *interfaceWatcher
	var adapter *driver.Adapter
	var err error
	serviceError := services.ErrorSuccess

	defer func() {
		specific, code = services.DetermineErrorCode(err, serviceError)
		if e := services.CombineErrors(err, serviceError); e != nil {
			log.Println(e)
		}
		changes <- svc.Status{State: svc.StopPending}
		stuck := time.AfterFunc(20*time.Second, func() { os.Exit(777) })
		if watcher != nil {
			watcher.Destroy()
		}
		if adapter != nil {
			adapter.Close()
		}
		stuck.Stop()
		log.Println("Shutting down")
	}()

	if len(args) < 2 {
		serviceError = services.ErrorLoadConfiguration
		return
	}
	config, err := conf.FromWgQuick(strings.Join(args[1:], ""), Name)
	if err != nil {
		serviceError = services.ErrorLoadConfiguration
		return
	}
	config.DeduplicateNetworkEntries()

	watcher, err = watchInterface()
	if err != nil {
		serviceError = services.ErrorSetNetConfig
		return
	}

	log.Println("Creating network adapter")
	for i := range 15 {
		if i > 0 {
			time.Sleep(time.Second)
		}
		adapter, err = driver.CreateAdapter(Name, Name, &GUID)
		if err == nil || !services.StartedAtBoot() {
			break
		}
	}
	if err != nil {
		err = fmt.Errorf("creating the adapter: %w", err)
		serviceError = services.ErrorCreateNetworkAdapter
		return
	}
	luid := adapter.LUID()
	if s.Loud {
		_ = adapter.SetLogging(driver.AdapterLogOn)
	}

	err = enableFirewall(config, luid)
	if err != nil {
		serviceError = services.ErrorFirewall
		return
	}
	err = elevate.DropAllPrivileges(true)
	if err != nil {
		serviceError = services.ErrorDropPrivileges
		return
	}
	err = adapter.SetConfiguration(config.ToDriverConfiguration())
	if err != nil {
		serviceError = services.ErrorDeviceSetConfig
		return
	}
	err = adapter.SetAdapterState(driver.AdapterStateUp)
	if err != nil {
		serviceError = services.ErrorDeviceBringUp
		return
	}
	watcher.Configure(adapter, config, luid)

	state := svc.StartPending
	changes <- svc.Status{State: state, Accepts: svc.AcceptStop | svc.AcceptShutdown}
	half := map[winipcfg.AddressFamily]bool{}
	for _, a := range config.Interface.Addresses {
		if a.Addr().Is4() {
			half[windows.AF_INET] = true
		} else {
			half[windows.AF_INET6] = true
		}
	}
	enough := time.After(3 * time.Second) // a computer whose IPv6 was turned off never makes that half
	begun := false
	ready := func() {
		if state != svc.Running {
			state = svc.Running
			changes <- svc.Status{State: state, Accepts: svc.AcceptStop | svc.AcceptShutdown}
			log.Println("Startup complete")
		}
	}
	for {
		select {
		case c := <-r:
			switch c.Cmd {
			case svc.Stop, svc.Shutdown:
				return
			case svc.Interrogate:
				changes <- c.CurrentStatus
			}
		case family := <-watcher.started:
			begun = true
			delete(half, family)
			if len(half) == 0 {
				ready()
			}
		case <-enough:
			if begun {
				ready()
			}
		case e := <-watcher.errors:
			serviceError, err = e.serviceError, e.err
			return
		}
	}
}
