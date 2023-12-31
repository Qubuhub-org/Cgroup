package metrics

import (
	"cgroupv2_exporter/cgroup"
)

func getCPUAssociatedID(cpu int, cGroups []cgroup.CGroup, disable bool) (string, error) {
	if disable {
		return "-1", nil
	}

	for _, cGroup := range cGroups {
		if arrayContains(cGroup.CPUs, cpu) {
			return cGroup.Name, nil
		}
	}

	return "-1", nil
}

func arrayContains(array []int, value int) bool {
	for _, v := range array {
		if v == value {
			return true
		}
	}

	return false
}
