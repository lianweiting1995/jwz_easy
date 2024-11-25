package system_test

import (
	"fmt"
	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/mem"
	"testing"
)

func TestControllerV1_Info(t *testing.T) {
	// 获取硬盘容量
	diskStat, err := disk.Usage("/")
	if err != nil {
		panic(err)
	}
	fmt.Printf("Disk Total: %.2f GB\n", float64(diskStat.Total)/1e9)
	fmt.Printf("Disk Free: %.2f GB\n", float64(diskStat.Free)/1e9)
	fmt.Printf("Disk Used: %.2f GB (%.2f%%)\n", float64(diskStat.Used)/1e9, diskStat.UsedPercent)

	// 获取内存使用情况
	memStat, err := mem.VirtualMemory()
	if err != nil {
		panic(err)
	}
	fmt.Printf("Memory Total: %.2f GB\n", float64(memStat.Total)/1e9)
	fmt.Printf("Memory Used: %.2f GB (%.2f%%)\n", float64(memStat.Used)/1e9, memStat.UsedPercent)

	// 获取 CPU 使用率
	cpuPercent, err := cpu.Percent(0, false)
	if err != nil {
		panic(err)
	}
	fmt.Printf("CPU Usage: %.2f%%\n", cpuPercent[0])
}
