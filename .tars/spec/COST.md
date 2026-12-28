# Unwatch Cost Assessment

This assesses the design in [ARCHITECTURE.md](ARCHITECTURE.md). The figures come from list prices and a simulation, not from a deployed system. Section 7 lists what to measure.

A database is one DynamoDB partition, the equivalent of an RRDtool database. The simulated fleets have one per customer.

Region `eu-west-1`, on-demand prices from the AWS public price list on 2026-12-27, in USD, without free tiers.

## 1. Summary

| Fleet | Calls per month | Unwatch | CloudWatch custom metrics |
| --- | ---: | ---: | ---: |
| 100 databases, light | 1.1 M | **$0.21** | $65 |
| 1,000 databases, light | 10 M | **$1.7** | $650 |
| 1,000 databases, regular | 49 M | **$5.7** | $1,400 |
| 10,000 databases, regular | 503 M | **$54** | $6,700 |

The first row uses direct mode, the default, and the others queue mode. All use default settings.

- At 10,000 regular databases, Unwatch costs about **$0.005 per database-month** and **$0.11 per million calls**.
- **DynamoDB writes are 85 % of the write-path cost** at that size. SQS is 2 %.
- **Start in direct mode and switch to the queue at about 2.5 M calls a month.** Around that point the difference is cents, so there is no urgency.
- **Freshness is the setting that costs money; retention hardly matters** (sections 3.5 and 5.1).
- **These figures assume 5 metrics per database.** With 25 metrics the write path costs 1.1–1.6 times as much in the default modes, not 5 times (section 3.6).
- An idle database costs nothing beyond its stored history, which expires.

## 2. Prices

| Item | Price |
| --- | --- |
| DynamoDB write request unit (1 KB) | $0.705 per million |
| DynamoDB read request unit (4 KB) | $0.1415 per million; eventually consistent reads use half |
| DynamoDB storage | $0.283 per GB-month |
| DynamoDB TTL deletes; stream reads by Lambda triggers | not charged |
| SQS standard | $0.40 per million requests, per 64 KB |
| Lambda arm64 | $0.0000133334 per GB-s, $0.20 per million requests |
| CloudWatch custom metric | $0.30 per metric-month to 10,000; $0.10 to 250,000; $0.05 to 1 M |
| CloudWatch Logs ingestion, standard class | $0.57 per GB |

## 3. Write path

### 3.1 Model

The simulation routes individual calls to Lambda environments and encodes the segments to count their bytes.

| Input | Value |
| --- | --- |
| Session | 25 calls, 10 s mean pause between calls, databases chosen uniformly |
| Call duration | log-normal, median about 100 ms |
| Streams | requests, errors, bytes in, bytes out, latency histogram |
| Routing | one call at a time per environment, most recently used first, 10 min idle lifetime |
| Aggregator | 5 min windows, 2 concurrent batches |
| SQS requests | 1.2 per message (send, batched receive and delete), plus $0.26 a month for idle polling |
| Flush | 10 ms at 256 MB |
| Consolidation | 1.25 write units per R0 page |
| Period | 1 h warm-up, 1 h measured, scaled to 730 h |

### 3.2 Results, USD per month

Databases × calls per database-month. Storage and reads are excluded.

| Fleet | Calls | Direct, W = 60 s | Direct, W = 300 s | Queue, W = 60 s |
| --- | ---: | ---: | ---: | ---: |
| 100 × 10 k | 1.1 M | 0.21 | **0.12** | 0.39 |
| 100 × 50 k | 4.8 M | 1.33 | **0.71** | 0.77 |
| 1,000 × 10 k | 10 M | 3.86 | 2.12 | **1.69** |
| 1,000 × 50 k | 49 M | 28.73 | 17.88 | **5.55** |
| 10,000 × 10 k | 100 M | 63.09 | 45.40 | **13.81** |
| 10,000 × 50 k | 503 M | 444.40 | 394.06 | **52.74** |
| 1,000 × 500 k | 504 M | 483.99 | 340.45 | **18.87** |

Repeating two of the fleets with other random seeds changed the totals by less than 4 %.

### 3.3 Why the queue wins

| 10,000 × 50 k, W = 60 s | Direct | Queue |
| --- | ---: | ---: |
| DynamoDB writes per call | 0.93 | 0.12 |
| Write units per write | 1.32 | 1.02 |
| DynamoDB segment writes | $434.03 | $45.06 |
| Consolidation writes | $10.31 | $6.37 |
| SQS | none | $1.14 |
| Lambda | $0.06 | $0.17 |
| **Total** | **$444.40** | **$52.74** |

With 47 environments sharing the traffic, successive calls of a database land in different ones. Local buffering then merges almost nothing, and direct mode approaches one write per call. The queue brings the calls back together before they are written.

The gap widens with activity per database. In queue mode the cost follows **active database-windows**, not calls: the last two fleets have equal traffic, but the one with fewer databases costs a third.

### 3.4 Break-even

The queue has a floor of about $0.26 a month.

| Calls per month | Direct, W = 60 s | Direct, W = 300 s | Queue, W = 60 s |
| ---: | ---: | ---: | ---: |
| 1.8 M | 0.42 | 0.24 | 0.50 |
| 2.5 M | 0.63 | 0.35 | 0.58 |
| 3.1 M | 0.83 | not run | 0.64 |
| 4.8 M | 1.33 | 0.71 | 0.77 |

The queue wins from about 2.5 M calls against `W` = 60 s, and from about 5 M against 300 s. Around these points the difference is cents, so choose by operational simplicity.

### 3.5 Price of freshness

The delay is the approximate maximum while a database has traffic. USD per month, write path only.

**Direct mode**

| `FlushInterval` | Delay | 100 × 10 k | 100 × 50 k |
| ---: | ---: | ---: | ---: |
| 15 s | 15 s | 0.42 | 2.33 |
| 30 s | 30 s | 0.31 | 1.86 |
| **60 s** (default) | 1 min | 0.21 | 1.33 |
| 120 s | 2 min | 0.16 | 0.98 |
| 300 s | 5 min | 0.12 | 0.71 |

**Queue mode, `FlushInterval` = 60 s**

| `Window` | Delay | 100 × 50 k | 1,000 × 50 k | 10,000 × 10 k |
| ---: | ---: | ---: | ---: | ---: |
| 60 s | 2 min | 1.36 | 13.46 | 30.34 |
| 120 s | 3 min | 1.05 | 8.86 | 20.54 |
| **300 s** (default) | 6 min | 0.77 | 5.55 | 13.81 |

- **For a small fleet, freshness is practically free.** The default of 60 s costs cents more than 300 s, and it also limits what a crash can lose.
- **For a large fleet, a 2 min delay costs about 2.2–2.4 times the default**, and still about half of direct mode.

### 3.6 Price of more metrics per database

The same simulation with 25 streams (14 counters, 6 gauges, 5 histograms). It is pessimistic: every stream has a value in every active minute. USD per month, write path only, default settings, cheaper mode in bold.

| Fleet | Direct, 5 metrics | Direct, 25 | Queue, 5 metrics | Queue, 25 | CloudWatch, 25 |
| --- | ---: | ---: | ---: | ---: | ---: |
| 100 × 10 k | **0.21** | **0.29** | 0.39 | 0.42 | 322 |
| 100 × 50 k | 1.33 | 1.88 | **0.77** | **1.02** | 712 |
| 1,000 × 10 k | 3.86 | 5.52 | **1.69** | **2.29** | 3,082 |
| 1,000 × 50 k | 28.73 | 44.66 | **5.55** | **8.59** | 4,327 |

All metrics of a database travel in one write, so more metrics add bytes and not writes. Pages do fill faster and spill into more chunks, which is where the increase comes from.

## 4. Alternatives

### CloudWatch custom metrics

Five metrics per database, assuming metrics are charged only for the hours in which they are sent.

| Fleet | Databases active in an hour | Metric-months | USD per month |
| --- | ---: | ---: | ---: |
| 100 × 10 k | 43 % | 215 | 65 |
| 1,000 × 10 k | 43 % | 2,165 | 650 |
| 1,000 × 50 k | 93 % | 4,655 | 1,397 |
| 10,000 × 10 k | 45 % | 22,400 | 4,240 |
| 10,000 × 50 k | 94 % | 47,150 | 6,715 |

Sending the metrics is extra. As embedded metric format of about 300 bytes per call, it adds $0.17 per million calls.

### Log lines with an hourly query

A 200-byte line per request costs $0.11 per million calls to ingest: **$57 a month for 503 M calls**, before query charges and storing the summaries. That is close to Unwatch for many lightly active databases, and about three times its cost for fewer, busier ones ($57 against $19). It yields hourly figures up to an hour late, where Unwatch gives one-minute figures after about 6 minutes.

If the application must write such a line anyway, the log approach costs little extra. The saving from Unwatch comes when the line is **removed**. For an application that writes 1 KB of request logs per call, that is $0.57 per million calls.

## 5. Storage and reads

### 5.1 Storage at steady state

R2 reaches its full size after 400 days. R0 assumes that TTL deletes pages 2 days late. Item keys and the 100-byte storage overhead are included.

| Archive | 10,000 × 50 k | Basis |
| --- | ---: | --- |
| R0 | 0.8 GB | about 620 bytes per active database-hour, 4 days |
| R1 | 1.3 GB | about 165 bytes per R0 page, 32 days |
| R2 | 2.5 GB | about 105 bytes per database and 4 h, 400 days |
| **Total** | **4.6 GB, $1.3 a month** | |

For 1,000 × 50 k it is a tenth: $0.13 a month.

Longer retention for 10,000 × 50 k adds little:

| Change | Extra USD per month |
| --- | ---: |
| R0 from 2 to 7 days | 0.27 |
| R1 from 32 to 90 days | 0.69 |
| R2 from 400 to 800 days | 0.70 |

### 5.2 Reads

| View of one database, all streams | Data | Read units | USD per million views |
| --- | ---: | ---: | ---: |
| Last 24 h, 1 min | 17 KB | 2.5 | 0.35 |
| Last 30 days, 15 min | 160 KB | 20 | 2.90 |

If the 24 h view of each of 10,000 databases is opened 100 times a month, reads cost $0.35. Reads do not influence the design.

### 5.3 Total for 10,000 × 50 k

| Item | USD per month |
| --- | ---: |
| Write path | 52.7 |
| Storage | 1.3 |
| Reads | 0.4 |
| **Total** | **≈ 54** |

## 6. What changes the cost

| Lever | Effect |
| --- | --- |
| Aggregation window | The strongest lever in queue mode (section 3.5). Lambda allows at most 5 min; draining the queue on a schedule could merge longer, at the price of freshness |
| Page size | Above 1 KB each update costs two or more units. The chunk rule prevents this |
| Number of streams | Free until pages reach 1 KB. A busy database-hour uses about 620 bytes with 5 metrics and 4 KB with 25 (section 3.6) |
| Flush interval `W` | The strongest lever in direct mode (section 3.5). In queue mode SQS is already about 2 % |
| R0 step | Minor. Rows travel in the same segment, so resolution adds bytes and not writes |
| Retention | Minor. Storage is about 2 % |

Avoid these, because each adds cost for no benefit here:

- **Global secondary indexes:** every write is billed again.
- **Point-in-time recovery and backups:** metrics are disposable.
- **Standard-IA table class:** writes cost 26 % more, and writes dominate.
- **Fair or FIFO queues:** $0.10 per million more than standard.
- **NAT gateways or interface endpoints:** an hourly price that can exceed the whole system. Use carrier mode.

## 7. Confidence and validation

| Assumption | Risk | How to check |
| --- | --- | --- |
| Session shape (25 calls, 10 s apart) | High: it sets the number of active windows | Production request logs |
| Lambda routing | Medium for direct mode, low for queue mode. Random routing raised direct mode by 10–54 % and queue mode by at most 10 % | Count environments per database in a window |
| Segment sizes from a model of the codec | Low: pages stay within 1 KB | Codec benchmark |
| Two well-filled concurrent batches | Medium: smaller batches mean more writes | Aggregator batch size metric |
| Idle SQS polling at $0.26 | Low | `NumberOfEmptyReceives` |

**Measure two ratios in production:** write units per call, expected near 0.12 in queue mode and 0.25–0.35 in direct mode for a small fleet, and write units per segment, expected near 1.0. The library can report both from the item size that each update returns. If the first rises, merging has degraded; if the second rises, pages are too large.
