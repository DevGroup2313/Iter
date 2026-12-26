// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

// Package setup puts Iter's two services on a computer, and takes them off again. The installer calls it, as an administrator.
package setup

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"golang.org/x/sys/windows/svc/mgr"
	"golang.zx2c4.com/wireguard/windows/driver"

	"iter/windows/internal/machine"
)

// People signed in may see the service and start it, no more. Only administrators and the computer itself may stop or change it.
const mayStart = "D:(A;;CCLCSWRPWPDTLOCRRC;;;SY)(A;;CCDCLCSWRPWPDTLOCRSDRCWDWO;;;BA)(A;;CCLCSWRPLOCRRC;;;IU)(A;;CCLCSWLOCRRC;;;SU)"

func put(m *mgr.Mgr, name, exe, role string, c mgr.Config) (*mgr.Service, error) {
	c.ServiceType = windows.SERVICE_WIN32_OWN_PROCESS
	c.ErrorControl = mgr.ErrorNormal
	c.SidType = windows.SERVICE_SID_TYPE_UNRESTRICTED
	c.BinaryPathName = windows.EscapeArg(exe) + " " + role
	s, err := m.OpenService(name)
	if err != nil {
		return m.CreateService(name, exe, c, role)
	}
	if err := s.UpdateConfig(c); err != nil {
		_ = s.Close()
		return nil, err
	}
	return s, nil
}

// Install puts the services in place and starts the first. about is what Windows' own list of services says of it.
func Install(exe, about string) error {
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()
	if err := Stop(); err != nil {
		return err
	}
	t, err := put(m, machine.Tunnel, exe, "/tunnel", mgr.Config{StartType: mgr.StartManual, DisplayName: "Iter: tunnel", Description: about, Dependencies: []string{"Nsi", "TcpIp"}})
	if err != nil {
		return err
	}
	_ = t.Close()
	s, err := put(m, machine.Service, exe, "/service", mgr.Config{StartType: mgr.StartAutomatic, DisplayName: "Iter", Description: about, Dependencies: []string{"BFE", "Nsi", "TcpIp"}})
	if err != nil {
		return err
	}
	defer s.Close()
	sd, err := windows.SecurityDescriptorFromString(mayStart)
	if err != nil {
		return err
	}
	dacl, _, err := sd.DACL()
	if err != nil {
		return err
	}
	if err := windows.SetSecurityInfo(s.Handle, windows.SE_SERVICE, windows.DACL_SECURITY_INFORMATION, nil, nil, dacl, nil); err != nil {
		return err
	}
	again := []mgr.RecoveryAction{{Type: mgr.ServiceRestart, Delay: time.Second}, {Type: mgr.ServiceRestart, Delay: 5 * time.Second}, {Type: mgr.ServiceRestart, Delay: 20 * time.Second}}
	if err := s.SetRecoveryActions(again, 86400); err != nil {
		return err
	}
	return s.Start()
}

// Stop ends both services, and with them the tunnel.
func Stop() error {
	return errors.Join(machine.Stop(machine.Service, 25*time.Second), machine.Stop(machine.Tunnel, 12*time.Second))
}

// Uninstall takes away the services, the driver if no other program uses it, and everything Iter kept.
func Uninstall(dir string) error {
	err := Stop()
	m, e := mgr.Connect()
	if e != nil {
		return errors.Join(err, e)
	}
	defer m.Disconnect()
	for _, name := range []string{machine.Service, machine.Tunnel} {
		s, e := m.OpenService(name)
		if e != nil {
			continue
		}
		err = errors.Join(err, s.Delete())
		_ = s.Close()
	}
	_ = driver.Uninstall() // Windows says no while another program uses it, and that is as it should be
	people()
	return errors.Join(err, os.RemoveAll(filepath.Join(dir, "Data")))
}

// people takes away what the window kept for each person of this computer: its place, its look, its language, the last country chosen.
// A person's folder is theirs to arrange, so nothing is followed out of it.
func people() {
	list, err := registry.OpenKey(registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\Windows NT\CurrentVersion\ProfileList`, registry.ENUMERATE_SUB_KEYS)
	if err != nil {
		return
	}
	defer list.Close()
	who, _ := list.ReadSubKeyNames(-1)
	for _, sid := range who {
		if !strings.HasPrefix(sid, "S-1-5-21-") && !strings.HasPrefix(sid, "S-1-12-1-") {
			continue
		}
		if k, err := registry.OpenKey(registry.USERS, sid+`\Software\Microsoft\Windows\CurrentVersion\Run`, registry.SET_VALUE); err == nil {
			_ = k.DeleteValue("Iter")
			_ = k.Close()
		}
		_ = registry.DeleteKey(registry.USERS, sid+`\Software\Iter`)
		k, err := registry.OpenKey(list, sid, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		home, _, err := k.GetStringValue("ProfileImagePath")
		_ = k.Close()
		if err != nil {
			continue
		}
		if home, err = registry.ExpandString(home); err != nil {
			continue
		}
		if root, err := os.OpenRoot(home); err == nil {
			for range 24 { // Microsoft's view takes a moment to let go of its files
				if err := root.RemoveAll(`AppData\Local\Iter`); err == nil {
					break
				}
				time.Sleep(250 * time.Millisecond)
			}
			_ = root.Close()
		}
	}
}
