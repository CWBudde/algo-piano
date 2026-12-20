package keyboard

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestPrivateBanks(t *testing.T) {
	if os.Getenv("KEYS_VERIFY_BANKS") == "" {
		t.Skip("requires private keys-study inputs and reference banks")
	}
	root := studyRoot()
	count := 0
	for _, s := range sounds {
		p := packer{root, s, strings.HasPrefix(s, "harpsi-")}
		p.banks(false, false, func(bank object) {
			count++
			name := bank.Text("model") + "-" + s + ".bank"
			z := kit.Must(gzip.NewReader(bytes.NewReader(kit.Must(os.ReadFile(filepath.Join(root, "keyboard-web/banks", name))))))
			defer z.Close()
			var want, got any
			kit.Check(json.Unmarshal(kit.Must(io.ReadAll(z)), &want))
			kit.Check(json.Unmarshal(kit.Encode(bank, true), &got))
			if !reflect.DeepEqual(got, want) {
				t.Errorf("different payload in %s", name)
			}
		})
	}
	if count != 22 {
		t.Fatalf("checked %d banks", count)
	}
}
