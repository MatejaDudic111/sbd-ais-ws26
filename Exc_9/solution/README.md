# Exercise 9: The dashboard, on demand

Mateja Dudic

All five requirements are met. The check_all output is at the end.

## My design

I used architecture B (precomputing inside logs) plus an inverted index. The raw records stay in logs for new questions.

Crash report: the work was mostly finding rows. The example scanned about 2 million values to find around 6,600 severe crashes. A transform now computes severe_crash and interval_start once per record at write time, and an inverted index on severe_crash finds the rows directly.

Error rate: the work was counting. 2 million records end up in 15 rows, so precomputing pays. A star-tree on interval_start and status stores the counts when a segment is sealed. Only the consuming segments are still read record by record.

I added the inverted index because the star-tree doesn't include user_id, so the crash report can't use it.

Rejected: a rollup table (C). It would be fast too, but it's a second table that only keeps counts, so every new panel would need a new or changed table.

## Cost

logs has 2,240,000 rows and 452 MB of sealed segments (the example had 424 MB), so the extra columns and indexes cost little space. The extra work happens at write time. For a new panel like crashes of any severity, I'd need a new transformed column with an index, so the schema and table would have to change.

## Inside Pinot

![Query stats](ui-stats.png)

The crash report gained the most: the filter went from 2,033,356 values scanned to 0, and records touched went from about 2,040,000 to 10,146 (around 200x less). Time alone dropped from 1,023 ms to 20 ms.

![Query plan](ui-plan.png)

The operator that finds the rows is FILTER_INVERTED_INDEX instead of a full scan.

![Segment metadata](ui-segment.png)

Pinot remembers how far it has read in its segments: each sealed segment stores its Kafka offsets (here partition 0, offsets 0 to 100,000). That's the Exercise 7 architecture where the lake remembers, with the position saved together with the data.

Late records need no watermark because Pinot never closes an interval. A late record is just another row, and the next query counts it in the right interval. The cost compared with Exercise 8 is that Pinot keeps all raw records and recomputes the panels on every refresh, instead of computing each interval once.

## Output of check_all

```
tables logs created; Pinot reads the topic `logs` (2,120,000 records) into them
  ...   0 s  records read: logs: starting
  ...  16 s  records read: logs: 800,000
  ...  31 s  records read: logs: starting
  ... all of the topic read after 43 s
   48 s  writing 2,000 live records/s into `logs` for 60 s; from 5 s on, 50 screens refresh the dashboard every 5 s (10 refreshes/s, both panels)
   98 s  450 dashboard refreshes done; waiting for the last answers
  108 s  120,000 live records written (6,018 late); waiting until Pinot has read them

THE CHECK: Pinot read the topic (2,120,000 records before the check) into logs in 43 s;
           then 120,000 live records in 60 s, 6,018 of them late (by up to 30 s),
           while 50 screens refreshed the dashboard every 5 s (10 refreshes/s, both panels).
THE TRUTH: counted over every live record written, late ones included, in 5 complete 10-second intervals:
           154 problems (crash report) and 15 rows (error rate).

FAST: each panel answers in at most 100 ms (p95), at 10 refreshes/s
  crash report: time per answer, 50 screens refreshing      p50 12 ms · p95 15 ms             MET
    time per answer alone (one query, nothing else running) 20 ms
  error rate: time per answer, 50 screens refreshing        p50 9 ms · p95 12 ms              MET
    time per answer alone (one query, nothing else running) 12 ms

SCALES: each panel touches at most 1,000,000 records per query (scanned to find the rows + read),
        so that it stays fast when the log grows
  crash report: records touched per query                   10,146                            MET
    values scanned to find the rows (filter)                0
    records read (the rows found)                           10,146
    values read to count them (aggregate)                   27,692
  error rate: records touched per query                     120,198                           MET
    values scanned to find the rows (filter)                0
    records read (the rows found)                           120,198
    values read to count them (aggregate)                   240,594

FRESH: a record counts on the dashboard at most 5 s after it was written (p95)
  delay until a live record counts (error rate)             p50 0.0 s · p95 0.1 s             MET

CORRECT: at least 99 % of the rows of each panel right, late records included
  crash report: rows right                                  154 of 154 (100.0 %)              MET
  error rate: rows right                                    15 of 15 (100.0 %)                MET

NEW QUESTIONS: answered from the table `logs` within 5 s, without changing any table
  what happened to one user? (their last 20 failures)       5 ms                              MET
  which IP addresses caused the most vulnerability alerts?  202 ms                            MET

COST: what the tables store
  logs: rows                                                2,240,000
  logs: size of its sealed segments                         452 MB

RESULT: fast · scales · fresh · correct · new questions answered
```
