package piano

import "fmt"

// SetProfile applies a shipping profile to a loaded preset. With no override
// the preset retains its explicit core and partial count. NewDefaultParams
// uses the v1 primary core (DWG).
func (p *Params) SetProfile(name string) error {
	switch name {
	case "high-accuracy":
		p.StringModel = StringModelDWG
	case "low-cpu":
		p.StringModel = StringModelModal
		p.ModalPartials = 8
	default:
		return fmt.Errorf("unknown profile %q (expected high-accuracy or low-cpu)", name)
	}
	return nil
}
