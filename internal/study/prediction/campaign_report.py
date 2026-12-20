"""Export only measured scores, never fitted mechanical parameters or audio."""
import argparse
import csv
import json
import statistics
from pathlib import Path


def summarize(rows):
    if len(rows) != 144:
        raise ValueError("incomplete campaign round")
    result = {k: statistics.mean(r[k] for r in rows)
              for k in ("Score", "Mono", "Power", "Attack", "Sustain")}
    result.update({k: statistics.median(r[k] for r in rows)
                   for k in ("Cents", "Decay")})
    result["MaxExcess"] = max(r["Excess"] for r in rows)
    return result


def export(work):
    reports, scores = [], []
    reference = None
    for i, file in enumerate(sorted(work.glob("round-*.json"))):
        if file.name != f"round-{i:02}.json":
            raise ValueError("missing round")
        run = json.loads(file.read_text())["Round"]
        rows = run["Rows"]
        summary = summarize(rows)
        if any(abs(v - run["Summary"][k]) > 1e-12 for k, v in summary.items()):
            raise ValueError("score mismatch")
        if i == 0:
            reference = run
        guards = run["GuardFailures"] or []
        gain = 100 * (1 - summary["Score"] / reference["Summary"]["Score"])
        report = {"Round": i, "Family": run["Family"], "ComparedWith": reference["Family"],
                  "ImprovementPercent": round(gain, 5), "ImprovedKeys": run["ImprovedKeys"],
                  **summary, "TrainingRenders": run["TrainingRenders"],
                  "Seconds": round(run["Seconds"], 2), "Decision": "reject" if guards else
                  ("accept" if i else "baseline"), "Reasons": " / ".join(guards)}
        reports.append(report)
        scores.extend({"Round": i, "Family": run["Family"], **r} for r in rows)
        if not guards:
            reference = run
    if not reports:
        raise ValueError("no measurements")
    for name, data in [("ledger", reports), ("scores", scores)]:
        with (work / f"campaign-{name}.csv").open("w", newline="") as out:
            writer = csv.DictWriter(out, fieldnames=data[0].keys(), lineterminator="\n")
            writer.writeheader()
            writer.writerows(data)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("work", type=Path)
    export(parser.parse_args().work)
