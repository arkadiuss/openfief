// Package shardcheck holds the guard of the end-to-end suite's shards: its test
// reads the Taskfile's e2e:<shard> tasks, the suite's tests, the CI workflow,
// kibi's proof integrations and its end-to-end test records, and fails when a
// test runs in no shard, a shard runs in no CI job or on one cluster only, or a
// test record's integration runs a command that doesn't run its tests, which
// would record a receipt for a test that never ran. It is never released.
package shardcheck
