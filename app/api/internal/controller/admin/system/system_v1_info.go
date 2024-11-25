package system

import (
	"context"
	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/mem"

	"jwz_easy/app/api/admin/system/v1"
)

func (c *ControllerV1) Info(ctx context.Context, req *v1.InfoReq) (res *v1.InfoRes, err error) {
	// 获取硬盘容量
	diskStat, err := disk.Usage("/")
	if err != nil {
		return nil, err
	}

	// 获取内存使用情况
	memStat, err := mem.VirtualMemory()
	if err != nil {
		return nil, err
	}

	// 获取 CPU 使用率
	cpuPercent, err := cpu.Percent(0, false)
	if err != nil {
		return nil, err
	}
	// 获取 CPU 的核数
	cpuCount, err := cpu.Counts(true)
	if err != nil {
		return nil, err
	}

	return &v1.InfoRes{
		Disk: v1.Status{
			Usage:   float64(diskStat.Used) / 1e9,
			Total:   float64(diskStat.Total) / 1e9,
			Free:    float64(diskStat.Free) / 1e9,
			Percent: diskStat.UsedPercent,
		},
		Memory: v1.Status{
			Total:   float64(memStat.Total) / 1e9,
			Usage:   float64(memStat.Used) / 1e9,
			Free:    float64(memStat.Free) / 1e9,
			Percent: memStat.UsedPercent,
		},
		CPU: v1.CpuStatus{
			Status: v1.Status{
				Percent: cpuPercent[0],
			},
			Cores: cpuCount,
		},
	}, nil
}
