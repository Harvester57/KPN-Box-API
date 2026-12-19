package kpnbox

import "strings"

// DeviceModel holds hardware metadata sourced from KPN's unified WebUI.
type DeviceModel struct {
	ProductClass string
	Name         string
	Vendor       string
	Role         string // "gateway" or "extender"
	DimLED       string // verified dimmable LED key, or "" if unverified
}

var deviceModels = []DeviceModel{
	{
		ProductClass: "F5359s",
		Name:         "KPN Box 12",
		Vendor:       "Sagemcom",
		Role:         "gateway",
		DimLED:       "WifiGreen",
	},
	{
		ProductClass: "BoxV14",
		Name:         "KPN Box 14",
		Vendor:       "Arcadyan",
		Role:         "gateway",
		DimLED:       "",
	},
	{
		ProductClass: "H369As",
		Name:         "Experia Box V10",
		Vendor:       "ZTE",
		Role:         "gateway",
		DimLED:       "",
	},
	{
		ProductClass: "VRV9517s",
		Name:         "Experia Box V10A",
		Vendor:       "Arcadyan",
		Role:         "gateway",
		DimLED:       "",
	},
	{
		ProductClass: "WE410443B-99s",
		Name:         "SuperWifi 1",
		Vendor:       "Arcadyan",
		Role:         "extender",
		DimLED:       "DimPin",
	},
	{
		ProductClass: "WE620242s",
		Name:         "SuperWifi 2",
		Vendor:       "Arcadyan",
		Role:         "extender",
		DimLED:       "",
	},
	{
		ProductClass: "WE420223-99s",
		Name:         "Experia Wifi",
		Vendor:       "Arcadyan",
		Role:         "extender",
		DimLED:       "",
	},
}

var modelByClass = func() map[string]DeviceModel {
	m := make(map[string]DeviceModel, len(deviceModels))
	for _, dm := range deviceModels {
		m[strings.ToUpper(dm.ProductClass)] = dm
	}
	return m
}()

// LookupModel returns hardware metadata for a ProductClass (case-insensitive).
func LookupModel(productClass string) (DeviceModel, bool) {
	dm, ok := modelByClass[strings.ToUpper(strings.TrimSpace(productClass))]
	return dm, ok
}

// WANInterfaceFor selects the NeMo PPP interface name for a WAN link type.
// Empty or Ethernet link types use ppp_vdata; DSL/VDSL/ADSL link types use ppp_vvdata.
func WANInterfaceFor(linkType string) string {
	t := strings.TrimSpace(linkType)
	if t == "" || strings.EqualFold(t, "ethernet") {
		return WANInterface
	}
	return WANInterfaceDSL
}
