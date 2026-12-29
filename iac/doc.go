//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

// Package iac is the construct of the AWS CDK that creates a deployment of
// Unwatch: the table, the consolidator, what connects them, and the permissions
// of the functions of the client.
//
//	deployment, err := iac.New(stack, "Unwatch", schema, iac.Props{Config: config})
//	if err != nil {
//		return err
//	}
//	deployment.GrantWrite(function)
//
// Synthesis needs Node.js and the Go toolchain, and builds the consolidator in
// the working directory, which must be in the module of the client.
//
// Stop the synthesis on any error of New: after one that CDK or scud caused, the
// scope may hold a part of the resources. With a single archive there is nothing
// to consolidate, so only the table exists, and Infrastructure.Alarm returns
// nil. Like every construct of the CDK, neither New nor an Infrastructure is safe
// for concurrent use. No function of this package panics.
//
// The client declares its schema and unwatch.Config in a package that both its
// functions and its CDK app import. A stream stays declared in the schema until
// its last segment has expired from every archive, also when nothing records it
// any more, because consolidation and reads decode a segment with the schema:
// without the stream the consolidator gives the whole chunk up, so its history
// ends there, and a read of it fails. Deploy again after a change of the schema.
//
// Not implemented yet: queue mode, with its queue and its aggregator. New
// refuses a Config with the sink Queue with unwatch.ErrNotImplemented and
// creates neither.
//
// A tool that replays records from the failure bucket is not implemented either.
// The bucket keeps the records that the consolidator gave up.
//
// New always creates the table. The use of an existing table is not
// implemented, and neither is a migration of a table with the keys db and page.
// The table has no global replicas, no point-in-time recovery and no
// customer-managed key: none of the three is implemented. The construct creates
// no dashboard: dashboards are not implemented.
//
// The construct is for Go. Constructs for other languages are not implemented.
package iac
