#!/usr/bin/env python3
"""Optional CSV comparison harness for v-star's deterministic fixture.

Requires externally installed polars and pandas; they are NOT v-star
dependencies and are not installed by this repository.

Usage:
    python3 scripts/bench_csv_python.py /tmp/opencode/vstar-bench-census.csv
"""

import argparse
import resource
import statistics
import sys
import time

parser = argparse.ArgumentParser()
parser.add_argument("csv", help="path to the CSV fixture")
parser.add_argument("--reps", type=int, default=5)
args = parser.parse_args()

try:
    import pandas as pd
    import polars as pl
except ImportError as exc:
    sys.exit(f"comparison tools not installed: {exc}")

print(f"polars={pl.__version__} pandas={pd.__version__}")

for label, read in (
    ("polars", lambda: pl.read_csv(args.csv)),
    ("pandas", lambda: pd.read_csv(args.csv)),
):
    samples = []
    for _ in range(args.reps):
        start = time.perf_counter()
        read()
        samples.append(time.perf_counter() - start)
    print(
        f"{label}: median={statistics.median(samples):.4f}s "
        f"min={min(samples):.4f}s max={max(samples):.4f}s"
    )

# ru_maxrss is peak resident set size of this process (KB on Linux), not the
# kernel page cache used by a memory-mapped reader.
print(f"process_peak_rss_kb={resource.getrusage(resource.RUSAGE_SELF).ru_maxrss}")
