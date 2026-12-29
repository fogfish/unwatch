//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package main

// The tour prints the same text at each run.
func Example() {
	main()
	// Output:
	// 1. The schema declares the streams
	//    1 urn:gateway:requests   counter   item [other]
	//    2 urn:gateway:failures   counter   item [other]
	//    3 urn:gateway:latency    histogram ms [other query mutate]
	//    4 urn:gateway:storage    gauge     byte [other]
	//
	// 2. The Recorder took 930 requests from 09:00 to 12:00
	//
	// 3. The store keeps each hour of acme as a page, here its first chunk
	//    00apgx00 expires 12-30 10:00
	//    00apgy00 expires 12-30 11:00
	//    00apgz00 expires 12-30 12:00
	//
	// 4. A dashboard of acme, a point for each 15m0s
	//    time  requests  per sec  failures  query p50  storage
	//    09:00        75    0.083         0         13     9000
	//    09:15        75    0.083         0         13     9000
	//    09:30        75    0.083         0         13     9000
	//    09:45        75    0.083         0         13     9000
	//    10:00         0    0.000         0          -     9000
	//    10:15         0    0.000         0          -     9000
	//    10:30        75    0.083         0         13     9000
	//    10:45        75    0.083         0         13        -
	//    11:00        75    0.083        20        123    11000
	//    11:15        75    0.083         0         13    11000
	//    11:30        75    0.083         0         13    11000
	//    11:45        75    0.083         0         13    11000
	//    From 10:00 to 10:30 nobody called: the count is 0 and the latency is unknown.
	//    The storage of 09:00 is carried for its heartbeat of 90 minutes.
	//
	// 5. The p99 of queries when the incident starts
	//    10:58   16 ms of 4 samples
	//    10:59   16 ms of 3 samples
	//    11:00  160 ms of 4 samples
	//    11:01  150 ms of 3 samples
	//
	// 6. Each database has its own history, and the fleet is one of them
	//    tenant:acme    750 requests
	//    tenant:globex  180 requests
	//    fleet:all      930 requests
	//
	// 7. MaxPoints chooses the step of a series
	//    at most 500: 180 points of 1m0s
	//    at most 100:  12 points of 15m0s
	//    at most  12:  12 points of 15m0s
	//    at most   2:   1 points of 4h0m0s
	//
	// 8. The Recorder counts what it drops
	//    1 invalid: a counter does not decrease
	//    1 undeclared: the schema does not have the stream
	//    1 unbound: the context names no database
	//    0 late, 0 beyond the memory cap
}
