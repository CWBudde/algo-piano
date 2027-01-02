package calreport

import (
	"bytes"
	"encoding/csv"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func reject(t *testing.T, reason string, fn func()) {
	t.Helper()
	err := kit.Run(fn)
	if err == nil || !strings.Contains(err.Error(), reason) {
		t.Fatalf("expected %q, got %v", reason, err)
	}
}
func TestDamagedMeasurements(t *testing.T) {
	for _, tc := range []struct{ study, file, key, column, value, reason string }{
		{"c6-forecast", "energy", "#1", "Difference", "0", "prefix projection"},
		{"c6-forecast", "energy", "#2", "Difference", "0", "full projection"},
		{"c6-forecast", "energy", "#3", "Excess", "0", "tail projection"},
		{"c6-forecast", "levels", "#1", "Frame", "4", "invalid level"},
		{"c6-forecast", "levels", "#1", "RecordedDB", "50", "soft source changed"},
		{"c6-response", "errors", "#2", "Pull", "0.05", "push budget"},
		{"c6-response", "errors", "#2", "Lower", "0", "projection certificate"},
		{"c6-response", "levels", "#2", "HammerDB", "0", "hammer drift"},
		{"c6-response", "levels", "#2", "RecordedDB", "0", "source"},
		{"c6-response", "checks", "#2", "StopImpulse", "0", "hammer budget"},
		{"c6-inverse", "mechanics", "1,32,32", "Departure", "0.8", "momentum"},
		{"c6-inverse", "mechanics", "2,80,80", "Felt", "-1", "energy"},
		{"c6-inverse", "mechanics", "1,127,127", "Mass", "0.01", "fixed launch"},
		{"c6-inverse", "search", "1,32,0", "Objective", "0", "selection objective"},
		{"c6-inverse", "search", "2,32,0", "Objective", "0", "selection objective"},
		{"c6-inverse", "measure", "1,32,80", "Upper", "0.12", "spectral guard"},
		{"c6-inverse", "measure", "1,80,80", "Level", "20", "level guard"},
		{"c6-inverse", "time", "1,9", "Interference", "0", "wire decomposition"},
		{"c6-inverse", "curve", "0,32,32,9", "ErrorDB", "0", "control drift"},
		{"c6-joint", "search", "33,32,0", "Parent", "0", "joint parent"},
		{"c6-joint", "search", "34,80,0", "Tried", "129", "joint counts"},
		{"c6-joint", "path", "#1", "Id", "0", "joint path selection"},
		{"c6-joint", "path", "#1", "At427DB", "0", "path frame"},
		{"c6-joint", "measure", "2,80,80", "Level", "100", "level guard"},
		{"c6-joint", "measure", "2,32,80", "AttackBoth", "1", "spectral guard"},
		{"c6-joint", "mechanics", "2,127,127", "Coast", "1", "momentum"},
		{"c6-partial", "launch", "2,127,127,2", "Id", "0", "partial selection"},
		{"c6-partial", "launch", "2,127,127,2", "Ideal", "1", "partial release"},
		{"c6-partial", "bands", "2,127,127,2,11", "Intrinsic", "0", "partial work"},
		{"c6-partial", "bands", "2,127,127,2,11", "AlignedBound", "0", "wire power bound"},
		{"c6-partial", "bands", "2,127,127,1,11", "CommonError", "2", "partial masks"},
		{"c6-partial", "channels", "127,11,2", "Left", "0", "stereo power"},
		{"c6-contrast", "search", "contrast,84,0,1,3,32,0", "Parent", "1", "contrast parent"},
		{"c6-contrast", "search", "margin,84,1,1,3,32,0", "Tried", "97", "contrast counts"},
		{"c6-contrast", "scores", "transfer,81,0,32,32", "Residual", "1", "contrast replay"},
		{"c6-contrast", "scores", "joint,84,0,80,80", "Score", "0", "previous fit changed"},
		{"c6-contrast", "curves", "margin,84,0,32,80,9", "H1", "5", "fundamental limit"},
		{"c6-contrast", "curves", "contrast,84,0,32,80,0", "H2", "0", "contrast objective"},
		{"c6-contrast", "sweep", "contrast,84,0,32,80", "FirstDB", "0", "contrast sweep sound"},
		{"c6-contrast", "source", "81,32", "Velocity", "80", "source order"},
		{"c6-law", "search", "shared,0,0,127,2,0", "Exponent", "4", "law handover"},
		{"c6-law", "search", "separate,84,0,127,3,0", "Objective", "1", "law selection"},
		{"c6-law", "settings", "shared,84,0,127", "Violation", "0", "law limits"},
		{"c6-law", "settings", "shared,84,0,127", "Objective", "1", "law objective"},
		{"c6-law", "scores", "shared,84,0,127,32", "Residual", "1", "law replay"},
		{"c6-law", "scores", "shared,84,0,127,32", "Speed", "2", "law speed"},
		{"c6-law", "scores", "shared,84,0,127,32", "Velocity", "80", "law strike"},
		{"c6-law", "curves", "shared,84,0,127,32,0", "Frame", "1", "law frame"},
		{"c6-omit", "search", "law,88,0,2,0", "Exponent", "4", "omit handover"},
		{"c6-omit", "search", "own,84,0,3,0", "Violation", "1", "omit"},
		{"c6-omit", "settings", "law,88,88,0", "Violation", "0", "omit limits"},
		{"c6-omit", "settings", "train,88,81,0", "Objective", "1", "omit objective"},
		{"c6-omit", "settings", "own,84,84,0", "Peak", "9", "omit sweep"},
		{"c6-omit", "scores", "law,88,88,0,80", "Residual", "1", "omit replay"},
		{"c6-omit", "scores", "law,88,88,0,80", "Speed", "2", "omit speed"},
		{"c6-omit", "scores", "neighbour,84,84,0,32", "Velocity", "80", "omit strike"},
		{"c6-omit", "curves", "law,84,84,0,32,0", "Frame", "1", "omit frame"},
		{"c6-refit", "search", "even,limits,84,0,0,2,0", "Exponent", "4", "refit handover"},
		{"c6-refit", "search", "free,distance,84,80,1,3,0", "Violation", "1", "refit"},
		{"c6-refit", "settings", "even,limits,84,0,0", "Violation", "0.5", "refit limits"},
		{"c6-refit", "settings", "free,distance,88,127,2", "Objective", "1", "refit objective"},
		{"c6-refit", "settings", "free,distance,88,127,2", "Drop", "1", "refit selection"},
		{"c6-refit", "scores", "free,limits,81,32,0,80", "Residual", "1", "refit replay"},
		{"c6-refit", "scores", "free,limits,81,32,0,80", "Velocity", "32", "refit strike"},
		{"c6-refit", "curves", "even,limits,76,0,0,32,0", "Frame", "1", "refit frame"},
		{"c6-refit", "regulation", "limits,76,left", "Streams", "2", "refit regulation"},
		{"wire-heights", "search", "even,64,80,0,2,0", "Exponent", "4", "heights handover"},
		{"wire-heights", "search", "own,70,127,1,3,0", "Violation", "1", "heights"},
		{"wire-heights", "settings", "free,67,80,2", "Level80", "9", "heights objective"},
		{"wire-heights", "settings", "other,73,127,0", "Drop", "1", "heights selection"},
		{"wire-heights", "scores", "free,64,80,0,32", "Score", "0.01", "heights objective"},
		{"wire-heights", "scores", "own,64,80,0,127", "Velocity", "80", "heights strike"},
		{"wire-heights", "scores", "even,70,127,1,80", "Residual", "1", "heights replay"},
		{"wire-heights", "curves", "even,64,80,0,32,0", "Frame", "1", "heights frame"},
		{"wire-heights", "apart", "64", "Splits", "2", "heights apart"},
		{"field-refit", "search", "old,64,80,0,2,0", "Exponent", "4", "board handover"},
		{"field-refit", "search", "new,98,127,1,3,0", "Violation", "1", "board"},
		{"field-refit", "fields", "80,0,2", "After", "1", "board field"},
		{"field-refit", "settings", "new,67,80,2", "Level80", "9", "board objective"},
		{"field-refit", "settings", "old,93,127,0", "Drop", "1", "board selection"},
		{"field-refit", "scores", "new,64,80,0,32", "Score", "0.01", "board objective"},
		{"field-refit", "scores", "base,64,80,0,127", "Velocity", "80", "board strike"},
		{"field-refit", "scores", "old,101,127,1,80", "Residual", "1", "board replay"},
		{"field-refit", "scores", "old,101,127,1,80", "Below", "0", "board shares"},
		{"field-refit", "bound", "93,80", "Shared", "0.1", "board bound"},
		{"treble-limits", "strings", "near,93,80,0,1", "Chain", "2", "limits order"},
		{"treble-limits", "strings", "global,101,80,0,0", "Violation", "1", "limits order"},
		{"treble-limits", "bodies", "rich,98,127,0", "Penalty", "0.01", "limits penalty"},
		{"treble-limits", "bodies", "slow,98,127,0", "Train", "0.1", "limits objective"},
		{"treble-limits", "settings", "old,81,80,0", "Objective", "0.1", "limits objective"},
		{"treble-limits", "settings", "near,93,80,0", "Drop", "1", "limits checks"},
		{"treble-limits", "scores", "rich,98,80,1,127", "LateBelow", "0", "limits parts"},
		{"treble-limits", "scores", "global,98,80,1,127", "Error", "1", "limits parts"},
		{"treble-limits", "scores", "own,81,80,1,127", "Velocity", "80", "limits strike"},
		{"treble-limits", "floors", "93,80", "Views", "0.9", "limits floor"},
		{"treble-limits", "strings", "wide,98,80,0,1", "Chain", "2", "limits order"},
		{"treble-limits", "spans", "98,80,0,1", "Span", "29", "limits span"},
		{"middle-field", "search", "middle,64,80,0,2,0", "Exponent", "4", "middle handover"},
		{"middle-field", "search", "middle,84,127,1,3,0", "Violation", "1", "middle"},
		{"middle-field", "fields", "80,0,2", "Moved", "0", "middle field"},
		{"middle-field", "settings", "middle,67,80,2", "Level80", "9", "middle objective"},
		{"middle-field", "settings", "middle,88,127,0", "Drop", "1", "middle selection"},
		{"middle-field", "scores", "middle,64,80,0,32", "Score", "0.01", "middle objective"},
		{"middle-field", "scores", "old,64,80,0,80", "Score", "0.01", "middle baseline"},
		{"middle-field", "scores", "old,64,80,0,127", "Velocity", "80", "middle strike"},
		{"middle-field", "scores", "middle,88,127,1,80", "Residual", "1", "middle replay"},
		{"middle-law", "search", "0,80,0,2,0", "Tried", "300", "middle law order"},
		{"middle-law", "settings", "law,64,80,0", "Level80", "9", "changed verdict.csv"},
		{"middle-law", "settings", "own,73,127,1", "Objective", "1", "middle law objective"},
		{"middle-law", "scores", "law,62,80,0,32", "Score", "0.01", "middle law objective"},
		{"middle-law", "scores", "neighbour,84,127,2,80", "Velocity", "32", "middle law strike"},
		{"middle-law", "scores", "own,67,80,1,127", "Residual", "1", "middle law replay"},
		{"hammer-pull", "search", "0.03,80,127,0,2,70", "Tried", "0", "pull order"},
		{"hammer-pull", "search", "0,127,32,1,4,81", "Violation", "-1", "pull tolerance"},
		{"hammer-pull", "search", "0.1,127,0,1,4,76", "Pull", "0", "pull penalty"},
		{"hammer-pull", "hidden", "0.1,73,127,32,1", "Hidden", "80", "pull hidden order"},
		{"hammer-pull", "hidden", "0.3,64,80,127,2", "Heard", "0.01", "pull hidden objective"},
		{"hammer-pull", "settings", "0.01,67,80,2", "Exponent", "9", "pull setting"},
		{"hammer-pull", "settings", "0.3,88,127,0", "Level80", "9", "pull objective"},
		{"hammer-pull", "settings", "0,62,80,1", "Drop", "1", "pull selection"},
		{"hammer-pull", "scores", "0.03,84,127,2,32", "Score", "0.01", "pull objective"},
		{"hammer-pull", "scores", "0,60,80,0,80", "Velocity", "32", "pull strike"},
		{"hammer-pull", "scores", "0.1,70,80,1,127", "Residual", "1", "pull replay"},
		{"string-search", "chains", "one,93,80,0,3", "Chain", "2", "search order"},
		{"string-search", "chains", "one,98,127,1,0", "Cents", "3", "search arm"},
		{"string-search", "chains", "uneven,93,80,2,5", "Tried", "5000", "search trials"},
		{"string-search", "settings", "two,101,80,0", "Objective", "0.1", "search objective"},
		{"string-search", "settings", "one,98,127,2", "Drop", "1", "search selection"},
		{"string-search", "scores", "two,98,80,1,80", "LateAround", "0", "search parts"},
		{"string-search", "scores", "old,93,127,0,127", "Velocity", "80", "search strike"},
		{"string-search", "scores", "uneven,88,80,2,32", "Error", "1", "search replay"},
		{"middle-direction", "chains", "two,60,80,0,1", "Chain", "3", "search order"},
		{"middle-direction", "chains", "one,73,127,1,0", "Span", "9", "search arm"},
		{"middle-direction", "chains", "two,81,80,2,4", "Tried", "5000", "search trials"},
		{"middle-direction", "settings", "two,84,127,0", "Objective", "0.1", "search objective"},
		{"middle-direction", "scores", "one,67,80,1,80", "LateAbove", "0", "search parts"},
		{"middle-direction", "scores", "old,70,127,2,32", "Residual", "1", "search replay"},
		{"top-field", "bound", "two,93,80,0", "Stream", "1", "top order"},
		{"top-field", "bound", "old,98,127,2", "Cross2", "0", "top distance"},
		{"top-field", "bound", "two,101,127,1", "Own", "0.7", "top fit"},
		{"background", "levels", "98,32,0", "Velocity", "80", "background order"},
		{"background", "levels", "101,32,0", "ShareBefore", "1.1", "background share"},
		{"background", "scores", "two,98,80,0,32", "Velocity", "80", "background omitted strike"},
		{"background", "scores", "old,60,127,1,80", "NoisyLateBelow", "-1", "background parts"},
		{"background", "low", "93,80,2,127", "Miss", "2", "background match"},
		{"shared-knock", "knock", "98,80,0,127", "SharedLow", "0.9", "knock parts"},
		{"shared-knock", "knock", "98,80,0,127", "Velocity", "80", "knock strike"},
		{"shared-knock", "source", "101,127,1,80", "Low", "0.1", "knock model"},
		{"shared-knock", "growth", "93,80,2,127", "Speed", "0.1", "knock speed"},
		{"shared-knock", "shape", "93,80,2,127,7", "Band", "8", "knock band"},
		{"wide-knock", "choose", "wide,80,32,2e-05,88", "Heard", "0", "wide choice"},
		{"wide-knock", "wide", "wide,all,98,80,0,98,80", "Omit", "101", "wide strike"},
		{"wide-knock", "wide", "old,all,60,127,1,0,80", "LateBelow", "-1", "wide parts"},
		{"wide-knock", "level", "98,80,0,80,0", "Whole", "0.9", "wide level repeats"},
		{"wide-knock", "level", "98,80,0,80,3", "DB", "4", "wide level"},
		{"wide-knock", "thirds", "93,80,2,127,7", "Band", "8", "wide band"},
		{"wide-knock", "agreement", "#1", "OtherHeld", "81", "wide pair"},
		{"wide-knock", "agreement", "#1", "Detail", "1.1", "wide correlation"},
		{"knock-refit", "refits", "knock,98,80,0", "Stream", "3", "refit fit"},
		{"knock-refit", "refits", "plain,88,127,1", "Passes", "2", "refit setting"},
		{"knock-refit", "refits", "fresh,93,80,2", "Objective", "0.1", "refit objective"},
		{"knock-refit", "refit", "added,101,127,1,80", "Velocity", "81", "refit strike"},
		{"knock-refit", "refit", "old,88,80,0,127", "LateAround", "-1", "refit parts"},
		{"three-dynamics", "three-chains", "all,60,80,0,3", "Stream", "3", "three fit"},
		{"three-dynamics", "three-chains", "mf,73,127,1,0", "Objective", "0.1", "three objective"},
		{"three-dynamics", "three-chains", "ff,84,80,2,5", "Passes", "2", "three setting"},
		{"three-dynamics", "three-scores", "hammer,64,127,1,80", "Velocity", "81", "three strike"},
		{"three-dynamics", "three-scores", "strings,81,80,0,127", "LateAbove", "-1", "three parts"},
		{"three-dynamics", "three-scores", "mf,70,127,2,127", "EarlyAbove", "0.9", "three score"},
		{"own-strings", "own-chains", "middle,60,80,0,3", "Stream", "3", "own fit"},
		{"own-strings", "own-chains", "middle,73,127,1,0", "Objective", "0.1", "own objective"},
		{"own-strings", "own-chains", "soft,84,80,0,5", "Passes", "2", "own setting"},
		{"own-strings", "own-scores", "middle,64,127,1,80", "Velocity", "81", "own strike"},
		{"own-strings", "own-scores", "soft,81,80,0,127", "LateAbove", "-1", "own parts"},
		{"own-strings", "own-scores", "middle,70,127,2,127", "EarlyAbove", "0.9", "own score"},
		{"own-strings", "own-settings", "strings,76,80,1,1", "Own", "2", "own strings"},
		{"outer-keys", "outer-chains", "all,43,80,0,3", "Stream", "3", "outer fit"},
		{"outer-keys", "outer-chains", "mf,57,127,1,0", "Objective", "0.1", "outer objective"},
		{"outer-keys", "outer-chains", "ff,101,80,2,5", "Passes", "2", "outer setting"},
		{"outer-keys", "outer-scores", "all,88,127,1,80", "Velocity", "81", "outer strike"},
		{"outer-keys", "outer-scores", "old,98,80,0,127", "LateAbove", "-1", "outer parts"},
		{"outer-keys", "outer-scores", "mf,50,127,2,127", "EarlyAbove", "0.9", "outer score"},
		{"fresh-keys", "fresh-chains", "fresh-all,45,80,0,3", "Stream", "3", "fresh fit"},
		{"fresh-keys", "fresh-chains", "fresh-mf,58,127,1,0", "Objective", "0.1", "fresh objective"},
		{"fresh-keys", "fresh-chains", "fresh-ff,87,80,2,5", "Passes", "2", "fresh setting"},
		{"fresh-keys", "fresh-scores", "fresh-all,79,127,1,80", "Velocity", "81", "fresh strike"},
		{"fresh-keys", "fresh-scores", "fresh-mf,65,127,2,127", "EarlyAbove", "0.9", "fresh score"},
		{"fresh-keys", "control-scores", "control-all,62,80,0,32", "LateAbove", "-1", "fresh parts"},
		{"shared-board", "share-boards", "80,43,0", "Out", "3", "share distance"},
		{"shared-board", "share-boards", "80,50,6", "Nodes", "8", "share design"},
		{"shared-board", "share-boards", "127,60,9", "None", "0.5", "share board"},
		{"shared-board", "share-starts", "share-new,48,80", "Design", "0", "share choice"},
		{"shared-board", "share-starts", "share-none,55,127", "Distance", "0.5", "share choice"},
		{"shared-board", "share-chains", "share-stored,57,80,0,6", "Objective", "0.1", "share objective"},
		{"shared-board", "share-chains", "share-new,79,127,0,2", "Passes", "2", "share setting"},
		{"shared-board", "share-scores", "share-none,87,80,0,80", "Velocity", "81", "share strike"},
		{"shared-board", "share-scores", "share-new,48,80,0,127", "EarlyAbove", "0.9", "share score"},
		{"smooth-plate", "plate-chains", "plate-smooth,55,80,0,3", "Stream", "1", "plate fit"},
		{"smooth-plate", "plate-chains", "plate-moved,48,127,0,0", "Objective", "0.1", "plate objective"},
		{"smooth-plate", "plate-chains", "plate-smooth,88,80,0,5", "Passes", "2", "plate setting"},
		{"smooth-plate", "plate-scores", "plate-present,43,80,0,80", "Velocity", "81", "plate strike"},
		{"smooth-plate", "plate-scores", "plate-smooth,60,127,0,127", "EarlyAbove", "0.9", "plate score"},
		{"smooth-plate", "plate-fades", "55,1", "Hz", "220", "plate pitch"},
		{"smooth-plate", "plate-fades", "43,1", "Smooth", "-1", "plate drain"},
		{"bare-plate", "bare-chains", "bare-smooth,55,80,0,3", "Arm", "plate-smooth", "plate fit"},
		{"bare-plate", "bare-chains", "bare-moved,48,127,0,0", "Objective", "0.1", "plate objective"},
		{"bare-plate", "bare-scores", "bare-smooth,60,127,0,32", "LateAbove", "-1", "plate parts"},
		{"own-board", "own-boards", "43,80,0", "Score80", "3", "own distance"},
		{"own-board", "own-boards", "55,127,0.0001", "Penalty", "0.5", "own penalty"},
		{"own-board", "own-boards", "60,80,2e-05", "Chosen", "0", "own choice"},
		{"own-board", "own-chains", "own-own,48,80,0,3", "Stream", "1", "own fit"},
		{"own-board", "own-chains", "own-none,79,127,0,0", "Objective", "0.1", "own objective"},
		{"own-board", "own-chains", "own-own,88,80,0,5", "Passes", "2", "own setting"},
		{"own-board", "own-scores", "own-own,43,80,0,80", "Velocity", "81", "own strike"},
		{"own-board", "own-scores", "own-own,60,127,0,127", "EarlyAbove", "0.9", "own score"},
		{"own-board", "own-scores", "own-none,65,80,0,32", "LateAbove", "-1", "own parts"},
		{"recorded-limits", "recorded-limits", "43,80,all", "Part", "upper", "recorded strike"},
		{"recorded-limits", "recorded-limits", "55,127,fundamental", "Both", "-1", "recorded distance"},
		{"recorded-limits", "recorded-limits", "79,80,all", "Floor", "0.9", "recorded floor"},
		{"every-board", "every-boards", "own,43,80", "Score80", "3", "every distance"},
		{"every-board", "every-chains", "every-own,48,80,0,3", "Arm", "own-own", "every fit"},
		{"every-board", "every-chains", "every-none,79,127,0,0", "Objective", "0.1", "every objective"},
		{"every-board", "every-chains", "every-own,88,80,0,5", "Passes", "2", "every setting"},
		{"every-board", "every-scores", "every-own,43,80,0,80", "Velocity", "81", "every strike"},
		{"every-board", "every-scores", "every-own,60,127,0,127", "EarlyAbove", "0.9", "every score"},
		{"every-board", "every-scores", "every-none,65,80,0,32", "LateAbove", "-1", "every parts"},
		{"every-board", "every-between", "every-own,70,80,50", "Velocity", "51", "every velocity"},
		{"every-board", "every-between", "every-own,70,80,50", "Step", "-1", "every step"},
		{"every-board", "every-levels", "81,127", "Recorded", "70", "every level"},
		{"every-board", "every-levels", "81,127", "Own", "1", "every loudness"},
		{"neighbour-keys", "neighbour-scores", "both,46,80,0,80", "Velocity", "81", "neighbour strike"},
		{"neighbour-keys", "neighbour-scores", "law,57,127,1,32", "LateBelow", "-1", "neighbour parts"},
		{"neighbour-keys", "neighbour-scores", "nearest,84,80,2,127", "Key", "43", "neighbour arm"},
		{"neighbour-keys", "neighbour-scores", "both,70,127,0,127", "Error", "0.01", "neighbour check"},
		{"neighbour-keys", "neighbour-scores", "own,64,80,1,32", "LateAround", "0.9", "neighbour own"},
		{"faster-fade", "fade", "93,3,loss,left", "Tones", "4", "fade fit"},
		{"faster-fade", "fade", "93,6,mixture,right", "MissLoud", "-1", "fade error"},
		{"faster-fade", "fade", "98,3,loss,right", "ShiftLoud", "4", "fade range"},
		{"faster-fade", "fade", "88,6,same,left", "FasterLoud", "2", "fade model"},
		{"loud-pitch", "pitch-measured", "60", "Key", "59", "pitch key"},
		{"loud-pitch", "pitch-measured", "76", "Hz", "700", "pitch tuning"},
		{"loud-pitch", "pitch-model", "84,127,2", "Field", "32", "pitch fit"},
		{"loud-pitch", "pitch-model", "60,80,0", "WorkSoft", "1", "pitch work"},
		{"loud-pitch", "pitch-partials", "60,1,both", "Loud", "2", "pitch glide"},
		{"loud-pitch", "pitch-partials", "84,3,left", "Partial", "5", "pitch partial"},
		{"uneven", "uneven", "60,80,1,0", "Partial", "4", "uneven fit"},
		{"uneven", "uneven", "84,127,2,1", "GapLeft", "0.0001", "uneven heights"},
		{"uneven", "uneven", "73,80,1,0", "GapRight", "0.0002", "uneven heights"},
		{"treble-tones", "fits", "98,80,6", "Left", "0.9", "tones search"},
		{"treble-tones", "tones", "98,80,6,0", "Cents", "25", "tones range"},
		{"treble-tones", "scores", "own,6,98,80,0,80", "Around", "0.9", "tones random"},
		{"treble-tones", "scores", "copied,6,98,80,0,80", "Near", "1", "tones score"},
		{"treble-tones", "fades", "93,127", "Early", "0", "tones fades"},
		{"treble-tones", "random", "98,80,6", "Beaten", "401", "tones random"},
		{"c6-dual", "search", "3,32,-1", "SlopeChange", "0.01", "dual seed"},
		{"c6-dual", "search", "6,32,0", "Parent", "0", "dual parent"},
		{"c6-dual", "search", "8,127,0", "Tried", "97", "dual counts"},
		{"c6-dual", "search", "5,127,-1", "Objective", "3.656391", "dual objective"},
		{"c6-dual", "measure", "2,127,80", "AttackBoth", "1", "spectral guard"},
		{"c6-dual", "bands", "2,127,127,2,11", "Load", "0.1", "partial work"},
		{"c6-dual", "launch", "2,80,80,2", "Ideal", "1", "fixed strike geometry"},
		{"c6-excitation", "sweep", "80,283,80", "LateDB", "0", "frozen sound"},
		{"c6-excitation", "sweep", "127,287,65", "Speed", "0.001", "launch order"},
		{"c6-excitation", "sweep", "80,283,65", "H2", "0", "force spectrum"},
		{"c6-excitation", "pulse", "80,65,2,50", "Cross", "0", "pulse closure"},
		{"c6-excitation", "probes", "128,80", "Speed", "1", "changed Speed"},
		{"c6-excitation", "probes", "20,127", "IdealDB", "-100", "patch projection"},
		{"spacing", "source", "32,80,1", "Source", "32", "pole set"},
		{"spacing", "selection", "#2", "Cents", "3.7", "wrong measured spacing"},
		{"spacing", "selection", "#7", "Cents", "3.7", "grid mismatch"},
		{"unison", "selection", "#1", "Peak", "2.86", "trial"},
	} {
		t.Run(tc.study+"/"+tc.reason, func(t *testing.T) {
			src := root(tc.study + "-study")
			dir := t.TempDir()
			for _, e := range kit.Must(os.ReadDir(src)) {
				name := e.Name()
				b := kit.Must(os.ReadFile(filepath.Join(src, name)))
				if name == tc.file+".csv" {
					rs := table(kit.Must(csv.NewReader(bytes.NewReader(b)).ReadAll()))
					found := false
					for i, r := range rs {
						if "#"+str(i) == tc.key || strings.HasPrefix(strings.Join(r, ",")+",", tc.key+",") {
							r[slices.Index(rs[0], tc.column)] = tc.value
							found = true
							break
						}
					}
					if !found {
						t.Fatal("missing row")
					}
					b = rs.bytes()
				}
				if err := os.WriteFile(filepath.Join(dir, name), b, 0600); err != nil {
					t.Fatal(err)
				}
			}
			reject(t, tc.reason, func() { Steps[tc.study+"-report"]([]string{dir}) })
		})
	}
}

func TestC6ProjectionBounds(t *testing.T) {
	b, _ := energies(root("c6-forecast-study"))
	rs := decode(b, "Held Basis Channel Prefix WholeAll ForecastTail WholeTail FloorTail OutsidePct ExcessPct")
	if len(rs) != 18 {
		t.Fatal(len(rs))
	}
	for _, r := range rs {
		floor, pred := r.f("FloorTail"), r.f("ForecastTail")
		if floor > min(pred, r.f("WholeTail")) || !equal(r.f("OutsidePct"), 100*square(floor)) || !equal(r.f("ExcessPct"), 100*(1-square(floor/pred))) {
			t.Fatal(r)
		}
		if r["Basis"] == "recording" && r["Channel"] == "mid" && (r.f("OutsidePct") >= 5 || r.f("Prefix") >= .1 || pred <= 1) {
			t.Fatal(r)
		}
	}
	work := decode(response(root("c6-response-study"))["work"], "Held DurationMS HammerJ FitJ LimitJ Ratio AttackDB MatchScale StopScale MaxScale Score")
	if work[0].f("Ratio") >= 1 || work[0].f("MatchScale") >= work[0].f("StopScale") || work[1].f("Ratio") <= 1 || work[2].f("StopScale") <= work[2].f("MaxScale") {
		t.Fatal(work)
	}
}

func TestSelectionUsesTrainingOnly(t *testing.T) {
	u := unisonSelection(root("unison-study"))
	for j, h := range dynamics {
		if u.point(7, h).i("Mask") != []int{5, 7, 6}[j] {
			t.Fatal(h)
		}
		for c := range u.cases {
			r := u.point(c, h)
			if r.f("Train") > u.point(0, h).f("Train") || r.i("Mask")&^min(7, c) != 0 || c >= 8 && r.i("Id") != u.point(7, h).i("Id") {
				t.Fatal(c, h)
			}
		}
	}
	u.chosen[pair{7, 32}] = u.chosen[pair{4, 32}]
	reject(t, "selection mismatch", func() { u.scores(root("unison-study")) })
	s := spacingSelection(root("spacing-study"))
	for _, h := range dynamics {
		if s.point(1, h).i("Round") != -1 {
			t.Fatal(h)
		}
		for _, r := range s.points {
			if r.i("Held") == h && feasible(r, s.point(0, h)) && r.f("Train") < s.point(2, h).f("Train") {
				t.Fatal(r)
			}
		}
	}
	s.chosen[pair{2, 32}] = s.chosen[pair{1, 32}]
	reject(t, "selection mismatch", func() { s.scores(root("spacing-study")) })
}

func TestJointSelectionIgnoresOmittedStrike(t *testing.T) {
	dir := root("c6-joint-study")
	data := ledger(dir, "measure", contactFields)
	a, path := jointSelection(dir, data)
	for _, h := range dynamics {
		for _, name := range fields(contactFields) {
			data[strike{2, h, h}][name] = "99"
		}
	}
	b, replay := jointSelection(dir, data)
	for p, id := range path {
		if replay[p] != id || a.chosen[pair{2, p.h}] != b.chosen[pair{2, p.h}] {
			t.Fatal("omitted strike influenced joint calibration", p)
		}
	}
}

func TestMobilitySelection(t *testing.T) {
	f := raw(root("mobility-study"), "runs work scores inverse")
	deriveMobility(f)
	want := decode(f["selection"], "Trial Held Source Train Score")
	scores := table(kit.Must(csv.NewReader(bytes.NewReader(f["scores"])).ReadAll()))
	for _, r := range scores[1:] {
		for i := 6; i <= 8; i++ {
			r[i] = "1"
		}
	}
	f["scores"] = scores.bytes()
	deriveMobility(f)
	for i, r := range decode(f["selection"], "Trial Held Source Train Score") {
		if r["Source"] != want[i]["Source"] || r["Train"] != want[i]["Train"] {
			t.Fatal(r)
		}
	}
	for _, r := range scores[1:] {
		if r[0] == "balance-03" && r[1] == "solo" {
			r[5] = "100"
			break
		}
	}
	f["scores"] = scores.bytes()
	reject(t, "repair budget", func() { mobilityGroups(f) })
	f["scores"] = load(root("mobility-study"), "scores")
	work := table(kit.Must(csv.NewReader(bytes.NewReader(f["work"])).ReadAll()))
	work[1][5] = "100"
	f["work"] = work.bytes()
	reject(t, "energy imbalance", func() { mobilityGroups(f) })
}

func TestCheckpointIntegrity(t *testing.T) {
	dir := t.TempDir()
	for _, tc := range []struct{ data, reason string }{{`{"Fit":{},"Digest":"wrong"}`, "digest mismatch"}, {`{"Fit":{"A":1,"A":2}}`, "duplicate JSON"}} {
		if err := os.WriteFile(filepath.Join(dir, "input.json"), []byte(tc.data), 0600); err != nil {
			t.Fatal(err)
		}
		reject(t, tc.reason, func() { checkpoint(dir, "input", "Fit") })
	}
}
