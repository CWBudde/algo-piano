"""Audit the matched field comparison, cross-dynamic refit and C6 interventions."""
import argparse
import math
from pathlib import Path
from statistics import fmean, median, stdev

from combined_report import (ROOT, SEARCH, SUMMARY, check_search, intervals,
                             predictions, read_predictions, summary, train)
from launch_report import read
from mobility_report import DYNAMICS, KEYS, PAIRS, check, encode, manifest

PARENT = ROOT/"combined-study"
ARMS = "matched plain-refit limited-plain contact joint limited-projected".split()
REPEAT = "Run Seed Projected Key Held Before Train Score Peak StartRise Rise Scored Screened Accepted Residual".split()
C6 = ("Mask Velocity Score Mono Power Attack Sustain Peak Rise AttackDB DecayDB Transfer "
      "FirstL FirstM FirstR ShareL ShareM ShareR Cancel1 Cancel2 Cancel3 Residual").split()
VALIDATION = "Arm Key Held Step TargetA TargetB ErrorA ErrorB Best Selected".split()
STEPS = "Arm Region Gap Channel Count Max Key Held From Over3 MedianRise MaxReplayResidual".split()


def shrink_choice(paths):
    means = list(map(fmean,zip(*paths,strict=True)))
    best = means.index(min(means))
    for j in range(best):
        delta = [p[j]-p[best] for p in paths]
        if fmean(delta)<=stdev(delta)/math.sqrt(len(paths)):
            return best,j
    return best,best


def validation(src, arm, data):
    paths = {p:[] for p in PAIRS}
    choices = {}
    for r in read(src/f"validation-{arm}.csv",VALIDATION):
        k,h,j = (int(r[c]) for c in ("Key","Held","Step"))
        check(r["Arm"]==arm and (k,h) in paths and j==len(paths[k,h]),"validation order")
        v,w = int(r["TargetA"]),int(r["TargetB"])
        check(v>w and {v,w,h}==set(DYNAMICS),"dynamic leakage")
        a,b = float(r["ErrorA"]),float(r["ErrorB"])
        check(math.isfinite(a+b) and min(a,b)>=0,"invalid transfer")
        if j==0:
            check(abs(a-data[k,h,v]["Score"])<1e-10 and abs(b-data[k,h,w]["Score"])<1e-10,
                  "transfer control mismatch")
        paths[k,h].append(.5*(a+b))
        choice = int(r["Best"]),int(r["Selected"])
        check(choice==choices.setdefault(h,choice),"inconsistent choice")
    check(all(len(x)==17 for x in paths.values()),"missing step")
    for h in DYNAMICS:
        values = [paths[k,h] for k in KEYS]
        best,selected = shrink_choice(values)
        check((best,selected)==choices[h],"wrong cross-dynamic selection")
        yield [arm,h,best,selected,*(fmean(p[j] for p in values) for j in (0,1,8,16))]


def attribution(values):
    # Average the incremental effect in all 24 orders of the four changes.
    return [math.fsum((values[m|bit]-values[m])/(4*math.comb(3,m.bit_count()))
                      for m in range(16) if not m&bit) for bit in (1,2,4,8)]


def c6(src,prior):
    corners = {}
    for row in read(src/"c6.csv",C6):
        m,v = int(row["Mask"]),int(row["Velocity"])
        check(0<=m<16 and v in DYNAMICS and (m,v) not in corners,"wrong C6 case")
        r = {k:float(x) for k,x in row.items()}
        check(all(map(math.isfinite,r.values())) and 0<=r["Residual"]<1e-10 and
              0<r["Transfer"]<=1 and abs(sum(r["Share"+i] for i in "LMR")-1)<1e-10 and
              abs(r["Score"]-.5*(r["Mono"]+r["Power"]))<1e-12,"C6 contact audit")
        if m in (0,15):
            ref = prior["guard" if m else "base"][84,32,v]
            check(abs(ref["Score"]-r["Score"])<1e-12,"C6 reference drift")
        corners[m,v] = r
    check(len(corners)==48,"missing intervention")
    parts = {}
    for row in read(src/"c6-parts.csv","Mask Velocity View Bin Delta".split()):
        key = tuple(int(row[n]) for n in ("Mask","Velocity","View","Bin"))
        check(key not in parts,"repeated band")
        parts[key] = float(row["Delta"])
    check(len(parts)==48*22,"wrong band count")
    for (m,v),r in corners.items():
        for view,name in enumerate(("Mono","Power")):
            delta = math.fsum(parts[m,v,view,i] for i in range(11))
            check(abs(delta-r[name]+corners[0,v][name])<1e-10,"partial sum")

    grid = {}
    for row in read(src/"c6-map.csv","Left Right Train Peak Rise Quiet Soft".split()):
        l,j = int(row["Left"]),int(row["Right"])
        check(0<=l<=32 and 0<=j<=32 and (l,j) not in grid,"wire grid")
        x = {k:float(v) for k,v in row.items()}
        check(all(map(math.isfinite,x.values())) and 0<x["Peak"]<100 and x["Train"]>0 and
              x["Soft"]>0 and (x["Quiet"]>0)==(x["Peak"]<=2.85),"bad map")
        if l in (0,32) and j in (0,32):
            m = 12+l//32+2*(j//32)
            check(abs(corners[m,32]["Score"]-x["Soft"])<1e-7 and
                  abs(corners[m,32]["Peak"]-x["Peak"])<1e-6 and
                  abs(fmean(corners[m,v]["Score"] for v in (80,127))-x["Train"])<1e-7,
                  "map replay")
        grid[l,j] = x
    check(len(grid)==1089,"missing wire spacing")
    frames = {}
    for r in read(src/"c6-time.csv","Stage Frame VsMono VsPower Interference SeparateDB LevelDB".split()):
        stage,j = r["Stage"],int(r["Frame"])
        check(stage in ("base","guard","contact") and 0<=j<22 and (stage,j) not in frames,
              "unknown time point")
        x = [float(r[c]) for c in ("VsMono","VsPower","Interference","SeparateDB","LevelDB")]
        check(all(map(math.isfinite,x)) and x[2]<=10*math.log10(3)+1e-10,"invalid interference")
        frames[stage,j] = x
    check(len(frames)==66,"incomplete C6 time history")
    for stage in ("base","guard","contact"):
        offsets = []
        for j in range(22):
            x = frames[stage,j]
            ref = frames["base",j]
            check(all(abs((x[4]-x[v])-(ref[4]-ref[v]))<1e-8 for v in (0,1)),
                  "changed C6 target")
            offsets.append(x[2]+x[3]-x[4])
        check(max(offsets)-min(offsets)<1e-8,"time-varying normalization")
        if stage!="contact":
            check(abs(offsets[0]-corners[15 if stage=="guard" else 0,32]["AttackDB"])<1e-8,
                  "attack normalization drift")
    return corners,grid


def repeated(src,prior,data):
    # Seed offsets follow panel order, which differs from pitch order.
    order = [(int(r["Key"]),int(r["Held"])) for r in read(PARENT/"search.csv",SEARCH)]
    runs = [{(a,k,h):data[name][k,h,h]["Score"] for a,name in enumerate(("matched","contact"))
             for k,h in PAIRS}]
    for run in (1,2):
        scores = {}
        for r in read(src/f"repeat-{run}.csv",REPEAT):
            a,k,h = (int(r[c]) for c in ("Projected","Key","Held"))
            check(a in (0,1) and (k,h) in PAIRS and (a,k,h) not in scores,"repetition case")
            check(int(r["Run"])==run and int(r["Seed"])==712300+1000*run+order.index((k,h)),
                  "unpaired seed")
            start = train(prior["combined" if a else "hammer"],k,h)
            check(abs(start-float(r["Before"]))<1e-7 and 0<=float(r["Train"])<=start+1e-7 and
                  0<=float(r["Residual"])<1e-10 and 0<float(r["Peak"])<=2.85 and
                  abs(float(r["StartRise"])-float(r["Rise"]))<=1.5 and
                  0<=int(r["Accepted"])<=int(r["Screened"])<=int(r["Scored"])<=1536,
                  "repeat constraints")
            scores[a,k,h] = float(r["Score"])
            check(0<scores[a,k,h]<math.inf,"repeat score")
        check(scores.keys()==runs[0].keys(),"missing repeat")
        runs.append(scores)
    for n,run in enumerate([*runs,{key:fmean(r[key] for r in runs) for key in runs[0]}]):
        means = [fmean(run[a,k,h] for k,h in sorted(PAIRS)) for a in range(2)]
        change = [fmean(run[1,k,h]-run[0,k,h] for h in DYNAMICS) for k in KEYS]
        yield [n if n<3 else "mean",*means,fmean(change),median(change),sum(x<0 for x in change),
               *(fmean(run[1,k,h]-run[0,k,h] for k in KEYS) for h in DYNAMICS)]


def measurements(src):
    prior = predictions(PARENT)
    data = read_predictions(src/"matched-predictions.csv",ARMS)
    for name in ("contact","joint"):
        check(data[name]==prior[name],"projected replay")
    check_search(src,dict(data,hammer=prior["hammer"]),"matched-search.csv","hammer","matched")
    files = {}
    choices = []
    for arm,base,full in [("limited-plain","matched","plain-refit"),("limited-projected","contact","joint")]:
        trials = list(validation(src,arm,data[base]))
        choices.extend(trials)
        for _,h,_,step,*_ in trials:
            for k in KEYS:
                for v in DYNAMICS:
                    idx = k,h,v
                    start = data[base][idx]
                    check(start["Residual"]==data[arm][idx]["Residual"]==data[full][idx]["Residual"],
                          "changed acoustic-only motion")
                    if step in (0,16):
                        check(data[arm][idx]==data[base if step==0 else full][idx],"wrong update")
    files["selection"] = encode("Arm Held Best Selected Start Sixteenth Half Full".split(),choices)
    files["summary"] = encode(SUMMARY,[summary(a,data[a]) for a in ARMS])
    corners,grid = c6(src,prior)
    files["changes"] = encode("Velocity Metric Delta Left Right RateLoss RateSpeed".split(),
        ([v,name,values[15]-values[0],*attribution(values)]
         for v in DYNAMICS for name in ["Score","Mono","Power","Peak"]
         for values in [[corners[i,v][name] for i in range(16)]]))
    files["steps"] = encode(STEPS,(r for a in ["matched","plain-refit"] for r in intervals(a,src,{})))
    return files,prior,data


def report(src):
    files,prior,data = measurements(src)
    raw = ("matched-predictions matched-search repeat-1 repeat-2 c6 c6-parts c6-map c6-time "
           "validation-limited-plain validation-limited-projected touch-matched touch-plain-refit").split()
    files.update({name:(src/f"{name}.csv").read_bytes() for name in raw})
    files["paired"] = encode("Run Ordinary Projected Delta MedianDelta ProjectedKeyWins Soft Medium Loud".split(),
                             repeated(src,prior,data))
    return files


def verify(archive):
    files = report(archive)
    check({p.name for p in archive.iterdir()}=={"SHA256SUMS",*(n+".csv" for n in files)}, "contents")
    check(all((archive/f"{n}.csv").read_bytes()==v for n,v in files.items()), "summary")
    check((archive/"SHA256SUMS").read_bytes()==manifest(files), "checksum")


if __name__=="__main__":
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("archive",type=Path)
    p.add_argument("--export-from",type=Path)
    args = p.parse_args()
    if args.export_from:
        src = args.export_from
        files = report(src)
        # Both selected fractions are zero in this run. Check agreement
        # of every regenerated probe before omitting redundant archives.
        for arm,base in [("plain",src/"touch-matched.csv"),("projected",PARENT/"touch-contact.csv")]:
            check((src/f"touch-limited-{arm}.csv").read_bytes()==base.read_bytes(),"touch replay")
        args.archive.mkdir()
        for n,v in files.items():
            (args.archive/f"{n}.csv").write_bytes(v)
        (args.archive/"SHA256SUMS").write_bytes(manifest(files))
    verify(args.archive)
    print("Verified matched calibration")
