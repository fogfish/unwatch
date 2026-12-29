//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package main

// The program prints the same text at each run.
func Example() {
	main()
	// Output:
	// 1. The log holds warnings and errors only
	// level=ERROR msg="payment refused" tenant=globex order=N050 reason=card ms=100
	// level=WARN msg="shirts not counted"
	// level=ERROR msg="payment refused" tenant=acme order=N111 reason=fraud-check ms=101
	// level=WARN msg="shirts not counted"
	// level=ERROR msg="payment refused" tenant=acme order=N150 reason=card ms=80
	// level=WARN msg="shirts not counted"
	// level=WARN msg="shirts not counted"
	// level=ERROR msg="payment refused" tenant=acme order=N240 reason=timeout ms=1600
	// level=ERROR msg="payment refused" tenant=acme order=N244 reason=timeout ms=1680
	// level=ERROR msg="payment refused" tenant=globex order=N248 reason=timeout ms=1760
	// level=ERROR msg="payment refused" tenant=acme order=N250 reason=card ms=1800
	// level=ERROR msg="payment refused" tenant=acme order=N252 reason=timeout ms=1840
	// level=ERROR msg="payment refused" tenant=acme order=N256 reason=timeout ms=1920
	// level=WARN msg="shirts not counted"
	// level=ERROR msg="payment refused" tenant=globex order=N350 reason=card ms=100
	//
	// 2. Counters: how many, how much
	//    time     orders   per sec     cents  timeouts
	//    09:00        30     0.033    109500         0
	//    09:15        30     0.033    111000         0
	//    09:30        30     0.033    109500         0
	//    09:45        30     0.033    109500         0
	//    10:00        30     0.033    109500         0
	//    10:15        30     0.033    111000         0
	//    10:30        30     0.033    109500         0
	//    10:45        30     0.033    115500         0
	//    11:00        30     0.033     97500         5
	//    11:15        30     0.033    115500         0
	//    11:30        30     0.033    109500         0
	//    11:45        30     0.033    111000         0
	//    Add(1) counts events, Add(cents) adds up an amount.
	//
	// 3. Histograms: how the time of a payment is spread, in ms
	//    time    per sec   average       p50       p90       max  cart p50
	//    09:00     0.033      94.5    94.517   103.071       109     7.025
	//    09:15     0.033      94.5    94.517   103.071       109     7.025
	//    09:30     0.033      94.5    94.517   103.071       109     7.025
	//    09:45     0.033      94.5    94.517   103.071       109     7.025
	//    10:00     0.033      94.5    94.517   103.071       109     7.025
	//    10:15     0.033      94.5    94.517   103.071       109     7.025
	//    10:30     0.033      94.5    94.517   103.071       109     7.025
	//    10:45     0.033      94.5    94.517   103.071       109     7.025
	//    11:00     0.033  1228.167  1649.142  1961.172      1980     7.025
	//    11:15     0.033      94.5    94.517   103.071       109     7.025
	//    11:30     0.033      94.5    94.517   103.071       109     7.025
	//    11:45     0.033      94.5    94.517   103.071       109     7.025
	//    Each label is a series of its own: the incident slows payments and not carts.
	//    Percentiles are within about 5 %; the average and the max are exact.
	//
	// 4. A histogram of something other than time: items in a paid order
	//    time      items   average       p50       max
	//    09:00        73     2.433     1.915         4
	//    09:15        74     2.552     2.954         4
	//    09:30        73     2.433     1.915         4
	//    09:45        73     2.517     2.954         4
	//    10:00        73     2.433     1.915         4
	//    10:15        74     2.552     2.954         4
	//    10:30        73     2.433     1.915         4
	//    10:45        77     2.567     2.954         4
	//    11:00        65     2.708     2.954         4
	//    11:15        77     2.567     2.954         4
	//    11:30        73     2.433     1.915         4
	//    11:45        74     2.552     2.954         4
	//
	// 5. Gauges: what the level is
	//    time       mugs    shirts customers       new
	//    09:00       400       250      1000         -
	//    09:15       400       250      1000         0
	//    09:30       310       250      1030        30
	//    09:45       310       250      1030         0
	//    10:00       220       250      1070        40
	//    10:15       220         -      1070         0
	//    10:30       130         -      1120        50
	//    10:45       130         -      1120         0
	//    11:00       540         -      1180        60
	//    11:15       540         -      1180         0
	//    11:30       450         -      1250        70
	//    11:45       450         -      1250         0
	//    Levels are observed every 30 minutes and carried forward in between.
	//    The shirts were counted at 09:00 only: after the heartbeat of 1 hour they are unknown.
	//
	// 6. Labels: the failures by reason
	//    timeout     5
	//    card        4
	//    other       1
	//    (no label)  0
	//    The reason "fraud-check" is not declared, so it is counted as "other".
	//    No label is not a total: to have one, record orders that failed without a label too.
}
