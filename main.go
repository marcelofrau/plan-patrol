package main

import (
	_ "embed"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
	"syscall"
	"unsafe"

	"github.com/getlantern/systray"
)

//go:embed icones/app_icon.ico
var appIcon []byte

var version = "dev"

type PowerPlan struct {
	GUID string
	Name string
}

func main() {
	systray.Run(onReady, onExit)
}

func onReady() {
	systray.SetIcon(appIcon)
	systray.SetTitle("PlanPatrol")

	plans := getPowerPlans()
	activeGUID := getActivePlan()

	activeName := ""
	for _, p := range plans {
		if p.GUID == activeGUID {
			activeName = p.Name
			break
		}
	}
	if activeName == "" {
		activeName = "Unknown"
	}
	systray.SetTooltip("PlanPatrol - " + activeName)

	var items []*systray.MenuItem
	planSelected := make(chan int)

	for i, plan := range plans {
		item := systray.AddMenuItemCheckbox(plan.Name, fmt.Sprintf("Switch to %s power plan", plan.Name), plan.GUID == activeGUID)
		items = append(items, item)

		idx := i
		go func() {
			for range items[idx].ClickedCh {
				planSelected <- idx
			}
		}()
	}

	if len(plans) == 0 {
		noPlan := systray.AddMenuItem("No power plans found", "")
		noPlan.Disable()
	}

	systray.AddSeparator()
	aboutItem := systray.AddMenuItem("About PlanPatrol", "About this application")
	quitItem := systray.AddMenuItem("Quit", "Quit PlanPatrol")

	go func() {
		for {
			select {
			case i := <-planSelected:
				for j := range items {
					if j == i {
						items[j].Check()
					} else {
						items[j].Uncheck()
					}
				}
				if err := setActivePlan(plans[i].GUID); err != nil {
					items[i].Uncheck()
					for _, plan := range plans {
						if plan.GUID == getActivePlan() {
							for j, item := range items {
								if plans[j].GUID == plan.GUID {
									item.Check()
								}
							}
						}
					}
					showError("Failed to switch power plan.\nTry running as Administrator.")
				} else {
					planName := plans[i].Name
					systray.SetTooltip("PlanPatrol - " + planName)
				}
			case <-aboutItem.ClickedCh:
				showAbout()
			case <-quitItem.ClickedCh:
				systray.Quit()
				return
			}
		}
	}()
}

func onExit() {}

func getPowerPlans() []PowerPlan {
	out, err := hiddenCmd("powercfg", "/list").Output()
	if err != nil {
		return nil
	}

	re := regexp.MustCompile(`Power Scheme GUID: ([0-9a-f\-]+) +\((.*?)\)`)
	lines := strings.Split(string(out), "\n")
	var plans []PowerPlan

	for _, line := range lines {
		matches := re.FindStringSubmatch(line)
		if len(matches) == 3 {
			plans = append(plans, PowerPlan{
				GUID: matches[1],
				Name: matches[2],
			})
		}
	}
	return plans
}

func getActivePlan() string {
	out, err := hiddenCmd("powercfg", "/getactivescheme").Output()
	if err != nil {
		return ""
	}

	re := regexp.MustCompile(`Power Scheme GUID: ([0-9a-f\-]+)`)
	matches := re.FindStringSubmatch(string(out))
	if len(matches) == 2 {
		return matches[1]
	}
	return ""
}

func setActivePlan(guid string) error {
	return hiddenCmd("powercfg", "/setactive", guid).Run()
}

func hiddenCmd(name string, args ...string) *exec.Cmd {
	cmd := exec.Command(name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd
}

func showAbout() {
	msg := fmt.Sprintf("PlanPatrol %s\n\nA lightweight Windows system tray utility\nfor managing power plans.\n\nBuilt with Go.", version)

	user32 := syscall.NewLazyDLL("user32.dll")
	proc := user32.NewProc("MessageBoxW")
	proc.Call(
		0,
		uintptr(unsafe.Pointer(syscall.StringToUTF16Ptr(msg))),
		uintptr(unsafe.Pointer(syscall.StringToUTF16Ptr("About PlanPatrol"))),
		0x40,
	)
}

func showError(msg string) {
	messageBox("PlanPatrol", msg)
}

func messageBox(title, message string) {
	user32 := syscall.NewLazyDLL("user32.dll")
	proc := user32.NewProc("MessageBoxW")
	proc.Call(
		0,
		uintptr(unsafe.Pointer(syscall.StringToUTF16Ptr(message))),
		uintptr(unsafe.Pointer(syscall.StringToUTF16Ptr(title))),
		0,
	)
}
