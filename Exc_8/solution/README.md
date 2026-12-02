# Exercise 8 – The Crash Report, Live

### Mateja Dudic ###

## 1. Architecture decision

I chose **Architecture B – Alert early, correct later**.

The on-call engineer requires that the alerts be sent quickly, so if we chose A and decided to wait for all the late records to arrive that would not work time wise. Architecture B uses update mode which allows it to simultaneously send fast alerts, as soon as the crash count reaches 3, while also updating the operating engineers afterwards with any newly arrived records. The reason i did not choose C, even though i believe that it is a good option, is because it adds unnecessary complexity to architecture B while not really fixing any real issues. It is great for a more structural and cleaner solution but nothing more than that I believe compared to B.

I used a **30-second watermark**, so that all the late records could arrive.

The disadvantage and trade-off compared to architecture A is that Kafka can store multiple messages that are actually just the same problem (with update and repeat) so the pager and ops_view must adapt correctly. The pager sends only the first alert message, it does not care what happens afterwards, and operations view needs to have the newest crash count.

## 2. Spark query and checkpoint

My Spark query reads records from the Kafka logs in micro-batches. Next it filters them looking for severe crash records and groups them by both the user and 10-second interval of event-time. Then it counts how many crashes there are in each of the groups and if that count is 3 it makes an alert.

For the state, the count for each user is remembered for each 10-second window so that it can handle different batches arriving.

The watermark is set to 30 seconds, which makes sure that the late arriving records can be put into the their event-time appropriate window if they arrive before the watermark threshold ends. Also once the 30 seconds have passed it is a sign for Spark to delete the state counts from that window because they are not needed anymore

The checkpoint saves the state and the progress of the query so if a crash happens, Spark can start again from where the checkpoint points instead of from the beginning




The batch duration graph tells us that Spark processes each micro-batch in around 1.7 seconds at most. The watermark gap graph shows that the gap starts at 40 and then goes to around 30 and is flat from there. p50 alert delay in check_all was -0.4 seconds while p95 was 17.5 seconds. 

This tells us that the requirement to page 95% of the problems within 20 seconds has passed and that more than half of the alerts are paged before the window even closes. Because Spark processes delays in micro batches and not one by one an alert is only sent when a batch is processed.



Based on the screenshots the query using the 30 seconds as watermark does not lose anything and keeps all the records. 

The restart reused the progress that the checkpoint saved and the aggregation state and that is confirmed by the fact that the same queryID was used after the crash.


In exercise 7 a similar architecture was A - state files. In that architecture the job saved its progress in a separate file just how the progress and state here are saved in a separate checkpoint directory.





## 3. Pager behaviour

The pager sends only one page per problem. It remembers the key of the problem and then later ignores messages that have the same key, because he does not need anything more than to know that the count is 3 and the alert needs to be sent to the on-call engineers

My test:

- 17 repeated messages were ignored because they were written again after the simulated crash.
- 156 updates were ignored because they contained a new count for a problem that had already been paged.

Without the if the on-call engineer would receive duplicated pages and also new pages for updated counts that it doesnt need.

## 4. Test results

```
    1 s  query started; writing 2,000 live records/s into `logs`
         watch it in the Spark UI (http://localhost:4040 -> Structured Streaming) and the topic crash_alerts in Kafka UI
   46 s  the query stopped right after writing alerts (simulated crash)
   48 s  query restarted from its checkpoint
  131 s  260,000 records written (13,014 late); waiting until the query has processed them

THE CHECK: 260,000 log records in 130 s, 13,014 of them late (by up to 30 s);
           your query was stopped once and restarted from its checkpoint.
THE TRUTH: 655 problems (a user with more than 2 severe crashes in one 10-second interval) in 8 intervals,
           counted over every record written, late ones included.

ON-CALL ENGINEER: a page at most 20 s after the interval ends, for 95 % of the problems
  delay of the page after the interval ends             p50 -0.4 s · p95 17.5 s       MET
    (negative: paged before the interval was over)
  problems paged                                        655 of 655 (100.0 %)
  messages in crash_alerts → pages                      828 → 655
    ignored: repeats (written again after the restart)  17
    ignored: updates (a new count, same problem)        156

OPERATIONS TEAM: a correct report, at least 99 % of the rows right, late records included
  rows correct (right problem, right count)             655 of 655 (100.0 %)          MET
    missing: a problem not in the report                0
    wrong count                                         0
    extra: in the report, but not a problem             0
  read from                                             ops_view(messages)

RESULT: on-call engineer served (p95 17.5 s, needs ≤ 20 s) · operations team served (100.0 % correct, needs ≥ 99 %)
```

