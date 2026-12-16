package pnc

// Steps maps the step names of "studies pnc" to their implementations.
var Steps = map[string]func(args []string){
	"inspect":          inspect,
	"extract":          extract,
	"prepare":          prepare,
	"triads":           measureTriads,
	"windows":          measureWindows,
	"repeats":          measureRepeats,
	"summarize":        summarize,
	"evaluate":         evaluate,
	"verify":           verify,
	"listen":           listen,
	"dynamics":         calibrate,
	"dynamics-overlay": overlayDynamics,
	"dynamics-report":  reportDynamics,
	"hierarchy":        hierarchy,
	"hierarchy-report": reportHierarchy,
}
