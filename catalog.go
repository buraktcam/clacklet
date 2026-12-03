package main

import (
	_ "embed"
	"encoding/json"
)

// CatalogKey is one physical key of an ISO keyboard (the layout used in
// Turkey and most of Europe). Positions are in key units: 1u = one letter key.
// IDs follow the browser's KeyboardEvent.code names.
type CatalogKey struct {
	ID    string  `json:"id"`
	Label string  `json:"label"`
	Scan  uint16  `json:"scan"`
	E0    bool    `json:"e0"`
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	W     float64 `json:"w"`
	H     float64 `json:"h"`
	Char  bool    `json:"char"` // label comes from the active keyboard layout
}

//go:embed web/keyboard.json
var catalogJSON []byte

var (
	catalog     []CatalogKey
	catalogByID = map[string]*CatalogKey{}
	catalogScan = map[uint32]*CatalogKey{}
)

func scanKey(scan uint16, e0 bool) uint32 {
	k := uint32(scan)
	if e0 {
		k |= 0xE000
	}
	return k
}

func init() {
	if err := json.Unmarshal(catalogJSON, &catalog); err != nil {
		panic("keyboard.json: " + err.Error())
	}
	for i := range catalog {
		k := &catalog[i]
		catalogByID[k.ID] = k
		catalogScan[scanKey(k.Scan, k.E0)] = k
	}
}

func catalogLookup(scan uint16, e0 bool) *CatalogKey {
	return catalogScan[scanKey(scan, e0)]
}

// CatalogWithLabels returns the catalog with character keys relabeled for
// the active keyboard layout (on Windows), so a Turkish Q keyboard shows
// Ğ Ü Ş İ Ö Ç where they actually are.
func CatalogWithLabels() []CatalogKey {
	out := make([]CatalogKey, len(catalog))
	copy(out, catalog)
	for i := range out {
		if l := layoutLabel(&out[i]); l != "" {
			out[i].Label = l
		}
	}
	return out
}
