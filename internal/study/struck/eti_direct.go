package struck

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/cwbudde/algo-piano/internal/lab/fit/modal"
	"github.com/cwbudde/algo-piano/internal/study/kit"
)

var etiDiagnosisKeys = []int{28, 29, 45}

func etiDirect(args []string) {
	kit.Args(args, 2, 2, "eti-direct ZIP NEWDIR")
	z := kit.Must(zip.OpenReader(args[0]))
	defer func() { kit.Check(z.Close()) }()
	ix := etiCatalog(&z.Reader)
	root := workspace(args[1])
	kit.Check(os.Mkdir(root, 0700))
	kit.Parallel(len(etiDiagnosisKeys)*42, min(6, runtime.GOMAXPROCS(0)), func(i int) {
		k, r := etiDiagnosisKeys[i/42], i%42+1
		x := ix[k][r-1].decode(root, sr)
		kit.Assert(len(x) >= 6*sr, "short strike %d/%d", k, r)
		poles := kit.Must(modal.Fit([][]float64{x[:6*sr]}, modal.Options{Modes: 144, Passes: 12, Duration: 6, MinHz: 30}))
		kit.Check(os.WriteFile(filepath.Join(root, fmt.Sprintf("k%d-r%d.json", k, r)), kit.Must(json.Marshal(poles)), 0600))
		fmt.Println("fitted", k, r)
	})
}
