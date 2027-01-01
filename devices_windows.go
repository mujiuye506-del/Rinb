package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/yusufpapurcu/wmi"
)

var inventory = wmi.Client{NonePtrZero: true}

func table[T any](rows []T, asJSON bool, header string, format func(T) string) error {
	if rows == nil {
		rows = []T{}
	}
	if asJSON {
		return json.NewEncoder(os.Stdout).Encode(rows)
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, header)
	for _, r := range rows {
		fmt.Fprintln(w, format(r))
	}
	return w.Flush()
}
func gib(size uint64) float64 { return math.Round(100*float64(size)/(1<<30)) / 100 }

func devices(args []string) error {
	cmd := args[0]
	asJSON := len(args) == 2 && args[1] == "--json"
	if len(args) != 1 && !asJSON && !(len(args) == 2 && args[1] == "-h" && (cmd == "lsblk" || cmd == "df")) {
		return errors.New("lsblk | df [-h|--json] | lscpu | lsusb | lspci [--json]")
	}
	switch cmd {
	case "df":
		var disks []struct {
			DeviceID, FileSystem string
			Size, FreeSpace      uint64
		}
		if e := inventory.Query("SELECT DeviceID,FileSystem,Size,FreeSpace FROM Win32_LogicalDisk", &disks); e != nil {
			return e
		}
		type volume struct {
			Drive, FS                      string
			GiB, UsedGiB, FreeGiB, UsedPct float64
		}
		var rows []volume
		for _, v := range disks {
			if v.Size == 0 || v.FreeSpace > v.Size {
				continue
			}
			used := v.Size - v.FreeSpace
			rows = append(rows, volume{v.DeviceID, v.FileSystem, gib(v.Size), gib(used), gib(v.FreeSpace), math.Round(1000*float64(used)/float64(v.Size)) / 10})
		}
		return table(rows, asJSON, "Drive\tFS\tGiB\tUsedGiB\tFreeGiB\tUsedPct", func(v volume) string {
			return fmt.Sprintf("%s\t%s\t%.2f\t%.2f\t%.2f\t%.1f", v.Drive, v.FS, v.GiB, v.UsedGiB, v.FreeGiB, v.UsedPct)
		})
	case "lsblk":
		var disks []struct {
			Index uint32
			Model string
			Size  uint64
		}
		var parts []struct {
			DiskIndex, Index uint32
			Size             uint64
		}
		if e := inventory.Query("SELECT Index,Model,Size FROM Win32_DiskDrive", &disks); e != nil {
			return e
		}
		if e := inventory.Query("SELECT DiskIndex,Index,Size FROM Win32_DiskPartition", &parts); e != nil {
			return e
		}
		sort.Slice(parts, func(i, j int) bool { return parts[i].Index < parts[j].Index })
		type block struct {
			Name, Type string
			GiB        float64
			Details    string
		}
		var rows []block
		for _, d := range disks {
			rows = append(rows, block{fmt.Sprintf("disk%d", d.Index), "disk", gib(d.Size), d.Model})
			for _, p := range parts {
				if p.DiskIndex != d.Index {
					continue
				}
				var mounts []struct{ DeviceID string }
				query := fmt.Sprintf(`ASSOCIATORS OF {Win32_DiskPartition.DeviceID="Disk #%d, Partition #%d"} WHERE ResultClass = Win32_LogicalDisk`, p.DiskIndex, p.Index)
				if e := inventory.Query(query, &mounts); e != nil {
					return e
				}
				var names []string
				for _, v := range mounts {
					names = append(names, v.DeviceID)
				}
				rows = append(rows, block{fmt.Sprintf("  part%d", p.Index), "part", gib(p.Size), strings.Join(names, " ")})
			}
		}
		return table(rows, asJSON, "Name\tType\tGiB\tDetails", func(v block) string { return fmt.Sprintf("%s\t%s\t%.2f\t%s", v.Name, v.Type, v.GiB, v.Details) })
	case "lscpu":
		type cpu struct {
			Name                                                    string
			NumberOfCores, NumberOfLogicalProcessors, MaxClockSpeed uint32
			AddressWidth                                            uint16
		}
		var rows []cpu
		if e := inventory.Query("SELECT Name,NumberOfCores,NumberOfLogicalProcessors,MaxClockSpeed,AddressWidth FROM Win32_Processor", &rows); e != nil {
			return e
		}
		return table(rows, asJSON, "Name\tNumberOfCores\tNumberOfLogicalProcessors\tMaxClockSpeed\tAddressWidth", func(c cpu) string {
			return fmt.Sprintf("%s\t%d\t%d\t%d\t%d", c.Name, c.NumberOfCores, c.NumberOfLogicalProcessors, c.MaxClockSpeed, c.AddressWidth)
		})
	case "lsusb", "lspci":
		var items []struct{ DeviceID, PNPClass, Name, Status string }
		if e := inventory.Query("SELECT DeviceID,PNPClass,Name,Status FROM Win32_PnPEntity WHERE Present = TRUE", &items); e != nil {
			return e
		}
		bus := strings.ToUpper(cmd[2:])
		type device struct{ Bus, PNPClass, Name, Status string }
		var rows []device
		for _, it := range items {
			if strings.HasPrefix(it.DeviceID, bus+`\`) {
				rows = append(rows, device{bus, it.PNPClass, it.Name, it.Status})
			}
		}
		sort.Slice(rows, func(i, j int) bool { return rows[i].Name < rows[j].Name })
		return table(rows, asJSON, "Bus\tPNPClass\tName\tStatus", func(d device) string { return fmt.Sprintf("%s\t%s\t%s\t%s", d.Bus, d.PNPClass, d.Name, d.Status) })
	}
	return errors.New("unknown device command")
}
