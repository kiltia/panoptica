package monitor

import (
	"context"
	"time"

	"crawler/internal/log"

	linuxstat "github.com/c9s/goprocinfo/linux"
)

type LoadMonitor struct {
	cpuLoad  float64
	lastStat *linuxstat.Stat
}

func New(ctx context.Context) *LoadMonitor {
	mon := LoadMonitor{}
	logObject := log.L{Event: log.LogEventLoadMonitor}

	var err error
	mon.lastStat, err = linuxstat.ReadStat("/proc/stat")
	if err != nil {
		logObject.Error = err
		log.S.Warnw("Failed to read CPU stats from /proc/stat", logObject)
		return nil
	}

	go mon.clock(ctx)

	return &mon
}

func (mon *LoadMonitor) CpuLoadPercent() float64 {
	return mon.cpuLoad
}

func (mon *LoadMonitor) clock(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(3 * time.Second):
			mon.tick()
		}
	}
}

func (mon *LoadMonitor) cpuStatSum(stat linuxstat.CPUStat) uint64 {
	return stat.User + stat.Nice + stat.System + stat.Idle +
		stat.IOWait + stat.IRQ + stat.SoftIRQ + stat.Steal +
		stat.Guest + stat.GuestNice
}

func (mon *LoadMonitor) tick() {
	mon.cpuLoad = mon.update()
}

func (mon *LoadMonitor) update() float64 {
	logObject := log.L{Event: log.LogEventLoadMonitor}
	if mon.lastStat == nil {
		log.S.Errorw("Last CPU stats field isn't initialized", logObject)
		return 0.0
	}

	currStat, err := linuxstat.ReadStat("/proc/stat")
	if err != nil {
		logObject.Error = err
		log.S.Errorw("Failed to read CPU stats from /proc/stat", logObject)
		return 0.0
	}

	lastSum := mon.cpuStatSum(mon.lastStat.CPUStatAll)
	currSum := mon.cpuStatSum(currStat.CPUStatAll)

	cpuTotal := currSum - lastSum
	cpuIdle := currStat.CPUStatAll.Idle - mon.lastStat.CPUStatAll.Idle
	cpuUsed := cpuTotal - cpuIdle

	mon.lastStat = currStat
	return float64(100*cpuUsed) / float64(cpuTotal)
}
