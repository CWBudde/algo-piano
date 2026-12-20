package calreport

import (
	"strings"
	"testing"
)

func TestArchives(t *testing.T) {
	for name, run := range Steps {
		if strings.HasSuffix(name, "-report") {
			t.Run(name, func(t *testing.T) {
				dir := root(strings.TrimSuffix(name, "-report") + "-study")
				if name == "mobility-report" || name == "field-report" {
					run([]string{"verify", dir})
				} else {
					run([]string{dir})
				}
			})
		}
	}
}
