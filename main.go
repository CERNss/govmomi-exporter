package main

import (
	"context"
	"fmt"
	"github.com/vmware/govmomi"
	"github.com/vmware/govmomi/find"
	"github.com/vmware/govmomi/vim25/types"
	"log"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
)

const (
	EsxiIP       = "192.168.10.10"
	EsxiUser     = "root"
	EsxiPassword = "test"
	VMName       = "Ubuntu"
	ExportPath   = "./output"
	TargetCPU    = 2
	TargetMem    = 8192
)

func main() {
	ctx := context.Background()
	u, _ := url.Parse("https://" + EsxiIP)
	u.User = url.UserPassword(EsxiUser, EsxiPassword)
	c, err := govmomi.NewClient(ctx, u, true)
	if err != nil {
		log.Fatalf("%s", err)
	}
	defer func(c *govmomi.Client, ctx context.Context) {
		err := c.Logout(ctx)
		if err != nil {
			log.Fatalf("%s", err)
		}
	}(c, ctx)

	finder := find.NewFinder(c.Client, true)
	vm, err := finder.VirtualMachine(ctx, VMName)
	if err != nil {
		log.Fatalf("%s", err)
	}

	fmt.Println("True")

	state, err := vm.PowerState(ctx)
	if err != nil {
		log.Fatalf("%s", err)
	}

	if state == types.VirtualMachinePowerStatePoweredOn {
		task, err := vm.PowerOff(ctx)
		if err != nil {
			log.Fatalf("%s", err)
		}

		if err := task.Wait(ctx); err != nil {
			log.Fatalf("%s", err)
		}
	}
	spec := types.VirtualMachineConfigSpec{
		NumCPUs:  TargetCPU,
		MemoryMB: TargetMem,
	}

	task, err := vm.Reconfigure(ctx, spec)
	if err != nil {
		log.Fatalf("%s", err)
	}
	if err := task.Wait(ctx); err != nil {
		log.Fatalf("%s", err)
	}

	if _, err := os.Stat(ExportPath); os.IsNotExist(err) {
		err := os.Mkdir(ExportPath, 0755)
		if err != nil {
			log.Fatalf("%s", err)
		}
	}

	if err := runOvftoolExport(); err != nil {
		log.Fatalf("%s", err)
	}
}

func runOvftoolExport() error {
	dir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("无法获取当前目录: %v", err)
	}
	toolPath := filepath.Join(dir, "ovftool", "ovftool.exe")

	if _, err := os.Stat(toolPath); os.IsNotExist(err) {
		return fmt.Errorf("在当前目录下找不到工具: %s", toolPath)
	}

	source := fmt.Sprintf("vi://%s:%s@%s/%s",
		url.QueryEscape(EsxiUser),
		url.QueryEscape(EsxiPassword),
		EsxiIP,
		VMName)

	target := filepath.Join(ExportPath, VMName+".ova")
	cmd := exec.Command(toolPath, "--noSSLVerify", "--diskMode=thin", source, target)

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	fmt.Printf("ovftool -> %s\n", target)
	return cmd.Run()
}
