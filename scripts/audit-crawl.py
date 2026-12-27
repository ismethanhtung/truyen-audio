"""Read one SQLite snapshot. Output CSV only, with no story content."""

import csv
import sqlite3
import sys
from datetime import datetime, timezone
from pathlib import Path

from_db = Path(sys.argv[1]).resolve()
db = sqlite3.connect(from_db.as_uri() + "?mode=ro", uri=True, timeout=15)
db.execute("PRAGMA query_only=ON")
db.execute("BEGIN")
snapshot = datetime.now(timezone.utc).isoformat(timespec="seconds")
count = db.execute("SELECT COUNT(*) FROM novels").fetchone()[0]
print(f"{snapshot}   novels={count}", file=sys.stderr)
out = csv.writer(sys.stdout)
out.writerow(["utc", "provider", "state", "pages", "observed_ids", "accepted_ids",
              "excluded_ids", "missing_accepted", "source_rows", "sitemap_ids",
              "sitemap_not_checked"])
providers = db.execute("""
    SELECT substr(job_key,7),state,next_page
    FROM sync_jobs WHERE job_key LIKE 'crawl:%' ORDER BY job_key
""").fetchall()
has_manifest = db.execute(
    "SELECT 1 FROM sqlite_master WHERE type='table' AND name='tt_manifest'"
).fetchone()
for provider, state, pages in providers:
    job = "crawl:" + provider
    observed, accepted, missing = db.execute("""
        SELECT COUNT(*),COALESCE(SUM(c.accepted),0),
               COUNT(CASE WHEN c.accepted=1 AND n.id IS NULL THEN 1 END)
        FROM crawl_seen c LEFT JOIN novel_sources n
          ON n.provider=? AND n.external_id=c.external_id
        WHERE c.job=?
    """, (provider, job)).fetchone()
    saved = db.execute("SELECT COUNT(*) FROM novel_sources WHERE provider=?",
                       (provider,)).fetchone()[0]
    manifest, pending = "", ""
    if provider == "ttshu8" and has_manifest:
        manifest, pending = db.execute("""
            SELECT COUNT(*), COUNT(*) - COUNT(s.external_id)
            FROM tt_manifest m LEFT JOIN crawl_seen s
              ON s.job=? AND s.external_id=m.external_id
        """, (job,)).fetchone()
    out.writerow([snapshot, provider, state, pages, observed, accepted,
                  observed - accepted, missing, saved, manifest, pending])
db.close()
