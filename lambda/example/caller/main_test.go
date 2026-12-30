//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package main

// The program prints the same text at each run.
//
// Scenario 6.2 from specs/011-carrier-middleware-for-isolated-functions/spec.md
func Example() {
	main()
	// Output:
	// acme 1 requests/s, p99 40 ms
	// globex 2 requests/s, p99 200 ms
}
