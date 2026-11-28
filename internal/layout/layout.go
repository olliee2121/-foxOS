package layout

import (
	"errors"
	"fmt"
)

const SectorBytes uint64 = 512
const MiB uint64 = 1024 * 1024
const GiB uint64 = 1024 * MiB

type Partition struct {
	Number       int    `json:"number"`
	Name         string `json:"name"`
	Role         string `json:"role"`
	GPTType      string `json:"gptType"`
	SizeBytes    uint64 `json:"sizeBytes"`
	MinimumBytes uint64 `json:"minimumBytes"`
	Filesystem   string `json:"filesystem"`
	Encrypted    bool   `json:"encrypted"`
	Mount        string `json:"mount"`
}
type Plan struct {
	Table            string      `json:"table"`
	MinimumDiskBytes uint64      `json:"minimumDiskBytes"`
	DiskBytes        uint64      `json:"diskBytes"`
	Partitions       []Partition `json:"partitions"`
	Destructive      bool        `json:"destructive"`
	Note             string      `json:"note"`
}

func Build(diskBytes uint64) (Plan, error) {
	minDisk := uint64(64) * GiB
	if diskBytes < minDisk {
		return Plan{}, fmt.Errorf("target disk is too small: olfoxOS requires at least 64 GiB; found %.1f GiB", float64(diskBytes)/float64(GiB))
	}
	fixed := []Partition{
		{Number: 1, Name: "OLFOX-ESP", Role: "efi", GPTType: "esp", SizeBytes: 1 * GiB, MinimumBytes: 1 * GiB, Filesystem: "fat32", Mount: "/boot"},
		{Number: 2, Name: "OLFOX-SYSTEM-A", Role: "system-a", GPTType: "root-x86-64", SizeBytes: 12 * GiB, MinimumBytes: 12 * GiB, Filesystem: "erofs+dm-verity", Mount: "/"},
		{Number: 3, Name: "OLFOX-VERITY-A", Role: "verity-a", GPTType: "root-x86-64-verity", SizeBytes: 512 * MiB, MinimumBytes: 512 * MiB, Filesystem: "verity-hash", Mount: "inactive"},
		{Number: 4, Name: "OLFOX-SYSTEM-B", Role: "system-b", GPTType: "root-x86-64", SizeBytes: 12 * GiB, MinimumBytes: 12 * GiB, Filesystem: "erofs+dm-verity", Mount: "inactive"},
		{Number: 5, Name: "OLFOX-VERITY-B", Role: "verity-b", GPTType: "root-x86-64-verity", SizeBytes: 512 * MiB, MinimumBytes: 512 * MiB, Filesystem: "verity-hash", Mount: "inactive"},
		{Number: 6, Name: "OLFOX-RECOVERY", Role: "recovery", GPTType: "linux-generic", SizeBytes: 14 * GiB, MinimumBytes: 14 * GiB, Filesystem: "ext4", Mount: "/recovery"},
	}
	used := uint64(0)
	for _, p := range fixed {
		used += p.SizeBytes
	}
	if diskBytes <= used {
		return Plan{}, errors.New("not enough space for the mandatory system and recovery partitions")
	}
	fixed = append(fixed, Partition{Number: 7, Name: "OLFOX-DATA", Role: "data", GPTType: "linux-generic", SizeBytes: diskBytes - used, MinimumBytes: 16 * GiB, Filesystem: "luks2+btrfs", Encrypted: true, Mount: "/data"})
	for _, p := range fixed {
		if p.SizeBytes < p.MinimumBytes {
			return Plan{}, fmt.Errorf("partition %s would be below its minimum size", p.Name)
		}
	}
	return Plan{Table: "GPT", MinimumDiskBytes: minDisk, DiskBytes: diskBytes, Partitions: fixed, Destructive: true, Note: "PLAN ONLY: this output does not create, resize, format or erase any disk. System A/B each have a separate dm-verity hash partition. The production installer must validate the selected device and existing OLFOX-DATA partition before committing."}, nil
}
